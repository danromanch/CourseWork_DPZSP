package httpapi

import (
	"fmt"
	"net/http"
	"strings"

	"sportbook/internal/domain"
	"sportbook/internal/events"
)

func (a *API) stats(w http.ResponseWriter, r *http.Request) {
	v, err := a.repo.Stats(r.Context())
	respond(w, v, err)
}

func (a *API) allBookings(w http.ResponseWriter, r *http.Request) {
	v, err := a.repo.AllBookings(r.Context())
	respond(w, v, err)
}

func (a *API) createHall(w http.ResponseWriter, r *http.Request) {
	var h domain.Hall
	if err := decode(r, &h); err != nil || strings.TrimSpace(h.Name) == "" || h.Capacity <= 0 {
		writeErr(w, domain.ErrBadInput)
		return
	}
	v, err := a.repo.CreateHall(r.Context(), h)
	created(w, v, err)
}

func (a *API) updateHall(w http.ResponseWriter, r *http.Request) {
	id, err := idParam(r)
	var h domain.Hall
	if err != nil || decode(r, &h) != nil || h.Capacity <= 0 {
		writeErr(w, domain.ErrBadInput)
		return
	}
	h.ID = id
	done(w, a.repo.UpdateHall(r.Context(), h))
}

func (a *API) deleteHall(w http.ResponseWriter, r *http.Request) {
	id, err := idParam(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	done(w, a.repo.DeleteHall(r.Context(), id))
}

func (a *API) createTrainer(w http.ResponseWriter, r *http.Request) {
	var t domain.Trainer
	if err := decode(r, &t); err != nil || strings.TrimSpace(t.Name) == "" {
		writeErr(w, domain.ErrBadInput)
		return
	}
	v, err := a.repo.CreateTrainer(r.Context(), t)
	created(w, v, err)
}

func (a *API) updateTrainer(w http.ResponseWriter, r *http.Request) {
	id, err := idParam(r)
	var t domain.Trainer
	if err != nil || decode(r, &t) != nil || strings.TrimSpace(t.Name) == "" {
		writeErr(w, domain.ErrBadInput)
		return
	}
	t.ID = id
	done(w, a.repo.UpdateTrainer(r.Context(), t))
}

func (a *API) deleteTrainer(w http.ResponseWriter, r *http.Request) {
	id, err := idParam(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	done(w, a.repo.DeleteTrainer(r.Context(), id))
}

func validSection(s domain.Section) bool {
	return strings.TrimSpace(s.Name) != "" && strings.TrimSpace(s.Sport) != "" && s.HallID > 0
}

func (a *API) createSection(w http.ResponseWriter, r *http.Request) {
	var s domain.Section
	if err := decode(r, &s); err != nil || !validSection(s) {
		writeErr(w, domain.ErrBadInput)
		return
	}
	v, err := a.repo.CreateSection(r.Context(), s)
	if err == nil {
		a.bus.Publish(r.Context(), events.Event{
			Type: events.SectionCreated, Title: "Нова секція",
			Message: fmt.Sprintf("Відкрито секцію «%s» (%s).", v.Name, v.Sport),
		})
	}
	created(w, v, err)
}

func (a *API) updateSection(w http.ResponseWriter, r *http.Request) {
	id, err := idParam(r)
	var s domain.Section
	if err != nil || decode(r, &s) != nil || !validSection(s) {
		writeErr(w, domain.ErrBadInput)
		return
	}
	s.ID = id
	done(w, a.repo.UpdateSection(r.Context(), s))
}

func (a *API) deleteSection(w http.ResponseWriter, r *http.Request) {
	id, err := idParam(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	done(w, a.repo.DeleteSection(r.Context(), id))
}

func (a *API) createSession(w http.ResponseWriter, r *http.Request) {
	var s domain.Session
	if err := decode(r, &s); err != nil || s.Capacity <= 0 || !s.EndsAt.After(s.StartsAt) || s.HallID == 0 {
		writeErr(w, domain.ErrBadInput)
		return
	}
	if s.Kind != domain.KindHall {
		s.Kind = domain.KindSection
		if s.SectionID == nil {
			writeErr(w, domain.ErrBadInput)
			return
		}
		sec, err := a.repo.SectionByID(r.Context(), *s.SectionID)
		if err != nil {
			writeErr(w, domain.ErrBadInput)
			return
		}
		if s.Title == "" {
			s.Title = sec.Name
		}
		s.IsPool = strings.EqualFold(sec.Sport, "swimming") || strings.EqualFold(sec.Sport, "плавання")
		s.HallID = sec.HallID
	} else if s.Title == "" {
		s.Title = "Оренда залу"
	}
	v, err := a.repo.CreateSession(r.Context(), s)
	created(w, v, err)
}

func (a *API) deleteSession(w http.ResponseWriter, r *http.Request) {
	id, err := idParam(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	done(w, a.repo.DeleteSession(r.Context(), id))
}

func (a *API) allPromotions(w http.ResponseWriter, r *http.Request) {
	v, err := a.repo.ListPromotions(r.Context())
	respond(w, v, err)
}

func (a *API) createPromotion(w http.ResponseWriter, r *http.Request) {
	var p domain.Promotion
	if err := decode(r, &p); err != nil || strings.TrimSpace(p.Title) == "" || p.Percent <= 0 || p.Percent > 100 {
		writeErr(w, domain.ErrBadInput)
		return
	}
	p.Active = true
	v, err := a.repo.CreatePromotion(r.Context(), p)
	if err == nil {
		a.bus.Publish(r.Context(), events.Event{
			Type: events.PromoPublished, Title: "Нова акція",
			Message: fmt.Sprintf("%s: знижка %.0f%%.", v.Title, v.Percent),
		})
	}
	created(w, v, err)
}

func (a *API) togglePromotion(w http.ResponseWriter, r *http.Request) {
	id, err := idParam(r)
	var in struct {
		Active bool `json:"active"`
	}
	if err != nil || decode(r, &in) != nil {
		writeErr(w, domain.ErrBadInput)
		return
	}
	done(w, a.repo.SetPromotionActive(r.Context(), id, in.Active))
}

func created(w http.ResponseWriter, v any, err error) {
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, v)
}

func done(w http.ResponseWriter, err error) {
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func validTier(t domain.Tier) bool {
	owners := 0
	if t.HallID != nil {
		owners++
	}
	if t.SectionID != nil {
		owners++
	}
	return owners == 1 && strings.TrimSpace(t.Name) != "" && t.Price >= 0
}

func (a *API) createTier(w http.ResponseWriter, r *http.Request) {
	var t domain.Tier
	if err := decode(r, &t); err != nil || !validTier(t) {
		writeErr(w, domain.ErrBadInput)
		return
	}
	v, err := a.repo.CreateTier(r.Context(), t)
	created(w, v, err)
}

func (a *API) updateTier(w http.ResponseWriter, r *http.Request) {
	id, err := idParam(r)
	var t domain.Tier
	if err != nil || decode(r, &t) != nil || !validTier(t) {
		writeErr(w, domain.ErrBadInput)
		return
	}
	t.ID = id
	done(w, a.repo.UpdateTier(r.Context(), t))
}

func (a *API) deleteTier(w http.ResponseWriter, r *http.Request) {
	id, err := idParam(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	done(w, a.repo.DeleteTier(r.Context(), id))
}

func validPlan(p domain.MembershipPlan) bool {
	owners := 0
	if p.HallID != nil {
		owners++
	}
	if p.SectionID != nil {
		owners++
	}
	return owners == 1 && strings.TrimSpace(p.Name) != "" && (p.Kind == "monthly" || p.Kind == "corporate") &&
		p.Price >= 0 && p.Days > 0 && p.DiscountPercent >= 1 && p.DiscountPercent <= 100
}

func (a *API) createPlan(w http.ResponseWriter, r *http.Request) {
	var p domain.MembershipPlan
	if err := decode(r, &p); err != nil || !validPlan(p) {
		writeErr(w, domain.ErrBadInput)
		return
	}
	v, err := a.repo.CreatePlan(r.Context(), p)
	created(w, v, err)
}

func (a *API) updatePlan(w http.ResponseWriter, r *http.Request) {
	id, err := idParam(r)
	var p domain.MembershipPlan
	if err != nil || decode(r, &p) != nil || !validPlan(p) {
		writeErr(w, domain.ErrBadInput)
		return
	}
	p.ID = id
	done(w, a.repo.UpdatePlan(r.Context(), p))
}

func (a *API) deletePlan(w http.ResponseWriter, r *http.Request) {
	id, err := idParam(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	done(w, a.repo.DeletePlan(r.Context(), id))
}
