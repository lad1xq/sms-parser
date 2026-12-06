package application

import (
	"errors"
	"strings"
	"testing"
	"time"

	"smsservice/domain"
)

type quietLogger struct{ fail bool }

func (l *quietLogger) Write(string) error {
	if l.fail {
		return errors.New("test logger failure")
	}
	return nil
}

type quietMetrics struct{}

func (quietMetrics) Observe(time.Duration, bool) {}

type brokenParser struct{}

func (brokenParser) Extract(string) domain.Result { panic("test parser failure") }

func newService() *Service {
	return &Service{Parser: domain.NewParser(), Logger: &quietLogger{}, Metrics: quietMetrics{}, MaxTextLength: 1000}
}

func TestTextBoundaries(t *testing.T) {
	s := newService()
	for _, text := range []string{"", " \t\n", "\u00a0\uFEFF", strings.Repeat("а", 1001)} {
		if _, err := s.Process(domain.Request{Text: text}); !errors.Is(err, domain.ErrRequest) {
			t.Fatalf("expected invalid request, got %v", err)
		}
	}
	text := "заблокируйте 1111222233334444"
	text += strings.Repeat("а", 1000-len([]rune(text)))
	r, err := s.Process(domain.Request{Text: text})
	if err != nil || r.Status != domain.Parsed || r.ConversationID == "" {
		t.Fatalf("%+v %v", r, err)
	}
}

func TestUnexpectedFailureRecovery(t *testing.T) {
	s := newService()
	s.Parser = brokenParser{}
	if _, err := s.Process(domain.Request{Text: "заблокируйте 1111222233334444"}); !errors.Is(err, domain.ErrInternal) {
		t.Fatal(err)
	}
	s.Parser = domain.NewParser()
	s.Logger = &quietLogger{fail: true}
	if _, err := s.Process(domain.Request{Text: "заблокируйте 1111222233334444"}); !errors.Is(err, domain.ErrInternal) {
		t.Fatal(err)
	}
	s.Logger = &quietLogger{}
	if r, err := s.Process(domain.Request{Text: "заблокируйте 1111222233334444"}); err != nil || r.Status != domain.Parsed {
		t.Fatal(r, err)
	}
}

func TestDisabledClarification(t *testing.T) {
	s := newService()
	if _, err := s.Process(domain.Request{Text: "1", ConversationID: "old-dialog"}); !errors.Is(err, domain.ErrConversation) {
		t.Fatal(err)
	}
	r, err := s.Process(domain.Request{Text: "карта 1111222233334444, помогите"})
	if err != nil || r.Status != domain.NeedsOperator || r.Reply != nil {
		t.Fatal(r, err)
	}
}
