package httpapi

import (
	"net/http"
	"time"

	"sportbook/internal/domain"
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

func (a *API) listSessions(w http.ResponseWriter, r *http.Request) {
	v, err := a.repo.ListSessions(r.Context(), queryInt(r, "sectionId"), queryInt(r, "hallId"), time.Now())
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
