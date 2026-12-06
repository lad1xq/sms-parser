package domain

import (
	"errors"
	"regexp"
	"strings"
	"time"
)

const (
	Block              = "block"
	Unblock            = "unblock"
	Unknown            = "unknown"
	Parsed             = "parsed"
	NeedsClarification = "needs_clarification"
	NeedsOperator      = "needs_operator"
)

var (
	ErrRequest      = errors.New("invalid request")
	ErrConversation = errors.New("invalid conversation")
	ErrInternal     = errors.New("internal error")
)

type Request struct {
	Text           string
	ConversationID string
}

type Result struct {
	ConversationID string  `json:"conversation_id"`
	Card           *string `json:"card"`
	Phone          *string `json:"phone"`
	Type           string  `json:"type"`
	Status         string  `json:"status"`
	Reply          *string `json:"reply"`
	Reason         *string `json:"reason"`
	Ambiguous      bool    `json:"-"`
}

type Extractor interface {
	Extract(string) Result
}

type Logger interface {
	Write(string) error
}

type Metrics interface {
	Observe(time.Duration, bool)
}

type Clarifier interface {
	Check(Request, Result) (Result, error)
}

const cardLength = 16
const phoneLength = 11

type Parser struct {
	numbers *regexp.Regexp
}

func NewParser() *Parser {
	return &Parser{numbers: regexp.MustCompile(`\+?[0-9]+`)}
}

func (p *Parser) Extract(text string) Result {
	cards := make(map[string]bool)
	phones := make(map[string]bool)
	for _, number := range p.numbers.FindAllString(text, -1) {
		digits := strings.TrimPrefix(number, "+")
		switch len(digits) {
		case cardLength:
			cards[digits] = true
		case phoneLength:
			phones[number] = true
		}
	}
	r := Result{Type: Unknown, Status: NeedsOperator}
	r.Card = single(cards)
	r.Phone = single(phones)
	r.Ambiguous = len(cards) > 1 || len(phones) > 1
	lower := strings.ToLower(text)
	block := strings.Contains(lower, "заблоки")
	unblock := strings.Contains(lower, "разблоки")
	if block && !unblock {
		r.Type = Block
	} else if unblock && !block {
		r.Type = Unblock
	}
	if r.Card != nil && r.Type != Unknown && !r.Ambiguous {
		r.Status = Parsed
	}
	if r.Status != Parsed {
		reason := "тип просьбы не определен"
		if r.Card == nil {
			reason = "карта не найдена в тексте"
		}
		if r.Ambiguous {
			reason = "реквизиты неоднозначны"
		}
		r.Reason = &reason
	}
	return r
}

func single(values map[string]bool) *string {
	if len(values) == 1 {
		for value := range values {
			return &value
		}
	}
	return nil
}
