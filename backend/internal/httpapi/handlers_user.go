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
	"sportbook/internal/payment"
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
	if !domain.ValidPhone(in.Phone) {
		writeJSON(w, http.StatusBadRequest, errBody{Error: phoneMsg})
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
	if !domain.ValidPhone(in.Phone) {
		writeJSON(w, http.StatusBadRequest, errBody{Error: phoneMsg})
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
		SessionID int64        `json:"sessionId"`
		TierID    int64        `json:"tierId"`
		UsePoints bool         `json:"usePoints"`
		Card      payment.Card `json:"card"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, err)
		return
	}
	b, err := a.booking.Book(r.Context(), claimsFrom(r).UserID, in.SessionID, in.TierID, in.UsePoints, in.Card)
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

// quote prices a tier of a session for the current user and returns what the checkout screen needs.
func (a *API) quote(w http.ResponseWriter, r *http.Request) {
	id, err := idParam(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	sess, err := a.repo.SessionByID(r.Context(), id)
	if err != nil {
		writeErr(w, err)
		return
	}
	tier, err := a.booking.Tier(r.Context(), sess, queryInt(r, "tierId"))
	if err != nil {
		writeErr(w, err)
		return
	}
	p, err := a.booking.Quote(r.Context(), claimsFrom(r).UserID, sess, tier)
	if err != nil {
		writeErr(w, err)
		return
	}
	maxPoints, err := a.booking.PointsToSpend(r.Context(), claimsFrom(r).UserID, p.Amount())
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"price": p.Amount(), "notes": p.Notes(), "session": sess, "tier": tier, "maxPoints": maxPoints})
}

func (a *API) loyalty(w http.ResponseWriter, r *http.Request) {
	v, err := a.repo.Card(r.Context(), claimsFrom(r).UserID)
	respond(w, v, err)
}

func (a *API) upgradeCard(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Tier domain.CardTier `json:"tier"`
		Card payment.Card    `json:"card"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, err)
		return
	}
	v, err := a.account.UpgradeCard(r.Context(), claimsFrom(r).UserID, in.Tier, in.Card)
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

func (a *API) myMemberships(w http.ResponseWriter, r *http.Request) {
	v, err := a.repo.UserMemberships(r.Context(), claimsFrom(r).UserID)
	respond(w, v, err)
}

func (a *API) buyMembership(w http.ResponseWriter, r *http.Request) {
	var in struct {
		PlanID int64        `json:"planId"`
		From   string       `json:"from"` // first day, YYYY-MM-DD; empty = today
		Card   payment.Card `json:"card"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, err)
		return
	}
	from := time.Now()
	if in.From != "" {
		d, err := time.ParseInLocation("2006-01-02", in.From, time.Local)
		if err != nil {
			writeErr(w, domain.ErrBadInput)
			return
		}
		from = d
	}
	from = time.Date(from.Year(), from.Month(), from.Day(), 0, 0, 0, 0, time.Local)
	if err := a.account.BuyMembership(r.Context(), claimsFrom(r).UserID, in.PlanID, from, in.Card); err != nil {
		writeErr(w, err)
		return
	}
	a.myMemberships(w, r)
}
