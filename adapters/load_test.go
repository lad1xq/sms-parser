package adapters

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"smsservice/domain"
)

func TestLoad500PerMinute(t *testing.T) {
	if os.Getenv("RUN_LOAD") != "1" {
		t.Skip("RUN_LOAD=1")
	}
	bank, err := LoadBank("../data/cards.json")
	if err != nil {
		t.Fatal(err)
	}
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
	server := httptest.NewServer(makeHandler(l, NewClarifier(bank, 100, time.Minute)))
	defer server.Close()
	client := server.Client()
	client.Timeout = time.Second
	const count = 500
	send := func() {
		t.Helper()
		response, err := client.Post(server.URL+"/sms/parse", "application/json", strings.NewReader(`{"text":"заблокируйте 1111222233334444"}`))
		if err != nil {
			t.Fatal(err)
		}
		var r domain.Result
		err = json.NewDecoder(response.Body).Decode(&r)
		closeErr := response.Body.Close()
		if err != nil || closeErr != nil || response.StatusCode != 200 || r.Status != domain.Parsed {
			t.Fatal(response.StatusCode, r, err, closeErr)
		}
	}
	send()
	start := time.Now()
	var totalLatency, maxLatency time.Duration
	for i := 0; i < count; i++ {
		time.Sleep(time.Until(start.Add(time.Duration(i) * time.Minute / count)))
		requestStart := time.Now()
		send()
		latency := time.Since(requestStart)
		totalLatency += latency
		if latency > maxLatency {
			maxLatency = latency
		}
	}
	elapsed := time.Since(start)
	if elapsed > time.Minute {
		t.Fatalf("500 requests took %s", elapsed)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(data), "\n") != count+1 {
		t.Fatal("lost log events")
	}
	if strings.Contains(string(data), "1111222233334444") {
		t.Fatal("card in log")
	}
	t.Logf("500 requests: all 200, parsed; duration=%s; mean latency=%s; max latency=%s; warmup=1; log events=501", elapsed, totalLatency/count, maxLatency)
}
