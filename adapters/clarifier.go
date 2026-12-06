package adapters

import (
	"encoding/json"
	"os"
	"strings"
	"sync"
	"time"

	"smsservice/domain"
)

type TestBank struct {
	Available bool              `json:"available"`
	Cards     map[string]string `json:"cards"`
}

func LoadBank(path string) (TestBank, error) {
	var bank TestBank
	data, err := os.ReadFile(path)
	if err != nil {
		return bank, err
	}
	err = json.Unmarshal(data, &bank)
	return bank, err
}

type dialog struct {
	result  domain.Result
	choice  bool
	expires time.Time
}

type TestClarifier struct {
	mu      sync.Mutex
	bank    TestBank
	dialogs map[string]dialog
	limit   int
	ttl     time.Duration
}

func NewClarifier(bank TestBank, limit int, ttl time.Duration) *TestClarifier {
	return &TestClarifier{bank: bank, dialogs: make(map[string]dialog), limit: limit, ttl: ttl}
}

func (c *TestClarifier) Check(req domain.Request, r domain.Result) (domain.Result, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := time.Now()
	for id, d := range c.dialogs {
		if !now.Before(d.expires) {
			delete(c.dialogs, id)
		}
	}
	repeated := req.ConversationID != ""
	if repeated {
		d, ok := c.dialogs[req.ConversationID]
		if !ok {
			return r, domain.ErrConversation
		}
		delete(c.dialogs, req.ConversationID)
		answer := strings.TrimSpace(req.Text)
		if d.choice && (answer == "1" || answer == "2") {
			r = d.result
			r.Type = domain.Block
			if answer == "2" {
				r.Type = domain.Unblock
			}
		}
	}
	r.Status = domain.NeedsOperator
	r.Reply = nil
	if !c.bank.Available {
		reason := "тестовая проверка недоступна"
		r.Reason = &reason
		return r, nil
	}
	if r.Card == nil || r.Ambiguous {
		return r, nil
	}
	phone, found := c.bank.Cards[*r.Card]
	verified := found && (r.Phone == nil || strings.TrimPrefix(*r.Phone, "+") == phone)
	if verified && r.Type != domain.Unknown {
		r.Status = domain.Parsed
		r.Reason = nil
		return r, nil
	}
	reason := "реквизиты не найдены в тестовой базе"
	if verified {
		reason = "тип просьбы не определен"
	}
	r.Reason = &reason
	if repeated {
		return r, nil
	}
	if len(c.dialogs) >= c.limit {
		reason := "достигнут лимит ожидающих диалогов"
		r.Reason = &reason
		return r, nil
	}
	choice := verified && r.Type == domain.Unknown
	reply := "проверьте номер карты и телефон и отправьте исправленный SMS"
	if choice {
		reply = "уточните просьбу: 1 — блокировка, 2 — разблокировка"
	}
	r.Status = domain.NeedsClarification
	r.Reply = &reply
	c.dialogs[r.ConversationID] = dialog{result: r, choice: choice, expires: now.Add(c.ttl)}
	return r, nil
}
