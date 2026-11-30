package database

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestPostgreSQLFencingRejectsStaleWriter(t *testing.T) {
	dsn := os.Getenv("ATLAS_TEST_PG_DSN")
	if dsn == "" {
		t.Skip("set ATLAS_TEST_PG_DSN to run PostgreSQL integration test")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		t.Fatal(err)
	}

	store, err := NewFencingStore(pool)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.EnsureSchema(ctx); err != nil {
		t.Fatal(err)
	}

	table := fmt.Sprintf("atlas_fencing_probe_%d", time.Now().UnixNano())
	if _, err := pool.Exec(ctx, "CREATE TABLE "+table+" (value TEXT NOT NULL)"); err != nil {
		t.Fatal(err)
	}
	defer pool.Exec(context.Background(), "DROP TABLE IF EXISTS "+table)

	var baseToken int64
	if err := pool.QueryRow(ctx,
		"SELECT token FROM atlas_fencing_state WHERE id = 1",
	).Scan(&baseToken); err != nil {
		t.Fatal(err)
	}
	currentToken := baseToken + 100
	newToken := currentToken + 1

	if err := store.AdvanceToken(ctx, currentToken); err != nil {
		t.Fatal(err)
	}

	err = store.WithFencedTransaction(ctx, currentToken, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, "INSERT INTO "+table+" VALUES ($1)", "current")
		return err
	})
	if err != nil {
		t.Fatalf("current leader write rejected: %v", err)
	}

	if err := store.AdvanceToken(ctx, newToken); err != nil {
		t.Fatal(err)
	}

	called := false
	err = store.WithFencedTransaction(ctx, currentToken, func(tx pgx.Tx) error {
		called = true
		return nil
	})
	if !errors.Is(err, ErrStaleFencingToken) {
		t.Fatalf("expected stale-token rejection, got %v", err)
	}
	if called {
		t.Fatal("stale writer callback must not execute")
	}

	err = store.WithFencedTransaction(ctx, newToken, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, "INSERT INTO "+table+" VALUES ($1)", "new-leader")
		return err
	})
	if err != nil {
		t.Fatalf("new leader write rejected: %v", err)
	}

	var count int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM "+table).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Fatalf("expected 2 accepted writes, got %d", count)
	}
}
