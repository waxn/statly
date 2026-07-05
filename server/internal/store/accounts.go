package store

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// ErrNotFound is returned when a lookup matches no row.
var ErrNotFound = errors.New("store: not found")

// AdminCount returns how many admin accounts exist (used for bootstrap).
func (s *Store) AdminCount(ctx context.Context) (int, error) {
	var n int
	err := s.pool.QueryRow(ctx, `SELECT count(*) FROM admins`).Scan(&n)
	return n, err
}

// CreateAdmin inserts an admin with a pre-computed password hash.
func (s *Store) CreateAdmin(ctx context.Context, email, passwordHash string) (Admin, error) {
	var a Admin
	a.Email = email
	err := s.pool.QueryRow(ctx,
		`INSERT INTO admins (email, password_hash) VALUES ($1, $2) RETURNING id`,
		email, passwordHash,
	).Scan(&a.ID)
	return a, err
}

// AdminPasswordHash returns the id and stored hash for an email.
func (s *Store) AdminPasswordHash(ctx context.Context, email string) (uuid.UUID, string, error) {
	var id uuid.UUID
	var hash string
	err := s.pool.QueryRow(ctx,
		`SELECT id, password_hash FROM admins WHERE email = $1`, email,
	).Scan(&id, &hash)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, "", ErrNotFound
	}
	return id, hash, err
}

// CreateSession stores a session token hash for an admin.
func (s *Store) CreateSession(ctx context.Context, tokenHash string, adminID uuid.UUID, expires time.Time) error {
	_, err := s.pool.Exec(ctx,
		`INSERT INTO sessions (token_hash, admin_id, expires_at) VALUES ($1, $2, $3)`,
		tokenHash, adminID, expires,
	)
	return err
}

// SessionAdmin resolves a (non-expired) session token hash to its admin.
func (s *Store) SessionAdmin(ctx context.Context, tokenHash string) (Admin, error) {
	var a Admin
	err := s.pool.QueryRow(ctx,
		`SELECT a.id, a.email FROM sessions s
		   JOIN admins a ON a.id = s.admin_id
		  WHERE s.token_hash = $1 AND s.expires_at > now()`,
		tokenHash,
	).Scan(&a.ID, &a.Email)
	if errors.Is(err, pgx.ErrNoRows) {
		return Admin{}, ErrNotFound
	}
	return a, err
}

// DeleteSession removes a session (logout).
func (s *Store) DeleteSession(ctx context.Context, tokenHash string) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM sessions WHERE token_hash = $1`, tokenHash)
	return err
}
