// Package httpapi exposes the REST API.
package httpapi

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"sportbook/internal/domain"
	"sportbook/internal/payment"
)

type errBody struct {
	Error string `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if v != nil {
		_ = json.NewEncoder(w).Encode(v)
	}
}

// writeErr maps domain errors to HTTP statuses in one place (DRY).
const phoneMsg = "Невірний номер телефону. Приклад: +380501234567 або 0501234567"

func writeErr(w http.ResponseWriter, err error) {
	status, msg := http.StatusInternalServerError, "internal error"
	switch {
	case errors.Is(err, domain.ErrNotFound):
		status, msg = http.StatusNotFound, "не знайдено"
	case errors.Is(err, domain.ErrBadInput):
		status, msg = http.StatusBadRequest, "некоректні дані"
	case errors.Is(err, domain.ErrConflict):
		status, msg = http.StatusConflict, "вже існує"
	case errors.Is(err, domain.ErrSessionFull):
		status, msg = http.StatusConflict, "місць немає"
	case errors.Is(err, domain.ErrInvalidState):
		status, msg = http.StatusConflict, "дія недоступна для поточного статусу"
	case errors.Is(err, domain.ErrForbidden):
		status, msg = http.StatusForbidden, "доступ заборонено"
	case errors.Is(err, domain.ErrUnauthorized):
		status, msg = http.StatusUnauthorized, "невірний email або пароль"
	case errors.Is(err, domain.ErrPayment):
		status, msg = http.StatusPaymentRequired, "оплата не пройшла"
		if reason, ok := payment.Reason(err); ok {
			msg = reason
		}
	default:
		slog.Error("request failed", "err", err)
	}
	writeJSON(w, status, errBody{Error: msg})
}

func decode(r *http.Request, v any) error {
	r.Body = http.MaxBytesReader(nil, r.Body, 1<<20)
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		return domain.ErrBadInput
	}
	return nil
}

func idParam(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		return 0, domain.ErrBadInput
	}
	return id, nil
}

func queryInt(r *http.Request, key string) int64 {
	v, _ := strconv.ParseInt(r.URL.Query().Get(key), 10, 64)
	return v
}
