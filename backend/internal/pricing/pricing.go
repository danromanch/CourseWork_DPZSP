// Package pricing computes the price of a booking.
//
// Strategy: how the tier price is applied (per session or per hour).
// Decorator: loyalty and promotion rules are stacked on top of that price.
package pricing

import (
	"fmt"
	"math"

	"sportbook/internal/domain"
)

// Strategy turns the tier price into the base price of a session (GoF Strategy).
type Strategy interface {
	Name() string
	Apply(tierPrice float64, s domain.Session) float64
}

// PerSession: the tier price is paid once for the session (a seat in a section).
type PerSession struct{}

func (PerSession) Name() string                              { return "тариф за заняття" }
func (PerSession) Apply(p float64, _ domain.Session) float64 { return p }

// Hourly: the tier price is paid per hour (rental of a whole hall).
type Hourly struct{}

func (Hourly) Name() string { return "тариф за годину" }
func (Hourly) Apply(p float64, s domain.Session) float64 {
	return p * math.Max(s.Hours(), 1)
}

// strategies is a registry: a new booking kind only adds a line here (OCP).
var strategies = map[domain.SessionKind]Strategy{
	domain.KindSection: PerSession{},
	domain.KindHall:    Hourly{},
}

func StrategyFor(k domain.SessionKind) Strategy {
	if s, ok := strategies[k]; ok {
		return s
	}
	return PerSession{}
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

// PremiumPool makes the basic pool tier free for premium card holders.
type PremiumPool struct{ Inner Price }

func (p PremiumPool) Amount() float64 { return 0 }
func (p PremiumPool) Notes() []string {
	return append(p.Inner.Notes(), "преміум-картка: безкоштовний басейн")
}

// MembershipDiscount applies the discount of the user's membership at this hall or section.
type MembershipDiscount struct {
	Inner   Price
	Percent float64
}

func (m MembershipDiscount) Amount() float64 { return m.Inner.Amount() * (1 - m.Percent/100) }
func (m MembershipDiscount) Notes() []string {
	return append(m.Inner.Notes(), fmt.Sprintf("абонемент -%.0f%%", m.Percent))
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
	Session      domain.Session
	Tier         domain.Tier
	CardTier     domain.CardTier
	PromoPercent float64
	// MembershipPercent is the discount of the user's valid membership at this place (0 if none).
	MembershipPercent float64
}

// Calculate builds the decorator chain and returns the final price.
func Calculate(in Input) Price {
	s := StrategyFor(in.Session.Kind)
	var p Price = basePrice{amount: s.Apply(in.Tier.Price, in.Session), note: fmt.Sprintf("«%s»: %s", in.Tier.Name, s.Name())}
	if in.MembershipPercent > 0 {
		p = MembershipDiscount{Inner: p, Percent: in.MembershipPercent}
	}
	if in.PromoPercent > 0 {
		p = PromoDiscount{Inner: p, Percent: in.PromoPercent}
	}
	// Loyalty perks work only where the hall or section takes part in the loyalty program.
	if in.Session.LoyaltyEnabled && in.CardTier == domain.TierPremium && in.Session.IsPool && in.Tier.Position == 0 {
		p = PremiumPool{Inner: p}
	}
	return rounded{p}
}

type rounded struct{ Price }

func (r rounded) Amount() float64 { return math.Round(r.Price.Amount()*100) / 100 }
