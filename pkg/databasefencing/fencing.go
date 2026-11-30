package databasefencing

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrStaleFencingToken = errors.New("stale PostgreSQL fencing token")
	ErrTokenRegression   = errors.New("fencing token cannot move backwards")
)

type FencingStore struct {
	pool *pgxpool.Pool
}

func NewFencingStore(pool *pgxpool.Pool) (*FencingStore, error) {
	if pool == nil {
		return nil, errors.New("PostgreSQL pool is required")
	}
	return &FencingStore{pool: pool}, nil
}

// EnsureSchema creates the authoritative fencing-token record.
func (s *FencingStore) EnsureSchema(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS atlas_fencing_state (
			id SMALLINT PRIMARY KEY CHECK (id = 1),
			token BIGINT NOT NULL CHECK (token >= 0)
		);
		INSERT INTO atlas_fencing_state (id, token)
		VALUES (1, 0)
		ON CONFLICT (id) DO NOTHING;

		CREATE TABLE IF NOT EXISTS atlas_protected_records (
			id BIGSERIAL PRIMARY KEY,
			region TEXT NOT NULL,
			value TEXT NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT now()
		);

		CREATE TABLE IF NOT EXISTS atlas_resources (
			id TEXT PRIMARY KEY,
			region TEXT NOT NULL,
			value TEXT NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
		);
	`)
	if err != nil {
		return fmt.Errorf("initialize PostgreSQL fencing state: %w", err)
	}
	return nil
}

// AdvanceToken registers a newer leadership token.
// Equal tokens are accepted as idempotent retries.
func (s *FencingStore) AdvanceToken(ctx context.Context, token int64) error {
	if token <= 0 {
		return errors.New("fencing token must be positive")
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin fencing update: %w", err)
	}
	defer tx.Rollback(ctx)

	var current int64
	if err := tx.QueryRow(ctx, `
		SELECT token FROM atlas_fencing_state
		WHERE id = 1 FOR UPDATE
	`).Scan(&current); err != nil {
		return fmt.Errorf("read current fencing token: %w", err)
	}

	if token < current {
		return ErrTokenRegression
	}

	if token > current {
		if _, err := tx.Exec(ctx, `
			UPDATE atlas_fencing_state SET token = $1 WHERE id = 1
		`, token); err != nil {
			return fmt.Errorf("advance fencing token: %w", err)
		}
	}

	return tx.Commit(ctx)
}

// WithFencedTransaction serializes protected writes against token changes.
// The caller must perform every protected database write using the supplied tx.
func (s *FencingStore) WithFencedTransaction(
	ctx context.Context,
	token int64,
	write func(pgx.Tx) error,
) error {
	if token <= 0 {
		return errors.New("fencing token must be positive")
	}
	if write == nil {
		return errors.New("protected write callback is required")
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin protected transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	var current int64
	if err := tx.QueryRow(ctx, `
		SELECT token FROM atlas_fencing_state
		WHERE id = 1 FOR UPDATE
	`).Scan(&current); err != nil {
		return fmt.Errorf("read authoritative fencing token: %w", err)
	}

	if token != current {
		return fmt.Errorf("%w: supplied=%d current=%d",
			ErrStaleFencingToken, token, current)
	}

	if err := write(tx); err != nil {
		return fmt.Errorf("protected write failed: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit protected write: %w", err)
	}
	return nil
}
