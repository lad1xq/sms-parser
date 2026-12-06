package application

import (
	"crypto/rand"
	"encoding/hex"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"smsservice/domain"
)

type Service struct {
	Parser        domain.Extractor
	Logger        domain.Logger
	Metrics       domain.Metrics
	Clarifier     domain.Clarifier
	MaxTextLength int
}

func (s *Service) Process(req domain.Request) (result domain.Result, err error) {
	start := time.Now()
	defer func() {
		if recover() != nil {
			result = domain.Result{}
			err = domain.ErrInternal
		}
		s.Metrics.Observe(time.Since(start), err != nil)
	}()
	text := strings.TrimFunc(req.Text, func(r rune) bool { return unicode.IsSpace(r) || r == '\uFEFF' })
	if text == "" || utf8.RuneCountInString(req.Text) > s.MaxTextLength {
		return result, domain.ErrRequest
	}
	if req.ConversationID != "" && s.Clarifier == nil {
		return result, domain.ErrConversation
	}
	result = s.Parser.Extract(req.Text)
	result.ConversationID = req.ConversationID
	if result.ConversationID == "" {
		var id [12]byte
		if _, err := rand.Read(id[:]); err != nil {
			return result, domain.ErrInternal
		}
		result.ConversationID = hex.EncodeToString(id[:])
	}
	if s.Clarifier != nil {
		result, err = s.Clarifier.Check(req, result)
		if err != nil {
			return result, err
		}
	}
	if err := s.Logger.Write(result.Status); err != nil {
		return domain.Result{}, domain.ErrInternal
	}
	return result, nil
}
