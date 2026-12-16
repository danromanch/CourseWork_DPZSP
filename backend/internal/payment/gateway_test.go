package payment

import (
	"context"
	"errors"
	"testing"
	"time"

	"sportbook/internal/domain"
)

func future() string { return time.Now().AddDate(1, 0, 0).Format("01/06") }

func TestOnlyTestCardIsApproved(t *testing.T) {
	g := NewSimulated()
	cases := []struct {
		name string
		card Card
		ok   bool
	}{
		{"test card", Card{Number: "4111 1111 1111 1111", Expiry: future(), CVC: "123"}, true},
		{"other card", Card{Number: "5555 5555 5555 4444", Expiry: future(), CVC: "123"}, false},
		{"bad number", Card{Number: "4111", Expiry: future(), CVC: "123"}, false},
		{"expired", Card{Number: "4111111111111111", Expiry: "01/20", CVC: "123"}, false},
		{"bad cvc", Card{Number: "4111111111111111", Expiry: future(), CVC: "12"}, false},
	}
	for _, c := range cases {
		_, err := g.Charge(context.Background(), Request{Amount: 100, Card: c.card})
		if (err == nil) != c.ok {
			t.Errorf("%s: err=%v, want ok=%v", c.name, err, c.ok)
		}
		if err != nil && !errors.Is(err, domain.ErrPayment) {
			t.Errorf("%s: error must match ErrPayment", c.name)
		}
	}
}
