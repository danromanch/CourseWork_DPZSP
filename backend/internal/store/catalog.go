package store

import (
	"context"
	"time"

	"sportbook/internal/domain"
)

// ---- halls ----

const hallSelect = `SELECT h.id, h.name, h.address, h.description, h.capacity, h.loyalty_enabled,
  COALESCE((SELECT min(t.price) FROM tiers t WHERE t.hall_id = h.id), 0)::float8 AS price_from FROM halls h`

func (s *Store) ListHalls(ctx context.Context) ([]domain.Hall, error) {
	return collect[domain.Hall](ctx, s, hallSelect+` ORDER BY h.name`)
}

func (s *Store) HallByID(ctx context.Context, id int64) (domain.Hall, error) {
	return one[domain.Hall](ctx, s, hallSelect+` WHERE h.id=$1`, id)
}

func (s *Store) CreateHall(ctx context.Context, h domain.Hall) (domain.Hall, error) {
	err := s.pool.QueryRow(ctx, `INSERT INTO halls(name,address,description,capacity,loyalty_enabled) VALUES($1,$2,$3,$4,$5) RETURNING id`,
		h.Name, h.Address, h.Description, h.Capacity, h.LoyaltyEnabled).Scan(&h.ID)
	return h, mapErr(err)
}

func (s *Store) UpdateHall(ctx context.Context, h domain.Hall) error {
	return affected(s.pool.Exec(ctx, `UPDATE halls SET name=$2,address=$3,description=$4,capacity=$5,loyalty_enabled=$6 WHERE id=$1`,
		h.ID, h.Name, h.Address, h.Description, h.Capacity, h.LoyaltyEnabled))
}

func (s *Store) DeleteHall(ctx context.Context, id int64) error {
	return affected(s.pool.Exec(ctx, `DELETE FROM halls WHERE id=$1`, id))
}

// ---- trainers ----

func (s *Store) ListTrainers(ctx context.Context) ([]domain.Trainer, error) {
	return collect[domain.Trainer](ctx, s, `SELECT id,name,bio FROM trainers ORDER BY name`)
}

func (s *Store) CreateTrainer(ctx context.Context, t domain.Trainer) (domain.Trainer, error) {
	err := s.pool.QueryRow(ctx, `INSERT INTO trainers(name,bio) VALUES($1,$2) RETURNING id`, t.Name, t.Bio).Scan(&t.ID)
	return t, mapErr(err)
}

func (s *Store) UpdateTrainer(ctx context.Context, t domain.Trainer) error {
	return affected(s.pool.Exec(ctx, `UPDATE trainers SET name=$2,bio=$3 WHERE id=$1`, t.ID, t.Name, t.Bio))
}

func (s *Store) DeleteTrainer(ctx context.Context, id int64) error {
	return affected(s.pool.Exec(ctx, `DELETE FROM trainers WHERE id=$1`, id))
}

// ---- sections ----

const sectionSelect = `SELECT s.id, s.name, s.sport, s.level, s.age_group, s.description, s.hall_id, s.trainer_id,
  h.name AS hall_name, t.name AS trainer_name, s.loyalty_enabled,
  COALESCE((SELECT min(x.price) FROM tiers x WHERE x.section_id = s.id), 0)::float8 AS price_from
  FROM sections s JOIN halls h ON h.id = s.hall_id LEFT JOIN trainers t ON t.id = s.trainer_id`

func (s *Store) ListSections(ctx context.Context, f domain.SectionFilter) ([]domain.Section, error) {
	return collect[domain.Section](ctx, s, sectionSelect+`
	  WHERE ($1 = '' OR s.sport = $1) AND ($2 = '' OR s.level = $2) AND ($3 = '' OR s.age_group = $3)
	  ORDER BY s.sport, s.name`, f.Sport, f.Level, f.AgeGroup)
}

func (s *Store) SectionByID(ctx context.Context, id int64) (domain.Section, error) {
	return one[domain.Section](ctx, s, sectionSelect+` WHERE s.id=$1`, id)
}

func (s *Store) CreateSection(ctx context.Context, c domain.Section) (domain.Section, error) {
	err := s.pool.QueryRow(ctx, `INSERT INTO sections(name,sport,level,age_group,description,hall_id,trainer_id,loyalty_enabled)
	  VALUES($1,$2,$3,$4,$5,$6,$7,$8) RETURNING id`,
		c.Name, c.Sport, c.Level, c.AgeGroup, c.Description, c.HallID, c.TrainerID, c.LoyaltyEnabled).Scan(&c.ID)
	return c, mapErr(err)
}

func (s *Store) UpdateSection(ctx context.Context, c domain.Section) error {
	return affected(s.pool.Exec(ctx, `UPDATE sections SET name=$2,sport=$3,level=$4,age_group=$5,description=$6,
	  hall_id=$7,trainer_id=$8,loyalty_enabled=$9 WHERE id=$1`,
		c.ID, c.Name, c.Sport, c.Level, c.AgeGroup, c.Description, c.HallID, c.TrainerID, c.LoyaltyEnabled))
}

func (s *Store) DeleteSection(ctx context.Context, id int64) error {
	return affected(s.pool.Exec(ctx, `DELETE FROM sections WHERE id=$1`, id))
}

func (s *Store) Sports(ctx context.Context) ([]string, error) {
	rows, err := s.pool.Query(ctx, `SELECT DISTINCT sport FROM sections ORDER BY sport`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

// ---- tiers ----

const tierCols = `id, hall_id, section_id, name, perks, price::float8 AS price, position`

// ListTiers returns the tiers of a hall or of a section, cheapest first.
func (s *Store) ListTiers(ctx context.Context, hallID, sectionID int64) ([]domain.Tier, error) {
	return collect[domain.Tier](ctx, s, `SELECT `+tierCols+` FROM tiers
	  WHERE ($1 = 0 OR hall_id = $1) AND ($2 = 0 OR section_id = $2) ORDER BY position, price`, hallID, sectionID)
}

func (s *Store) TierByID(ctx context.Context, id int64) (domain.Tier, error) {
	return one[domain.Tier](ctx, s, `SELECT `+tierCols+` FROM tiers WHERE id=$1`, id)
}

func (s *Store) CreateTier(ctx context.Context, t domain.Tier) (domain.Tier, error) {
	err := s.pool.QueryRow(ctx, `INSERT INTO tiers(hall_id,section_id,name,perks,price,position) VALUES($1,$2,$3,$4,$5,$6) RETURNING id`,
		t.HallID, t.SectionID, t.Name, t.Perks, t.Price, t.Position).Scan(&t.ID)
	return t, mapErr(err)
}

func (s *Store) UpdateTier(ctx context.Context, t domain.Tier) error {
	return affected(s.pool.Exec(ctx, `UPDATE tiers SET hall_id=$2,section_id=$3,name=$4,perks=$5,price=$6,position=$7 WHERE id=$1`,
		t.ID, t.HallID, t.SectionID, t.Name, t.Perks, t.Price, t.Position))
}

func (s *Store) DeleteTier(ctx context.Context, id int64) error {
	return affected(s.pool.Exec(ctx, `DELETE FROM tiers WHERE id=$1`, id))
}

// ---- sessions ----

const sessionSelect = `SELECT x.id, x.kind, x.section_id, x.hall_id, x.title, x.starts_at, x.ends_at, x.capacity,
  x.is_pool, COALESCE(sc.loyalty_enabled, h.loyalty_enabled) AS loyalty_enabled, h.name AS hall_name,
  (SELECT count(*) FROM bookings b WHERE b.session_id = x.id AND b.status <> 'cancelled')::int AS taken
  FROM sessions x JOIN halls h ON h.id = x.hall_id LEFT JOIN sections sc ON sc.id = x.section_id`

// SessionQuery selects slots of one section or one hall inside a time window.
type SessionQuery struct {
	SectionID, HallID int64
	Kind              domain.SessionKind // optional
	From, To          time.Time
}

func (s *Store) ListSessions(ctx context.Context, q SessionQuery) ([]domain.Session, error) {
	return collect[domain.Session](ctx, s, sessionSelect+`
	  WHERE x.starts_at >= $1 AND x.starts_at < $2 AND ($3 = 0 OR x.section_id = $3) AND ($4 = 0 OR x.hall_id = $4)
	    AND ($5 = '' OR x.kind = $5)
	  ORDER BY x.starts_at LIMIT 2000`, q.From, q.To, q.SectionID, q.HallID, string(q.Kind))
}

func (s *Store) SessionByID(ctx context.Context, id int64) (domain.Session, error) {
	return one[domain.Session](ctx, s, sessionSelect+` WHERE x.id=$1`, id)
}

func (s *Store) CreateSession(ctx context.Context, x domain.Session) (domain.Session, error) {
	err := s.pool.QueryRow(ctx, `INSERT INTO sessions(kind,section_id,hall_id,title,starts_at,ends_at,capacity,is_pool)
	  VALUES($1,$2,$3,$4,$5,$6,$7,$8) RETURNING id`,
		x.Kind, x.SectionID, x.HallID, x.Title, x.StartsAt, x.EndsAt, x.Capacity, x.IsPool).Scan(&x.ID)
	return x, mapErr(err)
}

func (s *Store) DeleteSession(ctx context.Context, id int64) error {
	return affected(s.pool.Exec(ctx, `DELETE FROM sessions WHERE id=$1`, id))
}
