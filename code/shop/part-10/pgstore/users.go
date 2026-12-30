package pgstore

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/you/dukaan/auth"
)

// uniqueViolation is Postgres's error code for a duplicate key.
const uniqueViolation = "23505"

func (s *Store) CreateUser(ctx context.Context, u auth.User) error {
	_, err := s.pool.Exec(ctx, "INSERT INTO users (id, email, password_hash, admin) VALUES ($1, $2, $3, $4)",
		u.ID, u.Email, u.PasswordHash, u.Admin)
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == uniqueViolation {
		return fmt.Errorf("create user: %w", auth.ErrEmailTaken)
	}
	return err
}

func (s *Store) UserByEmail(ctx context.Context, email string) (auth.User, error) {
	var u auth.User
	err := s.pool.QueryRow(ctx, "SELECT id, email, password_hash, admin FROM users WHERE email = $1", email).
		Scan(&u.ID, &u.Email, &u.PasswordHash, &u.Admin)
	if errors.Is(err, pgx.ErrNoRows) {
		return u, auth.ErrNoUser
	}
	return u, err
}

func (s *Store) CreateSession(ctx context.Context, userID string, tokenHash []byte, expires time.Time) error {
	_, err := s.pool.Exec(ctx, "INSERT INTO sessions (token_hash, user_id, expires_at) VALUES ($1, $2, $3)",
		tokenHash, userID, expires)
	return err
}

func (s *Store) SessionUser(ctx context.Context, tokenHash []byte, now time.Time) (auth.User, error) {
	var u auth.User
	err := s.pool.QueryRow(ctx, `SELECT u.id, u.email, u.password_hash, u.admin
		FROM sessions s JOIN users u ON u.id = s.user_id
		WHERE s.token_hash = $1 AND s.expires_at > $2`, tokenHash, now).
		Scan(&u.ID, &u.Email, &u.PasswordHash, &u.Admin)
	if errors.Is(err, pgx.ErrNoRows) {
		return u, auth.ErrNoSession
	}
	return u, err
}

func (s *Store) DeleteSession(ctx context.Context, tokenHash []byte) error {
	_, err := s.pool.Exec(ctx, "DELETE FROM sessions WHERE token_hash = $1", tokenHash)
	return err
}

// SetAdmin makes an account an admin, or takes that away.
func (s *Store) SetAdmin(ctx context.Context, email string, admin bool) error {
	tag, err := s.pool.Exec(ctx, "UPDATE users SET admin = $2 WHERE email = $1", email, admin)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return auth.ErrNoUser
	}
	return nil
}
