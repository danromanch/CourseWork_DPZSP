// Package payment hides the payment provider behind our own interface (GoF Adapter).
package payment

import (
	"context"
	"fmt"
	"sync/atomic"

	"sportbook/internal/domain"
)

// Gateway is the interface the application depends on.
type Gateway interface {
	Charge(ctx context.Context, userID int64, amount float64, description string) (ref string, err error)
}

// legacyProvider imitates a third-party SDK with a different API shape.
type legacyProvider struct{ seq atomic.Int64 }

func (p *legacyProvider) MakeTransaction(cents int64, memo string) (txID string, code int) {
	if cents < 0 {
		return "", 400
	}
	return fmt.Sprintf("TX-%06d", p.seq.Add(1)), 0
}

// Adapter makes the provider look like Gateway.
type Adapter struct{ provider *legacyProvider }

func NewSimulated() *Adapter { return &Adapter{provider: &legacyProvider{}} }

func (a *Adapter) Charge(_ context.Context, userID int64, amount float64, description string) (string, error) {
	tx, code := a.provider.MakeTransaction(int64(amount*100), fmt.Sprintf("u%d: %s", userID, description))
	if code != 0 {
		return "", domain.ErrPayment
	}
	return tx, nil
}
