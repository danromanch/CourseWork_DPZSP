package booking

import (
	"context"
	"fmt"
	"strings"

	"sportbook/internal/domain"
	"sportbook/internal/events"
	"sportbook/internal/payment"
	"sportbook/internal/pricing"
)

// Narrow interfaces (ISP): the facade only sees what it needs.
type Repository interface {
	SessionByID(ctx context.Context, id int64) (domain.Session, error)
	TierByID(ctx context.Context, id int64) (domain.Tier, error)
	CreatePending(ctx context.Context, userID, sessionID int64, tier domain.Tier, price float64) (domain.Booking, error)
	BookingByID(ctx context.Context, id int64) (domain.Booking, error)
	SetBookingStatus(ctx context.Context, id int64, status domain.BookingStatus, ref string) error
}

type Customer interface {
	Card(ctx context.Context, userID int64) (domain.LoyaltyCard, error)
	BestPromoPercent(ctx context.Context) (float64, error)
}

// Facade hides availability, pricing, payment and notification behind two calls (GoF Facade).
// It is also a GRASP Pure Fabrication: it has no counterpart in the domain.
type Facade struct {
	repo     Repository
	customer Customer
	gateway  payment.Gateway
	bus      *events.Bus
}

func NewFacade(r Repository, c Customer, g payment.Gateway, b *events.Bus) *Facade {
	return &Facade{repo: r, customer: c, gateway: g, bus: b}
}

// Tier checks that the tier belongs to the hall or section of the session.
func (f *Facade) Tier(ctx context.Context, sess domain.Session, tierID int64) (domain.Tier, error) {
	t, err := f.repo.TierByID(ctx, tierID)
	if err != nil {
		return t, domain.ErrBadInput
	}
	ownsSection := sess.Kind == domain.KindSection && t.SectionID != nil && sess.SectionID != nil && *t.SectionID == *sess.SectionID
	ownsHall := sess.Kind == domain.KindHall && t.HallID != nil && *t.HallID == sess.HallID
	if !ownsSection && !ownsHall {
		return t, domain.ErrBadInput
	}
	return t, nil
}

// Quote returns the price of a tier for the user without reserving anything.
func (f *Facade) Quote(ctx context.Context, userID int64, sess domain.Session, tier domain.Tier) (pricing.Price, error) {
	card, err := f.customer.Card(ctx, userID)
	if err != nil {
		return nil, err
	}
	promo, err := f.customer.BestPromoPercent(ctx)
	if err != nil {
		return nil, err
	}
	return pricing.Calculate(pricing.Input{Session: sess, Tier: tier, CardTier: card.Tier, PromoPercent: promo}), nil
}

// Book reserves a seat, charges the card and confirms the booking.
func (f *Facade) Book(ctx context.Context, userID, sessionID, tierID int64, card payment.Card) (domain.Booking, error) {
	sess, err := f.repo.SessionByID(ctx, sessionID)
	if err != nil {
		return domain.Booking{}, err
	}
	tier, err := f.Tier(ctx, sess, tierID)
	if err != nil {
		return domain.Booking{}, err
	}
	price, err := f.Quote(ctx, userID, sess, tier)
	if err != nil {
		return domain.Booking{}, err
	}
	b, err := f.repo.CreatePending(ctx, userID, sessionID, tier, price.Amount())
	if err != nil {
		return domain.Booking{}, err
	}

	ref := ""
	if price.Amount() > 0 {
		ref, err = f.gateway.Charge(ctx, payment.Request{
			UserID: userID, Amount: price.Amount(), Description: fmt.Sprintf("booking #%d", b.ID), Card: card,
		})
		if err != nil {
			f.transition(ctx, b, StateOf(b.Status).Cancel)
			return domain.Booking{}, err
		}
	}
	next, err := StateOf(b.Status).Confirm()
	if err != nil {
		return domain.Booking{}, err
	}
	if err := f.repo.SetBookingStatus(ctx, b.ID, next.Status(), ref); err != nil {
		return domain.Booking{}, err
	}
	b, err = f.repo.BookingByID(ctx, b.ID)
	if err != nil {
		return b, err
	}
	b.PriceBreakdown = strings.Join(price.Notes(), "; ")
	f.bus.Publish(ctx, events.Event{
		Type: events.BookingConfirmed, UserID: userID, Ref: b.ID, Amount: b.Price, Loyalty: sess.LoyaltyEnabled,
		Title:   "Бронювання підтверджено",
		Message: fmt.Sprintf("%s («%s»), %s. Сума: %.2f грн.", b.SessionTitle, tier.Name, b.StartsAt.Format("02.01 15:04"), b.Price),
	})
	if fresh, err := f.repo.BookingByID(ctx, b.ID); err == nil { // points are awarded by an observer
		fresh.PriceBreakdown = b.PriceBreakdown
		b = fresh
	}
	return b, nil
}

// Cancel moves a booking to the cancelled state if the current state allows it.
func (f *Facade) Cancel(ctx context.Context, userID, bookingID int64, isAdmin bool) error {
	b, err := f.repo.BookingByID(ctx, bookingID)
	if err != nil {
		return err
	}
	if b.UserID != userID && !isAdmin {
		return domain.ErrForbidden
	}
	next, err := StateOf(b.Status).Cancel()
	if err != nil {
		return err
	}
	if err := f.repo.SetBookingStatus(ctx, b.ID, next.Status(), ""); err != nil {
		return err
	}
	f.bus.Publish(ctx, events.Event{
		Type: events.BookingCancelled, UserID: b.UserID, Ref: b.ID,
		Title: "Бронювання скасовано", Message: fmt.Sprintf("%s, %s.", b.SessionTitle, b.StartsAt.Format("02.01 15:04")),
	})
	return nil
}

func (f *Facade) transition(ctx context.Context, b domain.Booking, step func() (State, error)) {
	if next, err := step(); err == nil {
		_ = f.repo.SetBookingStatus(ctx, b.ID, next.Status(), "")
	}
}
