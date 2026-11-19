package pricing

import (
	"testing"
	"time"

	"sportbook/internal/domain"
)

func TestCalculate(t *testing.T) {
	monthly := &domain.Membership{Type: domain.MembershipMonthly, ValidUntil: time.Now().Add(time.Hour)}
	corp := &domain.Membership{Type: domain.MembershipCorporate, ValidUntil: time.Now().Add(time.Hour)}
	cases := []struct {
		name string
		in   Input
		want float64
	}{
		{"one time", Input{Base: 200}, 200},
		{"monthly is free", Input{Base: 200, Membership: monthly}, 0},
		{"corporate -30%", Input{Base: 200, Membership: corp}, 140},
		{"promo 10%", Input{Base: 200, PromoPercent: 10}, 180},
		{"corporate + promo", Input{Base: 200, Membership: corp, PromoPercent: 10}, 126},
		{"premium pool free", Input{Base: 200, IsPool: true, Tier: domain.TierPremium}, 0},
		{"premium not pool", Input{Base: 200, Tier: domain.TierPremium}, 200},
		{"standard pool", Input{Base: 200, IsPool: true, Tier: domain.TierStandard}, 200},
	}
	for _, c := range cases {
		if got := Calculate(c.in).Amount(); got != c.want {
			t.Errorf("%s: got %v want %v", c.name, got, c.want)
		}
	}
}
