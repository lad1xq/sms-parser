package adapters

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"smsservice/application"
	"smsservice/domain"
)

type testLogger struct{ fail atomic.Bool }

func (l *testLogger) Write(string) error {
	if l.fail.Load() {
		return errors.New("test write failure")
	}
	return nil
}

func makeHandler(logger domain.Logger, clarifier domain.Clarifier) http.Handler {
	m := &Counters{}
	s := &application.Service{Parser: domain.NewParser(), Logger: logger, Metrics: m, Clarifier: clarifier, MaxTextLength: 1000}
	return NewHandler(s, m, 16384)
}

func post(h http.Handler, body string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/sms/parse", strings.NewReader(body)))
	return w
}

func TestHTTPValidation(t *testing.T) {
	h := makeHandler(&testLogger{}, nil)
	for _, body := range []string{`{}`, `null`, `[]`, `{`, `{"text":null}`, `{"text":5}`, `{"text":""}`, `{"text":"   "}`, `{"text":"ok","extra":1}`, `{"text":"ok","conversation_id":null}`, `{"text":"ok","conversation_id":"bad id"}`, `{"text":"ok"} {}`} {
		if w := post(h, body); w.Code != 400 {
			t.Errorf("body %s: %d", body, w.Code)
		}
	}
	long, err := json.Marshal(map[string]string{"text": strings.Repeat("а", 1001)})
	if err != nil {
		t.Fatal(err)
	}
	if w := post(h, string(long)); w.Code != 400 {
		t.Fatal(w.Code)
	}
	if w := post(h, strings.Repeat(" ", 16385)); w.Code != 400 {
		t.Fatal(w.Code)
	}
	w := post(h, `{"text":"заблокируйте карту 1111222233334444"}`)
	var r domain.Result
	if err := json.Unmarshal(w.Body.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	if w.Code != 200 || r.Status != domain.Parsed || r.Phone != nil || r.ConversationID == "" {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	var fields map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &fields); err != nil {
		t.Fatal(err)
	}
	if len(fields) != 7 {
		t.Fatal("response fields do not match contract")
	}
}

func TestWriteFailureAndRecovery(t *testing.T) {
	l := &testLogger{}
	h := makeHandler(l, nil)
	l.fail.Store(true)
	w := post(h, `{"text":"заблокируйте 1111222233334444"}`)
	if w.Code != 500 || strings.Contains(w.Body.String(), "1111222233334444") || strings.Contains(w.Body.String(), "test write failure") {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	l.fail.Store(false)
	if w := post(h, `{"text":"заблокируйте 1111222233334444"}`); w.Code != 200 {
		t.Fatal(w.Code)
	}
}

func TestClarificationOnce(t *testing.T) {
	c := NewClarifier(TestBank{Available: true, Cards: map[string]string{"1111222233334444": "79990001122"}}, 10, time.Minute)
	h := makeHandler(&testLogger{}, c)
	w := post(h, `{"text":"карта 1111222233334444, помогите"}`)
	var r domain.Result
	if err := json.Unmarshal(w.Body.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	if r.Status != domain.NeedsClarification || r.Reply == nil {
		t.Fatal(w.Body)
	}
	body := fmt.Sprintf(`{"text":"2","conversation_id":%q}`, r.ConversationID)
	w = post(h, body)
	if err := json.Unmarshal(w.Body.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	if r.Status != domain.Parsed || r.Type != domain.Unblock || r.Card == nil {
		t.Fatal(w.Body)
	}
	if w := post(h, body); w.Code != 400 {
		t.Fatal(w.Code)
	}
	w = post(h, `{"text":"заблокируйте карту 9999888877776666"}`)
	if err := json.Unmarshal(w.Body.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	if r.Status != domain.NeedsClarification {
		t.Fatal(w.Body)
	}
	w = post(h, fmt.Sprintf(`{"text":"все верно","conversation_id":%q}`, r.ConversationID))
	if err := json.Unmarshal(w.Body.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	if r.Status != domain.NeedsOperator || r.Reply != nil {
		t.Fatal(w.Body)
	}
}

func TestBankFailureAndDialogLimits(t *testing.T) {
	bank := TestBank{Available: false, Cards: map[string]string{"1111222233334444": "79990001122"}}
	c := NewClarifier(bank, 1, time.Minute)
	r := domain.NewParser().Extract("заблокируйте 1111222233334444")
	r.ConversationID = "dialog"
	r, err := c.Check(domain.Request{}, r)
	if err != nil || r.Status != domain.NeedsOperator {
		t.Fatal(r, err)
	}
	bank.Available = true
	c = NewClarifier(bank, 0, time.Minute)
	r.Type = domain.Unknown
	r, err = c.Check(domain.Request{}, r)
	if err != nil || r.Status != domain.NeedsOperator {
		t.Fatal(r, err)
	}
	c = NewClarifier(bank, 1, -time.Second)
	r, err = c.Check(domain.Request{}, r)
	if err != nil || r.Status != domain.NeedsClarification {
		t.Fatal(r, err)
	}
	_, err = c.Check(domain.Request{Text: "1", ConversationID: "dialog"}, r)
	if !errors.Is(err, domain.ErrConversation) {
		t.Fatal(err)
	}
}

func TestConcurrentLogging(t *testing.T) {
	path := filepath.Join(t.TempDir(), "events.log")
	l, err := NewFileLogger(path)
	if err != nil {
		t.Fatal(err)
	}
	h := makeHandler(l, nil)
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if w := post(h, `{"text":"заблокируйте 1111222233334444 телефон +79990001122"}`); w.Code != 200 {
				t.Error(w.Code)
			}
		}()
	}
	wg.Wait()
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
	l, err = NewFileLogger(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := l.Write(domain.Parsed); err != nil {
		t.Fatal(err)
	}
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(data), "\n") != 21 {
		t.Fatal("events lost")
	}
	if strings.Contains(string(data), "1111222233334444") || strings.Contains(string(data), "79990001122") || strings.Contains(string(data), "заблокируйте") {
		t.Fatal("sensitive data in log")
	}
}

func TestHTTPServer(t *testing.T) {
	path := filepath.Join(t.TempDir(), "events.log")
	l, err := NewFileLogger(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := l.Close(); err != nil {
			t.Error(err)
		}
	}()
	server := httptest.NewServer(makeHandler(l, nil))
	defer server.Close()
	response, err := server.Client().Post(server.URL+"/sms/parse", "application/json", strings.NewReader(`{"text":"заблокируйте 1111222233334444"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != 200 || !strings.HasPrefix(response.Header.Get("Content-Type"), "application/json") {
		t.Fatal(response.StatusCode, response.Header)
	}
	var result map[string]json.RawMessage
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		t.Fatal(err)
	}
	if len(result) != 7 {
		t.Fatal(result)
	}
	for _, key := range []string{"conversation_id", "card", "phone", "type", "status", "reply", "reason"} {
		if _, ok := result[key]; !ok {
			t.Fatal("missing field: " + key)
		}
	}
	var card, id, kind, status string
	for _, item := range []struct {
		key   string
		value *string
	}{{"card", &card}, {"conversation_id", &id}, {"type", &kind}, {"status", &status}} {
		if err := json.Unmarshal(result[item.key], item.value); err != nil {
			t.Fatal(err)
		}
	}
	if !regexp.MustCompile(`^[0-9]{16}$`).MatchString(card) || !conversationPattern.MatchString(id) || kind != domain.Block || status != domain.Parsed || string(result["phone"]) != "null" || string(result["reply"]) != "null" || string(result["reason"]) != "null" {
		t.Fatal(result)
	}
	metrics, err := server.Client().Get(server.URL + "/metrics")
	if err != nil {
		t.Fatal(err)
	}
	defer metrics.Body.Close()
	data, err := io.ReadAll(metrics.Body)
	if err != nil {
		t.Fatal(err)
	}
	if metrics.StatusCode != 200 || !strings.Contains(string(data), "sms_requests_total 1") {
		t.Fatal(metrics.StatusCode, string(data))
	}
}
