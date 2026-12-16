// Package events is a tiny synchronous event bus (GoF Observer).
package events

import (
	"context"
	"sync"
)

type Type string

const (
	BookingConfirmed Type = "booking.confirmed"
	BookingCancelled Type = "booking.cancelled"
	BonusAwarded     Type = "bonus.awarded"
	PromoPublished   Type = "promo.published"
	SectionCreated   Type = "section.created"
	ReminderDue      Type = "reminder.due"
)

type Event struct {
	Type    Type
	UserID  int64 // 0 means "all users"
	Title   string
	Message string
	Amount  float64 // booking price for BookingConfirmed
	Loyalty bool    // whether the booked hall or section takes part in the loyalty program
	Ref     int64   // booking id
}

type Handler func(ctx context.Context, e Event)

type Bus struct {
	mu       sync.RWMutex
	handlers map[Type][]Handler
}

func NewBus() *Bus { return &Bus{handlers: map[Type][]Handler{}} }

func (b *Bus) Subscribe(t Type, h Handler) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.handlers[t] = append(b.handlers[t], h)
}

func (b *Bus) Publish(ctx context.Context, e Event) {
	b.mu.RLock()
	hs := append([]Handler(nil), b.handlers[e.Type]...)
	b.mu.RUnlock()
	for _, h := range hs {
		h(ctx, e)
	}
}
