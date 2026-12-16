package httpapi

import (
	"net/http"
	"time"

	"sportbook/internal/domain"
	"sportbook/internal/store"
)

func (a *API) listHalls(w http.ResponseWriter, r *http.Request) {
	v, err := a.repo.ListHalls(r.Context())
	respond(w, v, err)
}

func (a *API) listTrainers(w http.ResponseWriter, r *http.Request) {
	v, err := a.repo.ListTrainers(r.Context())
	respond(w, v, err)
}

func (a *API) listSports(w http.ResponseWriter, r *http.Request) {
	v, err := a.repo.Sports(r.Context())
	respond(w, v, err)
}

func (a *API) listSections(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	v, err := a.repo.ListSections(r.Context(), domain.SectionFilter{
		Sport: q.Get("sport"), Level: q.Get("level"), AgeGroup: q.Get("age"),
	})
	respond(w, v, err)
}

func (a *API) getSection(w http.ResponseWriter, r *http.Request) {
	id, err := idParam(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	v, err := a.repo.SectionByID(r.Context(), id)
	respond(w, v, err)
}

func (a *API) getHall(w http.ResponseWriter, r *http.Request) {
	id, err := idParam(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	v, err := a.repo.HallByID(r.Context(), id)
	respond(w, v, err)
}

func (a *API) listPlans(w http.ResponseWriter, r *http.Request) {
	v, err := a.repo.ListPlans(r.Context(), queryInt(r, "hallId"), queryInt(r, "sectionId"))
	respond(w, v, err)
}

func (a *API) listTiers(w http.ResponseWriter, r *http.Request) {
	v, err := a.repo.ListTiers(r.Context(), queryInt(r, "hallId"), queryInt(r, "sectionId"))
	respond(w, v, err)
}

// listSessions returns the slots of one section or hall in [from, to) for the booking calendar.
func (a *API) listSessions(w http.ResponseWriter, r *http.Request) {
	q := store.SessionQuery{
		SectionID: queryInt(r, "sectionId"), HallID: queryInt(r, "hallId"),
		Kind: domain.SessionKind(r.URL.Query().Get("kind")), From: time.Now(), To: time.Now().AddDate(0, 3, 0),
	}
	if t, err := time.Parse("2006-01-02", r.URL.Query().Get("from")); err == nil && t.After(q.From.AddDate(0, 0, -1)) {
		q.From = t
	}
	if t, err := time.Parse("2006-01-02", r.URL.Query().Get("to")); err == nil {
		q.To = t
	}
	v, err := a.repo.ListSessions(r.Context(), q)
	respond(w, v, err)
}

func (a *API) activePromotions(w http.ResponseWriter, r *http.Request) {
	all, err := a.repo.ListPromotions(r.Context())
	if err != nil {
		writeErr(w, err)
		return
	}
	out := []domain.Promotion{}
	for _, p := range all {
		if p.Active {
			out = append(out, p)
		}
	}
	writeJSON(w, http.StatusOK, out)
}
