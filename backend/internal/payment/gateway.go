// Package payment hides the payment provider behind our own interface (GoF Adapter).
package payment

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"time"

	"sportbook/internal/domain"
)

// TestCardNumber is the only card number the simulated provider approves.
const TestCardNumber = "4111111111111111"

// Card is the data entered on the payment screen. It is never stored.
type Card struct {
	Number string `json:"number"`
	Expiry string `json:"expiry"` // MM/YY
	CVC    string `json:"cvc"`
	Holder string `json:"holder"`
}

// Request is what the application asks the gateway to charge.
type Request struct {
	UserID      int64
	Amount      float64
	Description string
	Card        Card
}

// Gateway is the interface the application depends on.
type Gateway interface {
	Charge(ctx context.Context, req Request) (ref string, err error)
}

// Error carries a user-facing reason and matches domain.ErrPayment.
type Error struct{ Reason string }

func (e *Error) Error() string        { return e.Reason }
func (e *Error) Is(target error) bool { return target == domain.ErrPayment }

// Reason extracts the message of a payment error, if err is one.
func Reason(err error) (string, bool) {
	var pe *Error
	if errors.As(err, &pe) {
		return pe.Reason, true
	}
	return "", false
}

// legacyProvider imitates a third-party SDK with a different API shape.
type legacyProvider struct{ seq atomic.Int64 }

const (
	codeOK       = 0
	codeDeclined = 51
	codeBadCard  = 14
	codeExpired  = 54
	codeBadCVV   = 82
)

func (p *legacyProvider) MakeTransaction(cents int64, pan, mmyy, cvv string) (txID string, code int) {
	pan = strings.ReplaceAll(pan, " ", "")
	if len(pan) != 16 || strings.Trim(pan, "0123456789") != "" {
		return "", codeBadCard
	}
	if len(cvv) != 3 || strings.Trim(cvv, "0123456789") != "" {
		return "", codeBadCVV
	}
	t, err := time.Parse("01/06", mmyy)
	if err != nil || t.AddDate(0, 1, 0).Before(time.Now()) {
		return "", codeExpired
	}
	if pan != TestCardNumber || cents < 0 {
		return "", codeDeclined
	}
	return fmt.Sprintf("TX-%06d", p.seq.Add(1)), codeOK
}

// Adapter makes the provider look like Gateway.
type Adapter struct{ provider *legacyProvider }

func NewSimulated() *Adapter { return &Adapter{provider: &legacyProvider{}} }

func (a *Adapter) Charge(_ context.Context, r Request) (string, error) {
	tx, code := a.provider.MakeTransaction(int64(r.Amount*100), r.Card.Number, r.Card.Expiry, r.Card.CVC)
	switch code {
	case codeOK:
		return tx, nil
	case codeBadCard:
		return "", &Error{"Невірний номер картки"}
	case codeBadCVV:
		return "", &Error{"Невірний CVC-код"}
	case codeExpired:
		return "", &Error{"Термін дії картки минув або вказаний невірно"}
	default:
		return "", &Error{"Картку відхилено банком"}
	}
}
