package store

import (
	"context"

	"sportbook/internal/domain"
)

const userCols = `id, email, password_hash, name, phone, photo_url, preferences, role, created_at`

// CreateUser inserts the user together with a default loyalty card.
func (s *Store) CreateUser(ctx context.Context, u domain.User) (domain.User, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return u, err
	}
	defer tx.Rollback(ctx)
	err = tx.QueryRow(ctx,
		`INSERT INTO users(email,password_hash,name,phone,role) VALUES($1,$2,$3,$4,$5) RETURNING id, created_at`,
		u.Email, u.PasswordHash, u.Name, u.Phone, u.Role).Scan(&u.ID, &u.CreatedAt)
	if err != nil {
		return u, mapErr(err)
	}
	if _, err = tx.Exec(ctx, `INSERT INTO loyalty_cards(user_id) VALUES($1)`, u.ID); err != nil {
		return u, mapErr(err)
	}
	return u, tx.Commit(ctx)
}

func (s *Store) UserByEmail(ctx context.Context, email string) (domain.User, error) {
	return one[domain.User](ctx, s, `SELECT `+userCols+` FROM users WHERE email=$1`, email)
}

func (s *Store) UserByID(ctx context.Context, id int64) (domain.User, error) {
	return one[domain.User](ctx, s, `SELECT `+userCols+` FROM users WHERE id=$1`, id)
}

func (s *Store) UpdateProfile(ctx context.Context, id int64, name, phone, prefs string) error {
	return affected(s.pool.Exec(ctx, `UPDATE users SET name=$2, phone=$3, preferences=$4 WHERE id=$1`, id, name, phone, prefs))
}

func (s *Store) SetPhoto(ctx context.Context, id int64, url string) error {
	return affected(s.pool.Exec(ctx, `UPDATE users SET photo_url=$2 WHERE id=$1`, id, url))
}

func (s *Store) CountUsers(ctx context.Context) (n int, err error) {
	err = s.pool.QueryRow(ctx, `SELECT count(*) FROM users`).Scan(&n)
	return
}

func (s *Store) SetRole(ctx context.Context, id int64, role domain.Role) error {
	return affected(s.pool.Exec(ctx, `UPDATE users SET role=$2 WHERE id=$1`, id, role))
}
