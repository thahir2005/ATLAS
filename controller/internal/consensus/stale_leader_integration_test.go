package consensus

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"atlas.local/control-plane/pkg/databasefencing"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	clientv3 "go.etcd.io/etcd/client/v3"
)

func TestStaleLeaderCannotWriteAfterSuccessorAcquires(t *testing.T) {
	endpoints := strings.Split(os.Getenv("ATLAS_TEST_ETCD_ENDPOINTS"), ",")
	dsn := os.Getenv("ATLAS_TEST_DATABASE_URL")
	if strings.TrimSpace(endpoints[0]) == "" || strings.TrimSpace(dsn) == "" {
		t.Skip("set ATLAS_TEST_ETCD_ENDPOINTS and ATLAS_TEST_DATABASE_URL to run live fencing test")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	client, err := clientv3.New(clientv3.Config{
		Endpoints:   endpoints,
		DialTimeout: 3 * time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	store, err := databasefencing.NewFencingStore(pool)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.EnsureSchema(ctx); err != nil {
		t.Fatal(err)
	}

	cfg := Config{TTL: 3, FencingAdvancer: store}
	managerA, err := NewManager(client, cfg)
	if err != nil {
		t.Fatal(err)
	}
	managerB, err := NewManager(client, cfg)
	if err != nil {
		t.Fatal(err)
	}

	leaderA, err := managerA.Acquire(ctx)
	if err != nil {
		t.Fatalf("leader A acquisition failed: %v", err)
	}
	tokenA := leaderA.Token()

	marker := fmt.Sprintf("exp71-%d", time.Now().UnixNano())
	write := func(token int64, region string) error {
		return store.WithFencedTransaction(ctx, token, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx,
				`INSERT INTO atlas_protected_records(region, value) VALUES($1, $2)`,
				region, marker,
			)
			return err
		})
	}

	if err := write(tokenA, "leader-A"); err != nil {
		t.Fatalf("leader A initial write failed: %v", err)
	}

	if _, err := client.Lease.Revoke(ctx, clientv3.LeaseID(leaderA.LeaseID())); err != nil {
		t.Fatalf("revoke leader A lease: %v", err)
	}

	select {
	case <-leaderA.Done():
	case <-ctx.Done():
		t.Fatal("leader A session did not observe lease revocation")
	}

	leaderB, err := managerB.Acquire(ctx)
	if err != nil {
		t.Fatalf("leader B acquisition failed after A lease revocation: %v", err)
	}
	defer func() {
		releaseCtx, releaseCancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer releaseCancel()
		_ = leaderB.Release(releaseCtx)
	}()

	tokenB := leaderB.Token()
	if tokenB <= tokenA {
		t.Fatalf("successor token %d must exceed old token %d", tokenB, tokenA)
	}

	err = write(tokenA, "stale-leader-A")
	if !errors.Is(err, databasefencing.ErrStaleFencingToken) {
		t.Fatalf("stale leader write error = %v, want ErrStaleFencingToken", err)
	}

	if err := write(tokenB, "leader-B"); err != nil {
		t.Fatalf("successor leader write failed: %v", err)
	}

	var current int64
	if err := pool.QueryRow(ctx,
		`SELECT token FROM atlas_fencing_state WHERE id = 1`,
	).Scan(&current); err != nil {
		t.Fatal(err)
	}
	if current != tokenB {
		t.Fatalf("database token = %d, want successor token %d", current, tokenB)
	}

	t.Logf("PASS: leader A token=%d revoked; leader B token=%d acquired; stale A write rejected; B write accepted",
		tokenA, tokenB)
}
