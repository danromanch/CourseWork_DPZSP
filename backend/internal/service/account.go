package service

import (
	"context"

	"sportbook/internal/domain"
	"sportbook/internal/loyalty"
	"sportbook/internal/payment"
)

type AccountRepo interface {
	SetTier(ctx context.Context, userID int64, tier domain.CardTier) error
	Card(ctx context.Context, userID int64) (domain.LoyaltyCard, error)
}

// Account sells loyalty card upgrades.
type Account struct {
	repo    AccountRepo
	gateway payment.Gateway
}

func NewAccount(r AccountRepo, g payment.Gateway) *Account { return &Account{repo: r, gateway: g} }

func (a *Account) UpgradeCard(ctx context.Context, userID int64, tier domain.CardTier, card payment.Card) (domain.LoyaltyCard, error) {
	if !loyalty.Valid(tier) {
		return domain.LoyaltyCard{}, domain.ErrBadInput
	}
	if tier == domain.TierStandard { // going back to the free card needs no payment
		if err := a.repo.SetTier(ctx, userID, tier); err != nil {
			return domain.LoyaltyCard{}, err
		}
		return a.repo.Card(ctx, userID)
	}
	product := loyalty.CreatorFor(tier).Create()
	if _, err := a.gateway.Charge(ctx, payment.Request{
		UserID: userID, Amount: product.UpgradePrice(), Description: "card " + string(tier), Card: card,
	}); err != nil {
		return domain.LoyaltyCard{}, err
	}
	if err := a.repo.SetTier(ctx, userID, tier); err != nil {
		return domain.LoyaltyCard{}, err
	}
	return a.repo.Card(ctx, userID)
}
