package store

import (
	"context"
	"time"

	"sportbook/internal/domain"
)

const bookingSelect = `SELECT b.id, b.user_id, b.session_id, b.status, b.price, b.points_earned, b.points_used, b.payment_ref, b.tier_name, b.created_at,
  x.title AS session_title, x.starts_at, h.name AS hall_name, u.email AS user_email
  FROM bookings b JOIN sessions x ON x.id = b.session_id JOIN halls h ON h.id = x.hall_id JOIN users u ON u.id = b.user_id`

// CreatePending reserves a seat atomically: the session row is locked while capacity is checked.
func (s *Store) CreatePending(ctx context.Context, userID, sessionID int64, tier domain.Tier, price float64) (domain.Booking, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return domain.Booking{}, err
	}
	defer tx.Rollback(ctx)

	var capacity, taken int
	var starts time.Time
	err = tx.QueryRow(ctx, `SELECT capacity, starts_at FROM sessions WHERE id=$1 FOR UPDATE`, sessionID).Scan(&capacity, &starts)
	if err != nil {
		return domain.Booking{}, mapErr(err)
	}
	if starts.Before(time.Now()) {
		return domain.Booking{}, domain.ErrBadInput
	}
	if err = tx.QueryRow(ctx, `SELECT count(*) FROM bookings WHERE session_id=$1 AND status<>'cancelled'`, sessionID).Scan(&taken); err != nil {
		return domain.Booking{}, err
	}
	if taken >= capacity {
		return domain.Booking{}, domain.ErrSessionFull
	}
	var dup bool
	if err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM bookings WHERE session_id=$1 AND user_id=$2 AND status<>'cancelled')`,
		sessionID, userID).Scan(&dup); err != nil {
		return domain.Booking{}, err
	}
	if dup {
		return domain.Booking{}, domain.ErrConflict
	}
	var id int64
	if err = tx.QueryRow(ctx, `INSERT INTO bookings(user_id,session_id,status,price,tier_id,tier_name) VALUES($1,$2,'pending',$3,$4,$5) RETURNING id`,
		userID, sessionID, price, tier.ID, tier.Name).Scan(&id); err != nil {
		return domain.Booking{}, mapErr(err)
	}
	if err = tx.Commit(ctx); err != nil {
		return domain.Booking{}, err
	}
	return s.BookingByID(ctx, id)
}

func (s *Store) BookingByID(ctx context.Context, id int64) (domain.Booking, error) {
	return one[domain.Booking](ctx, s, bookingSelect+` WHERE b.id=$1`, id)
}

// DeletePending removes a booking that was never paid, so failed payments leave no trace in the history.
func (s *Store) DeletePending(ctx context.Context, id int64) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM bookings WHERE id=$1 AND status='pending'`, id)
	return err
}

func (s *Store) SetBookingStatus(ctx context.Context, id int64, status domain.BookingStatus, ref string) error {
	return affected(s.pool.Exec(ctx, `UPDATE bookings SET status=$2, payment_ref = CASE WHEN $3 = '' THEN payment_ref ELSE $3 END WHERE id=$1`,
		id, status, ref))
}

func (s *Store) SetPointsUsed(ctx context.Context, id int64, points int) error {
	return affected(s.pool.Exec(ctx, `UPDATE bookings SET points_used=$2 WHERE id=$1`, id, points))
}

func (s *Store) SetBookingPoints(ctx context.Context, id int64, points int) error {
	return affected(s.pool.Exec(ctx, `UPDATE bookings SET points_earned=$2 WHERE id=$1`, id, points))
}

func (s *Store) UserBookings(ctx context.Context, userID int64) ([]domain.Booking, error) {
	return collect[domain.Booking](ctx, s, bookingSelect+` WHERE b.user_id=$1 ORDER BY x.starts_at DESC`, userID)
}

func (s *Store) AllBookings(ctx context.Context) ([]domain.Booking, error) {
	return collect[domain.Booking](ctx, s, bookingSelect+` ORDER BY b.created_at DESC LIMIT 300`)
}

// CompletePast moves confirmed bookings of finished sessions to completed.
func (s *Store) CompletePast(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `UPDATE bookings b SET status='completed' FROM sessions x
	  WHERE x.id=b.session_id AND b.status='confirmed' AND x.ends_at < now()`)
	return err
}

type Reminder struct {
	BookingID int64     `db:"id"`
	UserID    int64     `db:"user_id"`
	Title     string    `db:"title"`
	StartsAt  time.Time `db:"starts_at"`
}

// DueReminders marks and returns bookings starting within the next 24 hours.
func (s *Store) DueReminders(ctx context.Context) ([]Reminder, error) {
	return collect[Reminder](ctx, s, `UPDATE bookings b SET reminded=TRUE FROM sessions x
	  WHERE x.id=b.session_id AND b.status='confirmed' AND NOT b.reminded
	    AND x.starts_at > now() AND x.starts_at < now() + interval '24 hours'
	  RETURNING b.id, b.user_id, x.title, x.starts_at`)
}

func (s *Store) Stats(ctx context.Context) (domain.Stats, error) {
	var st domain.Stats
	err := s.pool.QueryRow(ctx, `SELECT
	  (SELECT count(*) FROM users)::int,
	  (SELECT count(*) FROM bookings WHERE status IN ('confirmed','completed'))::int,
	  COALESCE((SELECT sum(price) FROM bookings WHERE status IN ('confirmed','completed')),0)::float8`).
		Scan(&st.Users, &st.Bookings, &st.Revenue)
	if err != nil {
		return st, err
	}
	st.TopSections, err = collect[domain.NamedCount](ctx, s, `SELECT x.title AS name, count(*)::int AS count
	  FROM bookings b JOIN sessions x ON x.id=b.session_id WHERE b.status IN ('confirmed','completed')
	  GROUP BY x.title ORDER BY count DESC LIMIT 5`)
	return st, err
}
