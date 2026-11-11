package store

import (
	"context"
	"time"

	"sportbook/internal/domain"
)

// ---- halls ----

func (s *Store) ListHalls(ctx context.Context) ([]domain.Hall, error) {
	return collect[domain.Hall](ctx, s, `SELECT id,name,address,description,capacity FROM halls ORDER BY name`)
}

func (s *Store) CreateHall(ctx context.Context, h domain.Hall) (domain.Hall, error) {
	err := s.pool.QueryRow(ctx, `INSERT INTO halls(name,address,description,capacity) VALUES($1,$2,$3,$4) RETURNING id`,
		h.Name, h.Address, h.Description, h.Capacity).Scan(&h.ID)
	return h, mapErr(err)
}

func (s *Store) UpdateHall(ctx context.Context, h domain.Hall) error {
	return affected(s.pool.Exec(ctx, `UPDATE halls SET name=$2,address=$3,description=$4,capacity=$5 WHERE id=$1`,
		h.ID, h.Name, h.Address, h.Description, h.Capacity))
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
  s.price, h.name AS hall_name, t.name AS trainer_name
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
	err := s.pool.QueryRow(ctx, `INSERT INTO sections(name,sport,level,age_group,description,hall_id,trainer_id,price)
	  VALUES($1,$2,$3,$4,$5,$6,$7,$8) RETURNING id`,
		c.Name, c.Sport, c.Level, c.AgeGroup, c.Description, c.HallID, c.TrainerID, c.Price).Scan(&c.ID)
	return c, mapErr(err)
}

func (s *Store) UpdateSection(ctx context.Context, c domain.Section) error {
	return affected(s.pool.Exec(ctx, `UPDATE sections SET name=$2,sport=$3,level=$4,age_group=$5,description=$6,
	  hall_id=$7,trainer_id=$8,price=$9 WHERE id=$1`,
		c.ID, c.Name, c.Sport, c.Level, c.AgeGroup, c.Description, c.HallID, c.TrainerID, c.Price))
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

// ---- sessions ----

const sessionSelect = `SELECT x.id, x.kind, x.section_id, x.hall_id, x.title, x.starts_at, x.ends_at, x.capacity, x.price,
  x.is_pool, h.name AS hall_name,
  (SELECT count(*) FROM bookings b WHERE b.session_id = x.id AND b.status <> 'cancelled')::int AS taken
  FROM sessions x JOIN halls h ON h.id = x.hall_id`

func (s *Store) ListSessions(ctx context.Context, sectionID, hallID int64, from time.Time) ([]domain.Session, error) {
	return collect[domain.Session](ctx, s, sessionSelect+`
	  WHERE x.starts_at >= $1 AND ($2 = 0 OR x.section_id = $2) AND ($3 = 0 OR x.hall_id = $3)
	  ORDER BY x.starts_at LIMIT 200`, from, sectionID, hallID)
}

func (s *Store) SessionByID(ctx context.Context, id int64) (domain.Session, error) {
	return one[domain.Session](ctx, s, sessionSelect+` WHERE x.id=$1`, id)
}

func (s *Store) CreateSession(ctx context.Context, x domain.Session) (domain.Session, error) {
	err := s.pool.QueryRow(ctx, `INSERT INTO sessions(kind,section_id,hall_id,title,starts_at,ends_at,capacity,price,is_pool)
	  VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9) RETURNING id`,
		x.Kind, x.SectionID, x.HallID, x.Title, x.StartsAt, x.EndsAt, x.Capacity, x.Price, x.IsPool).Scan(&x.ID)
	return x, mapErr(err)
}

func (s *Store) DeleteSession(ctx context.Context, id int64) error {
	return affected(s.pool.Exec(ctx, `DELETE FROM sessions WHERE id=$1`, id))
}
