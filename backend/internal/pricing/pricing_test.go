package pricing

import (
	"testing"
	"time"

	"sportbook/internal/domain"
)

func session(kind domain.SessionKind, hours int, pool, loyalty bool) domain.Session {
	start := time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)
	return domain.Session{Kind: kind, StartsAt: start, EndsAt: start.Add(time.Duration(hours) * time.Hour), IsPool: pool, LoyaltyEnabled: loyalty}
}

func TestCalculate(t *testing.T) {
	basic := domain.Tier{Name: "Базовий", Price: 200, Position: 0}
	vip := domain.Tier{Name: "VIP", Price: 500, Position: 3}
	cases := []struct {
		name string
		in   Input
		want float64
	}{
		{"section tier price", Input{Session: session(domain.KindSection, 1, false, true), Tier: basic}, 200},
		{"vip tier price", Input{Session: session(domain.KindSection, 1, false, true), Tier: vip}, 500},
		{"hall hourly 2h", Input{Session: session(domain.KindHall, 2, false, true), Tier: basic}, 400},
		{"promo 10%", Input{Session: session(domain.KindSection, 1, false, true), Tier: basic, PromoPercent: 10}, 180},
		{"premium pool basic free", Input{Session: session(domain.KindSection, 1, true, true), Tier: basic, CardTier: domain.TierPremium}, 0},
		{"premium pool vip pays", Input{Session: session(domain.KindSection, 1, true, true), Tier: vip, CardTier: domain.TierPremium}, 500},
		{"premium not pool", Input{Session: session(domain.KindSection, 1, false, true), Tier: basic, CardTier: domain.TierPremium}, 200},
		{"standard card pool", Input{Session: session(domain.KindSection, 1, true, true), Tier: basic, CardTier: domain.TierStandard}, 200},
		{"membership 40%", Input{Session: session(domain.KindSection, 1, false, true), Tier: basic, MembershipPercent: 40}, 120},
		{"membership 100% is free", Input{Session: session(domain.KindSection, 1, false, true), Tier: basic, MembershipPercent: 100}, 0},
		{"membership then promo", Input{Session: session(domain.KindSection, 1, false, true), Tier: basic, MembershipPercent: 50, PromoPercent: 10}, 90},
		{"loyalty off: no perk", Input{Session: session(domain.KindSection, 1, true, false), Tier: basic, CardTier: domain.TierPremium}, 200},
	}
	for _, c := range cases {
		if got := Calculate(c.in).Amount(); got != c.want {
			t.Errorf("%s: got %v want %v", c.name, got, c.want)
		}
	}
}
