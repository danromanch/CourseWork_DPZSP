package events

import (
	"context"
	"testing"
)

func TestPublishReachesAllSubscribers(t *testing.T) {
	b := NewBus()
	n := 0
	b.Subscribe(BonusAwarded, func(context.Context, Event) { n++ })
	b.Subscribe(BonusAwarded, func(context.Context, Event) { n++ })
	b.Subscribe(PromoPublished, func(context.Context, Event) { n += 10 })
	b.Publish(context.Background(), Event{Type: BonusAwarded})
	if n != 2 {
		t.Fatalf("got %d", n)
	}
}
