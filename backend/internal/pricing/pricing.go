// Package pricing computes the price of a booking.
//
// Strategy: how a membership changes the base price.
// Decorator: loyalty and promotion rules are stacked on top of that price.
package pricing

import (
	"fmt"
	"math"

	"sportbook/internal/domain"
)

// Strategy is chosen by the user's membership (GoF Strategy).
type Strategy interface {
	Name() string
	Apply(base float64) float64
}

type OneTime struct{}

func (OneTime) Name() string               { return "разове відвідування" }
func (OneTime) Apply(base float64) float64 { return base }

type Monthly struct{}

func (Monthly) Name() string          { return "місячний абонемент" }
func (Monthly) Apply(float64) float64 { return 0 }

type Corporate struct{ Discount float64 }

func (Corporate) Name() string { return "корпоративний абонемент" }
func (c Corporate) Apply(base float64) float64 {
	return base * (1 - c.Discount)
}

// strategies is a registry: a new membership type only adds a line here (OCP).
var strategies = map[domain.MembershipType]Strategy{
	domain.MembershipMonthly:   Monthly{},
	domain.MembershipCorporate: Corporate{Discount: 0.3},
}

func StrategyFor(m *domain.Membership) Strategy {
	if m == nil {
		return OneTime{}
	}
	if s, ok := strategies[m.Type]; ok {
		return s
	}
	return OneTime{}
}

// Price is the component interface of the Decorator.
type Price interface {
	Amount() float64
	Notes() []string
}

type basePrice struct {
	amount float64
	note   string
}

func (b basePrice) Amount() float64 { return b.amount }
func (b basePrice) Notes() []string { return []string{b.note} }

// PremiumPool makes the pool free for premium card holders.
type PremiumPool struct{ Inner Price }

func (p PremiumPool) Amount() float64 { return 0 }
func (p PremiumPool) Notes() []string {
	return append(p.Inner.Notes(), "преміум-картка: безкоштовний басейн")
}

// PromoDiscount applies an active promotion.
type PromoDiscount struct {
	Inner   Price
	Percent float64
}

func (p PromoDiscount) Amount() float64 { return p.Inner.Amount() * (1 - p.Percent/100) }
func (p PromoDiscount) Notes() []string {
	return append(p.Inner.Notes(), fmt.Sprintf("акція -%.0f%%", p.Percent))
}

// Input collects everything the calculator needs.
type Input struct {
	Base         float64
	IsPool       bool
	Membership   *domain.Membership
	Tier         domain.CardTier
	PromoPercent float64
}

// Calculate builds the decorator chain and returns the final price.
func Calculate(in Input) Price {
	s := StrategyFor(in.Membership)
	var p Price = basePrice{amount: s.Apply(in.Base), note: s.Name()}
	if in.PromoPercent > 0 {
		p = PromoDiscount{Inner: p, Percent: in.PromoPercent}
	}
	if in.Tier == domain.TierPremium && in.IsPool {
		p = PremiumPool{Inner: p}
	}
	return rounded{p}
}

type rounded struct{ Price }

func (r rounded) Amount() float64 { return math.Round(r.Price.Amount()*100) / 100 }
