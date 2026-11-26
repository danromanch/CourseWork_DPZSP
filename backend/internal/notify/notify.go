// Package notify delivers notifications. Channels are adapters behind one interface.
package notify

import (
	"context"
	"log/slog"

	"sportbook/internal/events"
)

// Channel is the target interface; InApp and EmailLog are adapters to concrete outputs.
type Channel interface {
	Send(ctx context.Context, userID int64, title, body string) error
}

type Inbox interface {
	AddNotification(ctx context.Context, userID int64, title, body string) error
	AddNotificationForAll(ctx context.Context, title, body string) error
}

type InApp struct{ Inbox Inbox }

func (c InApp) Send(ctx context.Context, userID int64, title, body string) error {
	if userID == 0 {
		return c.Inbox.AddNotificationForAll(ctx, title, body)
	}
	return c.Inbox.AddNotification(ctx, userID, title, body)
}

// EmailLog imitates e-mail delivery by writing to the log.
type EmailLog struct{}

func (EmailLog) Send(_ context.Context, userID int64, title, body string) error {
	slog.Info("email", "user", userID, "subject", title, "body", body)
	return nil
}

// Service subscribes to domain events and fans them out to every channel.
type Service struct{ channels []Channel }

func New(channels ...Channel) *Service { return &Service{channels: channels} }

func (s *Service) Register(bus *events.Bus) {
	for _, t := range []events.Type{
		events.BookingConfirmed, events.BookingCancelled, events.BonusAwarded,
		events.PromoPublished, events.SectionCreated, events.ReminderDue,
	} {
		bus.Subscribe(t, s.handle)
	}
}

func (s *Service) handle(ctx context.Context, e events.Event) {
	for _, c := range s.channels {
		if err := c.Send(ctx, e.UserID, e.Title, e.Message); err != nil {
			slog.Error("notify failed", "err", err)
		}
	}
}
