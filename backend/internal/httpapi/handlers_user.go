package httpapi

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"sportbook/internal/domain"
)

type authReq struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Name     string `json:"name"`
	Phone    string `json:"phone"`
}

type authResp struct {
	Token string      `json:"token"`
	User  domain.User `json:"user"`
}

func (a *API) register(w http.ResponseWriter, r *http.Request) {
	var in authReq
	if err := decode(r, &in); err != nil {
		writeErr(w, err)
		return
	}
	u, tok, err := a.auth.Register(r.Context(), in.Email, in.Password, in.Name, in.Phone)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, authResp{Token: tok, User: u})
}

func (a *API) login(w http.ResponseWriter, r *http.Request) {
	var in authReq
	if err := decode(r, &in); err != nil {
		writeErr(w, err)
		return
	}
	u, tok, err := a.auth.Login(r.Context(), in.Email, in.Password)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, authResp{Token: tok, User: u})
}

func (a *API) me(w http.ResponseWriter, r *http.Request) {
	u, err := a.repo.UserByID(r.Context(), claimsFrom(r).UserID)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, u)
}

func (a *API) updateMe(w http.ResponseWriter, r *http.Request) {
	var in struct{ Name, Phone, Preferences string }
	if err := decode(r, &in); err != nil || strings.TrimSpace(in.Name) == "" {
		writeErr(w, domain.ErrBadInput)
		return
	}
	id := claimsFrom(r).UserID
	if err := a.repo.UpdateProfile(r.Context(), id, in.Name, in.Phone, in.Preferences); err != nil {
		writeErr(w, err)
		return
	}
	a.me(w, r)
}

var photoExt = map[string]string{"image/jpeg": ".jpg", "image/png": ".png", "image/webp": ".webp"}

func (a *API) uploadPhoto(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 3<<20)
	file, _, err := r.FormFile("photo")
	if err != nil {
		writeErr(w, domain.ErrBadInput)
		return
	}
	defer file.Close()
	head := make([]byte, 512)
	n, _ := io.ReadFull(file, head)
	ext, ok := photoExt[http.DetectContentType(head[:n])]
	if !ok {
		writeErr(w, domain.ErrBadInput)
		return
	}
	if err := os.MkdirAll(a.uploadDir, 0o755); err != nil {
		writeErr(w, err)
		return
	}
	id := claimsFrom(r).UserID
	name := fmt.Sprintf("u%d-%d%s", id, time.Now().UnixNano(), ext)
	dst, err := os.Create(filepath.Join(a.uploadDir, name))
	if err != nil {
		writeErr(w, err)
		return
	}
	defer dst.Close()
	if _, err := dst.Write(head[:n]); err != nil {
		writeErr(w, err)
		return
	}
	if _, err := io.Copy(dst, file); err != nil {
		writeErr(w, err)
		return
	}
	if err := a.repo.SetPhoto(r.Context(), id, "/uploads/"+name); err != nil {
		writeErr(w, err)
		return
	}
	a.me(w, r)
}

func (a *API) myBookings(w http.ResponseWriter, r *http.Request) {
	v, err := a.repo.UserBookings(r.Context(), claimsFrom(r).UserID)
	respond(w, v, err)
}

func (a *API) createBooking(w http.ResponseWriter, r *http.Request) {
	var in struct {
		SessionID int64 `json:"sessionId"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, err)
		return
	}
	b, err := a.booking.Book(r.Context(), claimsFrom(r).UserID, in.SessionID)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, b)
}

func (a *API) cancelBooking(w http.ResponseWriter, r *http.Request) {
	id, err := idParam(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	c := claimsFrom(r)
	if err := a.booking.Cancel(r.Context(), c.UserID, id, c.Role == domain.RoleAdmin); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "cancelled"})
}

func (a *API) quote(w http.ResponseWriter, r *http.Request) {
	id, err := idParam(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	s, err := a.repo.SessionByID(r.Context(), id)
	if err != nil {
		writeErr(w, err)
		return
	}
	p, err := a.booking.Quote(r.Context(), claimsFrom(r).UserID, s)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"price": p.Amount(), "notes": p.Notes(), "basePrice": s.Price})
}

func (a *API) myMemberships(w http.ResponseWriter, r *http.Request) {
	v, err := a.repo.UserMemberships(r.Context(), claimsFrom(r).UserID)
	respond(w, v, err)
}

func (a *API) buyMembership(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Type domain.MembershipType `json:"type"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, err)
		return
	}
	m, err := a.account.BuyMembership(r.Context(), claimsFrom(r).UserID, in.Type)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, m)
}

func (a *API) loyalty(w http.ResponseWriter, r *http.Request) {
	v, err := a.repo.Card(r.Context(), claimsFrom(r).UserID)
	respond(w, v, err)
}

func (a *API) upgradeCard(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Tier domain.CardTier `json:"tier"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, err)
		return
	}
	v, err := a.account.UpgradeCard(r.Context(), claimsFrom(r).UserID, in.Tier)
	respond(w, v, err)
}

func (a *API) notifications(w http.ResponseWriter, r *http.Request) {
	v, err := a.repo.UserNotifications(r.Context(), claimsFrom(r).UserID)
	respond(w, v, err)
}

func (a *API) readNotifications(w http.ResponseWriter, r *http.Request) {
	if err := a.repo.MarkNotificationsRead(r.Context(), claimsFrom(r).UserID); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func respond(w http.ResponseWriter, v any, err error) {
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}
