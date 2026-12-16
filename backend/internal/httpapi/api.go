package httpapi

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"sportbook/internal/booking"
	"sportbook/internal/domain"
	"sportbook/internal/events"
	"sportbook/internal/service"
	"sportbook/internal/store"
)

// Repo is everything the handlers read or write directly (the store satisfies it).
type Repo interface {
	service.UserRepo
	UpdateProfile(ctx context.Context, id int64, name, phone, prefs string) error
	SetPhoto(ctx context.Context, id int64, url string) error

	ListHalls(ctx context.Context) ([]domain.Hall, error)
	HallByID(ctx context.Context, id int64) (domain.Hall, error)
	CreateHall(ctx context.Context, h domain.Hall) (domain.Hall, error)
	UpdateHall(ctx context.Context, h domain.Hall) error
	DeleteHall(ctx context.Context, id int64) error
	ListTrainers(ctx context.Context) ([]domain.Trainer, error)
	CreateTrainer(ctx context.Context, t domain.Trainer) (domain.Trainer, error)
	UpdateTrainer(ctx context.Context, t domain.Trainer) error
	DeleteTrainer(ctx context.Context, id int64) error
	ListSections(ctx context.Context, f domain.SectionFilter) ([]domain.Section, error)
	SectionByID(ctx context.Context, id int64) (domain.Section, error)
	CreateSection(ctx context.Context, s domain.Section) (domain.Section, error)
	UpdateSection(ctx context.Context, s domain.Section) error
	DeleteSection(ctx context.Context, id int64) error
	Sports(ctx context.Context) ([]string, error)
	ListSessions(ctx context.Context, q store.SessionQuery) ([]domain.Session, error)
	ListPlans(ctx context.Context, hallID, sectionID int64) ([]domain.MembershipPlan, error)
	CreatePlan(ctx context.Context, p domain.MembershipPlan) (domain.MembershipPlan, error)
	UpdatePlan(ctx context.Context, p domain.MembershipPlan) error
	DeletePlan(ctx context.Context, id int64) error
	UserMemberships(ctx context.Context, userID int64) ([]domain.UserMembership, error)
	ListTiers(ctx context.Context, hallID, sectionID int64) ([]domain.Tier, error)
	CreateTier(ctx context.Context, t domain.Tier) (domain.Tier, error)
	UpdateTier(ctx context.Context, t domain.Tier) error
	DeleteTier(ctx context.Context, id int64) error
	SessionByID(ctx context.Context, id int64) (domain.Session, error)
	CreateSession(ctx context.Context, s domain.Session) (domain.Session, error)
	DeleteSession(ctx context.Context, id int64) error

	UserBookings(ctx context.Context, userID int64) ([]domain.Booking, error)
	AllBookings(ctx context.Context) ([]domain.Booking, error)
	Card(ctx context.Context, userID int64) (domain.LoyaltyCard, error)
	ListPromotions(ctx context.Context) ([]domain.Promotion, error)
	CreatePromotion(ctx context.Context, p domain.Promotion) (domain.Promotion, error)
	SetPromotionActive(ctx context.Context, id int64, active bool) error
	UserNotifications(ctx context.Context, userID int64) ([]domain.Notification, error)
	MarkNotificationsRead(ctx context.Context, userID int64) error
	Stats(ctx context.Context) (domain.Stats, error)
}

type API struct {
	repo      Repo
	auth      *service.Auth
	account   *service.Account
	booking   *booking.Facade
	bus       *events.Bus
	uploadDir string
}

func New(r Repo, a *service.Auth, acc *service.Account, b *booking.Facade, bus *events.Bus, uploadDir string) *API {
	return &API{repo: r, auth: a, account: acc, booking: b, bus: bus, uploadDir: uploadDir}
}

func (a *API) Router() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Recoverer, middleware.Logger)

	r.Route("/api", func(r chi.Router) {
		r.Post("/auth/register", a.register)
		r.Post("/auth/login", a.login)

		// public catalog
		r.Get("/halls", a.listHalls)
		r.Get("/trainers", a.listTrainers)
		r.Get("/sports", a.listSports)
		r.Get("/sections", a.listSections)
		r.Get("/halls/{id}", a.getHall)
		r.Get("/sections/{id}", a.getSection)
		r.Get("/tiers", a.listTiers)
		r.Get("/membership-plans", a.listPlans)
		r.Get("/sessions", a.listSessions)
		r.Get("/promotions", a.activePromotions)

		r.Group(func(r chi.Router) {
			r.Use(a.requireAuth)
			r.Get("/me", a.me)
			r.Put("/me", a.updateMe)
			r.Post("/me/photo", a.uploadPhoto)
			r.Get("/sessions/{id}/quote", a.quote)
			r.Get("/bookings", a.myBookings)
			r.Post("/bookings", a.createBooking)
			r.Post("/bookings/{id}/cancel", a.cancelBooking)
			r.Get("/memberships", a.myMemberships)
			r.Post("/memberships", a.buyMembership)
			r.Get("/loyalty", a.loyalty)
			r.Post("/loyalty/upgrade", a.upgradeCard)
			r.Get("/notifications", a.notifications)
			r.Post("/notifications/read", a.readNotifications)
		})

		r.Route("/admin", func(r chi.Router) {
			r.Use(a.requireAuth, requireAdmin)
			r.Get("/stats", a.stats)
			r.Get("/bookings", a.allBookings)
			r.Post("/halls", a.createHall)
			r.Put("/halls/{id}", a.updateHall)
			r.Delete("/halls/{id}", a.deleteHall)
			r.Post("/trainers", a.createTrainer)
			r.Put("/trainers/{id}", a.updateTrainer)
			r.Delete("/trainers/{id}", a.deleteTrainer)
			r.Post("/sections", a.createSection)
			r.Put("/sections/{id}", a.updateSection)
			r.Delete("/sections/{id}", a.deleteSection)
			r.Post("/membership-plans", a.createPlan)
			r.Put("/membership-plans/{id}", a.updatePlan)
			r.Delete("/membership-plans/{id}", a.deletePlan)
			r.Post("/tiers", a.createTier)
			r.Put("/tiers/{id}", a.updateTier)
			r.Delete("/tiers/{id}", a.deleteTier)
			r.Post("/sessions", a.createSession)
			r.Delete("/sessions/{id}", a.deleteSession)
			r.Get("/promotions", a.allPromotions)
			r.Post("/promotions", a.createPromotion)
			r.Post("/promotions/{id}/toggle", a.togglePromotion)
		})
	})
	r.Handle("/uploads/*", http.StripPrefix("/uploads/", http.FileServer(http.Dir(a.uploadDir))))
	return r
}
