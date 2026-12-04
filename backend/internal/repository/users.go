package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"sachviet/internal/model"
)

const userColumns = `id, full_name, email, coalesce(phone, ''), coalesce(address, ''), role, coalesce(avatar_url, ''), created_at`

func scanUser(row pgx.Row, extra ...any) (model.User, error) {
	var u model.User
	dest := append([]any{&u.ID, &u.FullName, &u.Email, &u.Phone, &u.Address, &u.Role, &u.AvatarURL, &u.CreatedAt}, extra...)
	err := row.Scan(dest...)
	if errors.Is(err, pgx.ErrNoRows) {
		return u, model.ErrNotFound
	}
	return u, err
}

func (s *Store) CreateUser(ctx context.Context, u model.UserWithPassword) (model.User, error) {
	user, err := scanUser(s.pool.QueryRow(ctx, `INSERT INTO users (full_name, email, password_hash, phone, address, role)
		VALUES ($1, $2, $3, nullif($4, ''), nullif($5, ''), $6) RETURNING `+userColumns,
		u.FullName, u.Email, u.PasswordHash, u.Phone, u.Address, u.Role))
	if isUniqueViolation(err) {
		return user, model.ErrConflict
	}
	return user, err
}

func (s *Store) GetUserByEmail(ctx context.Context, email string) (model.UserWithPassword, error) {
	var out model.UserWithPassword
	u, err := scanUser(s.pool.QueryRow(ctx, `SELECT `+userColumns+`, password_hash FROM users WHERE email = $1`, email), &out.PasswordHash)
	out.User = u
	return out, err
}

func (s *Store) GetUser(ctx context.Context, id int64) (model.User, error) {
	return scanUser(s.pool.QueryRow(ctx, `SELECT `+userColumns+` FROM users WHERE id = $1`, id))
}

func (s *Store) UpdateProfile(ctx context.Context, id int64, fullName, phone, address string) (model.User, error) {
	return scanUser(s.pool.QueryRow(ctx, `UPDATE users SET full_name = $2, phone = nullif($3, ''), address = nullif($4, ''), updated_at = now()
		WHERE id = $1 RETURNING `+userColumns, id, fullName, phone, address))
}

func (s *Store) ListUsers(ctx context.Context, query string, page, size int) ([]model.User, int, error) {
	pattern := "%" + query + "%"
	var total int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM users WHERE full_name ILIKE $1 OR email ILIKE $1`, pattern).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.pool.Query(ctx, `SELECT `+userColumns+` FROM users WHERE full_name ILIKE $1 OR email ILIKE $1
		ORDER BY created_at DESC LIMIT $2 OFFSET $3`, pattern, size, (page-1)*size)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []model.User{}
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, u)
	}
	return out, total, rows.Err()
}
