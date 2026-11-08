package httpapi

import (
	"context"
	"net/http"
	"strings"

	"sportbook/internal/domain"
	"sportbook/internal/service"
)

type ctxKey struct{}

func claimsFrom(r *http.Request) *service.Claims {
	c, _ := r.Context().Value(ctxKey{}).(*service.Claims)
	return c
}

func (a *API) requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := r.Header.Get("Authorization")
		tok := strings.TrimPrefix(h, "Bearer ")
		if tok == "" || tok == h {
			writeJSON(w, http.StatusUnauthorized, errBody{Error: "потрібна авторизація"})
			return
		}
		c, err := a.auth.Parse(tok)
		if err != nil {
			writeJSON(w, http.StatusUnauthorized, errBody{Error: "сесія недійсна"})
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, c)))
	})
}

func requireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if c := claimsFrom(r); c == nil || c.Role != domain.RoleAdmin {
			writeErr(w, domain.ErrForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}
