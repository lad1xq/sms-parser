package adapters

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"regexp"
	"time"
	"unicode/utf8"

	"smsservice/application"
	"smsservice/domain"
)

var conversationPattern = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

func NewHandler(service *application.Service, metrics *Counters, maxBytes int64) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /sms/parse", func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBytes))
		if err != nil || !utf8.Valid(data) {
			metrics.Observe(time.Since(start), true)
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "неверный запрос"})
			return
		}
		req, err := decodeRequest(data)
		if err != nil {
			metrics.Observe(time.Since(start), true)
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "неверный запрос"})
			return
		}
		result, err := service.Process(req)
		if errors.Is(err, domain.ErrRequest) || errors.Is(err, domain.ErrConversation) {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "неверный текст или диалог"})
		} else if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "внутренняя ошибка сервиса"})
		} else {
			writeJSON(w, http.StatusOK, result)
		}
	})
	mux.HandleFunc("GET /metrics", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		if _, err := io.WriteString(w, metrics.Text()); err != nil {
			return
		}
	})
	return mux
}

func decodeRequest(data []byte) (domain.Request, error) {
	var fields map[string]json.RawMessage
	var req domain.Request
	if err := json.Unmarshal(data, &fields); err != nil || fields == nil {
		return req, domain.ErrRequest
	}
	for key := range fields {
		if key != "text" && key != "conversation_id" {
			return req, domain.ErrRequest
		}
	}
	if err := json.Unmarshal(fields["text"], &req.Text); err != nil {
		return req, domain.ErrRequest
	}
	if raw, ok := fields["conversation_id"]; ok {
		if err := json.Unmarshal(raw, &req.ConversationID); err != nil || !conversationPattern.MatchString(req.ConversationID) {
			return req, domain.ErrRequest
		}
	}
	return req, nil
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	data, err := json.Marshal(value)
	if err != nil {
		status = http.StatusInternalServerError
		data = []byte(`{"error":"внутренняя ошибка сервиса"}`)
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if _, err := w.Write(data); err != nil {
		return
	}
}
