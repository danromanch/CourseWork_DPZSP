package loyalty

import (
	"context"
	"fmt"
	"log/slog"

	"sportbook/internal/domain"
	"sportbook/internal/events"
)

type Repository interface {
	Card(ctx context.Context, userID int64) (domain.LoyaltyCard, error)
	AddPoints(ctx context.Context, userID int64, points int) error
	SetBookingPoints(ctx context.Context, bookingID int64, points int) error
}

// Accrual is an Observer of BookingConfirmed: it awards bonus points.
type Accrual struct {
	repo Repository
	bus  *events.Bus
}

func NewAccrual(r Repository, b *events.Bus) *Accrual { return &Accrual{repo: r, bus: b} }

func (a *Accrual) Register() { a.bus.Subscribe(events.BookingConfirmed, a.onConfirmed) }

func (a *Accrual) onConfirmed(ctx context.Context, e events.Event) {
	if !e.Loyalty {
		return
	}
	c, err := a.repo.Card(ctx, e.UserID)
	if err != nil {
		slog.Error("accrual: card", "err", err)
		return
	}
	pts := CreatorFor(c.Tier).Create().PointsFor(e.Amount)
	if pts == 0 {
		return
	}
	if err := a.repo.AddPoints(ctx, e.UserID, pts); err != nil {
		slog.Error("accrual: add", "err", err)
		return
	}
	_ = a.repo.SetBookingPoints(ctx, e.Ref, pts)
	a.bus.Publish(ctx, events.Event{
		Type: events.BonusAwarded, UserID: e.UserID, Ref: e.Ref,
		Title: "Нараховано бонуси", Message: fmt.Sprintf("+%d балів за бронювання #%d.", pts, e.Ref),
	})
}
