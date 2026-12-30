// Package pgstore is a PostgreSQL implementation of link.Store using pgx.
// The service, handlers and tests don't change: only main wires a different
// store. That's the payoff of the Store interface.
package pgstore

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"goguide/45-capstone/link"
)

// Schema is applied by a migration tool in production (Topic 37).
const Schema = `
CREATE TABLE IF NOT EXISTS links (
    code       text PRIMARY KEY,
    url        text NOT NULL,
    hits       bigint NOT NULL DEFAULT 0,
    created_at timestamptz NOT NULL
)`

type Store struct{ pool *pgxpool.Pool }

func New(pool *pgxpool.Pool) *Store { return &Store{pool: pool} }

var _ link.Store = (*Store)(nil)

func (s *Store) Create(ctx context.Context, l link.Link) error {
	_, err := s.pool.Exec(ctx,
		`INSERT INTO links (code, url, created_at) VALUES ($1, $2, $3)`,
		l.Code, l.URL, l.CreatedAt)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" { // unique_violation
		return link.ErrCodeTaken
	}
	if err != nil {
		return fmt.Errorf("insert link: %w", err)
	}
	return nil
}

func (s *Store) Get(ctx context.Context, code string) (link.Link, error) {
	var l link.Link
	err := s.pool.QueryRow(ctx,
		`SELECT code, url, hits, created_at FROM links WHERE code = $1`, code).
		Scan(&l.Code, &l.URL, &l.Hits, &l.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return link.Link{}, link.ErrNotFound
	}
	if err != nil {
		return link.Link{}, fmt.Errorf("get link: %w", err)
	}
	return l, nil
}

// IncrementHits is a single atomic UPDATE: no read-modify-write race.
func (s *Store) IncrementHits(ctx context.Context, code string) error {
	tag, err := s.pool.Exec(ctx, `UPDATE links SET hits = hits + 1 WHERE code = $1`, code)
	if err != nil {
		return fmt.Errorf("increment hits: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return link.ErrNotFound
	}
	return nil
}

func (s *Store) Delete(ctx context.Context, code string) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM links WHERE code = $1`, code)
	if err != nil {
		return fmt.Errorf("delete link: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return link.ErrNotFound
	}
	return nil
}

func (s *Store) Ping(ctx context.Context) error { return s.pool.Ping(ctx) }
