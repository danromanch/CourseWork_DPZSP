package store

import (
	"context"

	"sportbook/internal/domain"
)

// ---- memberships ----

func (s *Store) ActiveMembership(ctx context.Context, userID int64) (*domain.Membership, error) {
	m, err := one[domain.Membership](ctx, s, `SELECT id,user_id,type,valid_until,price FROM memberships
	  WHERE user_id=$1 AND valid_until > now() ORDER BY valid_until DESC LIMIT 1`, userID)
	if err == domain.ErrNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func (s *Store) UserMemberships(ctx context.Context, userID int64) ([]domain.Membership, error) {
	return collect[domain.Membership](ctx, s, `SELECT id,user_id,type,valid_until,price FROM memberships
	  WHERE user_id=$1 ORDER BY valid_until DESC`, userID)
}

func (s *Store) CreateMembership(ctx context.Context, m domain.Membership) (domain.Membership, error) {
	err := s.pool.QueryRow(ctx, `INSERT INTO memberships(user_id,type,valid_until,price) VALUES($1,$2,$3,$4) RETURNING id`,
		m.UserID, m.Type, m.ValidUntil, m.Price).Scan(&m.ID)
	return m, mapErr(err)
}

// ---- loyalty ----

func (s *Store) Card(ctx context.Context, userID int64) (domain.LoyaltyCard, error) {
	return one[domain.LoyaltyCard](ctx, s, `SELECT user_id,tier,points FROM loyalty_cards WHERE user_id=$1`, userID)
}

func (s *Store) SetTier(ctx context.Context, userID int64, tier domain.CardTier) error {
	return affected(s.pool.Exec(ctx, `UPDATE loyalty_cards SET tier=$2 WHERE user_id=$1`, userID, tier))
}

func (s *Store) AddPoints(ctx context.Context, userID int64, points int) error {
	return affected(s.pool.Exec(ctx, `UPDATE loyalty_cards SET points = points + $2 WHERE user_id=$1`, userID, points))
}

// ---- promotions ----

func (s *Store) ListPromotions(ctx context.Context) ([]domain.Promotion, error) {
	return collect[domain.Promotion](ctx, s, `SELECT id,title,percent::float8 AS percent,active,created_at FROM promotions ORDER BY id DESC`)
}

func (s *Store) BestPromoPercent(ctx context.Context) (p float64, err error) {
	err = s.pool.QueryRow(ctx, `SELECT COALESCE(max(percent),0)::float8 FROM promotions WHERE active`).Scan(&p)
	return
}

func (s *Store) CreatePromotion(ctx context.Context, p domain.Promotion) (domain.Promotion, error) {
	err := s.pool.QueryRow(ctx, `INSERT INTO promotions(title,percent,active) VALUES($1,$2,$3) RETURNING id, created_at`,
		p.Title, p.Percent, p.Active).Scan(&p.ID, &p.Created)
	return p, mapErr(err)
}

func (s *Store) SetPromotionActive(ctx context.Context, id int64, active bool) error {
	return affected(s.pool.Exec(ctx, `UPDATE promotions SET active=$2 WHERE id=$1`, id, active))
}

// ---- notifications ----

func (s *Store) AddNotification(ctx context.Context, userID int64, title, body string) error {
	_, err := s.pool.Exec(ctx, `INSERT INTO notifications(user_id,title,body) VALUES($1,$2,$3)`, userID, title, body)
	return err
}

func (s *Store) AddNotificationForAll(ctx context.Context, title, body string) error {
	_, err := s.pool.Exec(ctx, `INSERT INTO notifications(user_id,title,body) SELECT id,$1,$2 FROM users`, title, body)
	return err
}

func (s *Store) UserNotifications(ctx context.Context, userID int64) ([]domain.Notification, error) {
	return collect[domain.Notification](ctx, s, `SELECT id,user_id,title,body,read,created_at FROM notifications
	  WHERE user_id=$1 ORDER BY created_at DESC, id DESC LIMIT 100`, userID)
}

func (s *Store) MarkNotificationsRead(ctx context.Context, userID int64) error {
	_, err := s.pool.Exec(ctx, `UPDATE notifications SET read=TRUE WHERE user_id=$1`, userID)
	return err
}
