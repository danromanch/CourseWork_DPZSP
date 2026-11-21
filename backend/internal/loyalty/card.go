// Package loyalty creates loyalty cards with Factory Method.
package loyalty

import "sportbook/internal/domain"

// Card is the product of the factory: it knows its own bonus rules.
type Card interface {
	Tier() domain.CardTier
	PointsFor(amount float64) int
	UpgradePrice() float64
}

// Creator is the Factory Method.
type Creator interface {
	Create() Card
}

type card struct {
	tier  domain.CardTier
	rate  float64
	price float64
}

func (c card) Tier() domain.CardTier { return c.tier }
func (c card) PointsFor(amount float64) int {
	return int(amount * c.rate)
}
func (c card) UpgradePrice() float64 { return c.price }

type standardCreator struct{}
type premiumCreator struct{}
type corporateCreator struct{}

func (standardCreator) Create() Card  { return card{domain.TierStandard, 0.05, 0} }
func (premiumCreator) Create() Card   { return card{domain.TierPremium, 0.10, 500} }
func (corporateCreator) Create() Card { return card{domain.TierCorporate, 0.07, 1500} }

var creators = map[domain.CardTier]Creator{
	domain.TierStandard:  standardCreator{},
	domain.TierPremium:   premiumCreator{},
	domain.TierCorporate: corporateCreator{},
}

// CreatorFor returns the factory for a tier; unknown tiers fall back to standard.
func CreatorFor(t domain.CardTier) Creator {
	if c, ok := creators[t]; ok {
		return c
	}
	return standardCreator{}
}

func Valid(t domain.CardTier) bool { _, ok := creators[t]; return ok }
