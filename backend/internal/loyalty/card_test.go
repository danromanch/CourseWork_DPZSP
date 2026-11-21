package loyalty

import (
	"testing"

	"sportbook/internal/domain"
)

func TestFactoryCreatesCardsWithOwnRules(t *testing.T) {
	cases := []struct {
		tier domain.CardTier
		want int
	}{
		{domain.TierStandard, 10},
		{domain.TierPremium, 20},
		{domain.TierCorporate, 14},
	}
	for _, c := range cases {
		card := CreatorFor(c.tier).Create()
		if card.Tier() != c.tier {
			t.Errorf("tier mismatch: %s", c.tier)
		}
		if got := card.PointsFor(200); got != c.want {
			t.Errorf("%s: got %d points, want %d", c.tier, got, c.want)
		}
	}
	if CreatorFor("unknown").Create().Tier() != domain.TierStandard {
		t.Error("unknown tier must fall back to standard")
	}
}
