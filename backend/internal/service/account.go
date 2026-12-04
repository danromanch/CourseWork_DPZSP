package service

import (
	"context"
	"time"

	"sportbook/internal/domain"
	"sportbook/internal/loyalty"
	"sportbook/internal/payment"
)

type AccountRepo interface {
	CreateMembership(ctx context.Context, m domain.Membership) (domain.Membership, error)
	SetTier(ctx context.Context, userID int64, tier domain.CardTier) error
	Card(ctx context.Context, userID int64) (domain.LoyaltyCard, error)
}

// Account sells memberships and loyalty card upgrades.
type Account struct {
	repo    AccountRepo
	gateway payment.Gateway
}

func NewAccount(r AccountRepo, g payment.Gateway) *Account { return &Account{repo: r, gateway: g} }

var membershipPrices = map[domain.MembershipType]float64{
	domain.MembershipMonthly:   800,
	domain.MembershipCorporate: 3000,
}

func (a *Account) BuyMembership(ctx context.Context, userID int64, t domain.MembershipType) (domain.Membership, error) {
	price, ok := membershipPrices[t]
	if !ok {
		return domain.Membership{}, domain.ErrBadInput
	}
	if _, err := a.gateway.Charge(ctx, userID, price, "membership "+string(t)); err != nil {
		return domain.Membership{}, domain.ErrPayment
	}
	return a.repo.CreateMembership(ctx, domain.Membership{
		UserID: userID, Type: t, Price: price, ValidUntil: time.Now().AddDate(0, 1, 0),
	})
}

func (a *Account) UpgradeCard(ctx context.Context, userID int64, tier domain.CardTier) (domain.LoyaltyCard, error) {
	if !loyalty.Valid(tier) || tier == domain.TierStandard {
		return domain.LoyaltyCard{}, domain.ErrBadInput
	}
	card := loyalty.CreatorFor(tier).Create()
	if _, err := a.gateway.Charge(ctx, userID, card.UpgradePrice(), "card "+string(tier)); err != nil {
		return domain.LoyaltyCard{}, domain.ErrPayment
	}
	if err := a.repo.SetTier(ctx, userID, tier); err != nil {
		return domain.LoyaltyCard{}, err
	}
	return a.repo.Card(ctx, userID)
}
