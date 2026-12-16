package store

import (
	"context"
	"time"

	"sportbook/internal/domain"
)

const planCols = `id, hall_id, section_id, name, kind, price::float8 AS price, days, discount_percent`

func (s *Store) ListPlans(ctx context.Context, hallID, sectionID int64) ([]domain.MembershipPlan, error) {
	return collect[domain.MembershipPlan](ctx, s, `SELECT `+planCols+` FROM membership_plans
	  WHERE ($1 = 0 OR hall_id = $1) AND ($2 = 0 OR section_id = $2) ORDER BY days, price`, hallID, sectionID)
}

func (s *Store) PlanByID(ctx context.Context, id int64) (domain.MembershipPlan, error) {
	return one[domain.MembershipPlan](ctx, s, `SELECT `+planCols+` FROM membership_plans WHERE id=$1`, id)
}

func (s *Store) CreatePlan(ctx context.Context, p domain.MembershipPlan) (domain.MembershipPlan, error) {
	err := s.pool.QueryRow(ctx, `INSERT INTO membership_plans(hall_id,section_id,name,kind,price,days,discount_percent)
	  VALUES($1,$2,$3,$4,$5,$6,$7) RETURNING id`, p.HallID, p.SectionID, p.Name, p.Kind, p.Price, p.Days, p.DiscountPercent).Scan(&p.ID)
	return p, mapErr(err)
}

func (s *Store) UpdatePlan(ctx context.Context, p domain.MembershipPlan) error {
	return affected(s.pool.Exec(ctx, `UPDATE membership_plans SET hall_id=$2,section_id=$3,name=$4,kind=$5,price=$6,days=$7,discount_percent=$8 WHERE id=$1`,
		p.ID, p.HallID, p.SectionID, p.Name, p.Kind, p.Price, p.Days, p.DiscountPercent))
}

func (s *Store) DeletePlan(ctx context.Context, id int64) error {
	return affected(s.pool.Exec(ctx, `DELETE FROM membership_plans WHERE id=$1`, id))
}

// CreateMembership records a purchase; the plan covers plan.Days days starting at from.
func (s *Store) CreateMembership(ctx context.Context, userID int64, p domain.MembershipPlan, from time.Time) error {
	_, err := s.pool.Exec(ctx, `INSERT INTO user_memberships(user_id,plan_id,price,valid_from,valid_until) VALUES($1,$2,$3,$4,$5)`,
		userID, p.ID, p.Price, from, from.AddDate(0, 0, p.Days))
	return mapErr(err)
}

func (s *Store) UserMemberships(ctx context.Context, userID int64) ([]domain.UserMembership, error) {
	return collect[domain.UserMembership](ctx, s, `SELECT m.id, m.plan_id, p.name AS plan_name, p.kind,
	  COALESCE(sc.name, h.name) AS place, p.discount_percent, m.price::float8 AS price, m.valid_from, m.valid_until
	  FROM user_memberships m JOIN membership_plans p ON p.id = m.plan_id
	  LEFT JOIN sections sc ON sc.id = p.section_id LEFT JOIN halls h ON h.id = p.hall_id
	  WHERE m.user_id=$1 ORDER BY m.valid_until DESC`, userID)
}

// MembershipPercent is the best discount of the user's valid plans that cover this session:
// only a session inside the membership period is covered; a section plan covers the section's classes, a hall plan covers rental of that hall.
func (s *Store) MembershipPercent(ctx context.Context, userID int64, sess domain.Session) (float64, error) {
	var pct float64
	err := s.pool.QueryRow(ctx, `SELECT COALESCE(max(p.discount_percent),0)::float8
	  FROM user_memberships m JOIN membership_plans p ON p.id = m.plan_id
	  WHERE m.user_id=$1 AND m.valid_from <= $5 AND m.valid_until > $5
	    AND ((p.section_id IS NOT NULL AND p.section_id = $2) OR (p.hall_id IS NOT NULL AND p.hall_id = $3 AND $4 = 'hall'))`,
		userID, sess.SectionID, sess.HallID, string(sess.Kind), sess.StartsAt).Scan(&pct)
	return pct, err
}
