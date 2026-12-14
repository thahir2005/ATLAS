package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"atlas.local/control-plane/pkg/databasefencing"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestRegionalResourceCRUDAndFencing(t *testing.T) {
	dsn := os.Getenv("ATLAS_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set ATLAS_TEST_DATABASE_URL to run PostgreSQL integration test")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("connect PostgreSQL: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		t.Fatalf("ping PostgreSQL: %v", err)
	}

	store, err := databasefencing.NewFencingStore(pool)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.EnsureSchema(ctx); err != nil {
		t.Fatalf("ensure schema: %v", err)
	}

	var currentToken int64
	if err := pool.QueryRow(ctx,
		`SELECT token FROM atlas_fencing_state WHERE id=1`,
	).Scan(&currentToken); err != nil {
		t.Fatalf("read current fencing token: %v", err)
	}

	if currentToken <= 0 {
		t.Fatalf("expected positive fencing token, got %d", currentToken)
	}

	activeToken := currentToken + 1
	if err := store.AdvanceToken(ctx, activeToken); err != nil {
		t.Fatalf("advance fencing token: %v", err)
	}

	oldPool := databasePool
	oldRegion := region
	databasePoolMu.Lock()
	databasePool = pool
	databasePoolMu.Unlock()
	region = "integration-test"

	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(),
			`DELETE FROM atlas_resources WHERE id LIKE 'integration-%'`)
		databasePoolMu.Lock()
		databasePool = oldPool
		databasePoolMu.Unlock()
		region = oldRegion
	})

	t.Setenv("ATLAS_FENCING_ADMIN_TOKEN", "integration-test-secret")

	resourceID := fmt.Sprintf("integration-%d", time.Now().UnixNano())

	call := func(method, path string, body any) *httptest.ResponseRecorder {
		t.Helper()

		var payload bytes.Buffer
		if body != nil {
			if err := json.NewEncoder(&payload).Encode(body); err != nil {
				t.Fatalf("encode request: %v", err)
			}
		}

		req := httptest.NewRequest(method, path, &payload)
		req.Header.Set("Authorization", "Bearer integration-test-secret")
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()

		resourcesHandler(rec, req)
		return rec
	}

	validBody := func(value string, token int64) map[string]any {
		return map[string]any{
			"id": resourceID, "value": value, "token": token,
		}
	}

	t.Run("create", func(t *testing.T) {
		rec := call(http.MethodPost, "/resources",
			validBody("created-value", activeToken))
		if rec.Code != http.StatusCreated {
			t.Fatalf("create: expected 201, got %d: %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("read-created-resource", func(t *testing.T) {
		rec := call(http.MethodGet, "/resources/"+resourceID, nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("read: expected 200, got %d: %s", rec.Code, rec.Body.String())
		}

		var result resourceResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
			t.Fatalf("decode resource: %v", err)
		}
		if result.ID != resourceID || result.Value != "created-value" ||
			result.Region != "integration-test" {
			t.Fatalf("unexpected resource: %+v", result)
		}
	})

	t.Run("update", func(t *testing.T) {
		rec := call(http.MethodPut, "/resources/"+resourceID,
			validBody("updated-value", activeToken))
		if rec.Code != http.StatusOK {
			t.Fatalf("update: expected 200, got %d: %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("read-updated-resource", func(t *testing.T) {
		rec := call(http.MethodGet, "/resources/"+resourceID, nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("read updated: expected 200, got %d", rec.Code)
		}

		var result resourceResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		if result.Value != "updated-value" {
			t.Fatalf("expected updated value, got %q", result.Value)
		}
	})

	t.Run("reject-stale-create", func(t *testing.T) {
		staleID := resourceID + "-stale"
		rec := call(http.MethodPost, "/resources",
			map[string]any{"id": staleID, "value": "must-not-exist", "token": currentToken})
		if rec.Code != http.StatusConflict {
			t.Fatalf("stale create: expected 409, got %d: %s", rec.Code, rec.Body.String())
		}

		read := call(http.MethodGet, "/resources/"+staleID, nil)
		if read.Code != http.StatusNotFound {
			t.Fatalf("stale resource should not exist: expected 404, got %d", read.Code)
		}
	})

	t.Run("reject-stale-update", func(t *testing.T) {
		rec := call(http.MethodPut, "/resources/"+resourceID,
			validBody("stale-overwrite", currentToken))
		if rec.Code != http.StatusConflict {
			t.Fatalf("stale update: expected 409, got %d: %s", rec.Code, rec.Body.String())
		}

		read := call(http.MethodGet, "/resources/"+resourceID, nil)
		if read.Code != http.StatusOK {
			t.Fatalf("read after stale update: expected 200, got %d", read.Code)
		}

		var result resourceResponse
		if err := json.Unmarshal(read.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		if result.Value != "updated-value" {
			t.Fatalf("stale update changed data: got %q", result.Value)
		}
	})

	t.Run("duplicate-create", func(t *testing.T) {
		rec := call(http.MethodPost, "/resources",
			validBody("duplicate", activeToken))
		if rec.Code != http.StatusConflict {
			t.Fatalf("duplicate create: expected 409, got %d: %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("unauthorized-request", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/resources/"+resourceID, nil)
		rec := httptest.NewRecorder()
		resourcesHandler(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("unauthorized request: expected 401, got %d", rec.Code)
		}
	})

	t.Run("unsupported-method", func(t *testing.T) {
		rec := call(http.MethodPatch, "/resources/"+resourceID, nil)
		if rec.Code != http.StatusMethodNotAllowed {
			t.Fatalf("unsupported method: expected 405, got %d", rec.Code)
		}
	})

	t.Run("delete", func(t *testing.T) {
		rec := call(http.MethodDelete, "/resources/"+resourceID,
			map[string]any{"token": activeToken})
		if rec.Code != http.StatusOK {
			t.Fatalf("delete: expected 200, got %d: %s", rec.Code, rec.Body.String())
		}

		read := call(http.MethodGet, "/resources/"+resourceID, nil)
		if read.Code != http.StatusNotFound {
			t.Fatalf("read after delete: expected 404, got %d", read.Code)
		}
	})
}

// TestConcurrentResourceWritesDuringFencingTransition exercises concurrent
// regional writes while the authoritative PostgreSQL fencing token advances.
func TestConcurrentResourceWritesDuringFencingTransition(t *testing.T) {
	dsn := os.Getenv("ATLAS_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set ATLAS_TEST_DATABASE_URL to run PostgreSQL integration test")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		t.Fatal(err)
	}

	store, err := databasefencing.NewFencingStore(pool)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.EnsureSchema(ctx); err != nil {
		t.Fatal(err)
	}

	var previousToken int64
	if err := pool.QueryRow(ctx,
		`SELECT token FROM atlas_fencing_state WHERE id=1`,
	).Scan(&previousToken); err != nil {
		t.Fatal(err)
	}

	oldToken := previousToken + 1
	newToken := oldToken + 1
	if err := store.AdvanceToken(ctx, oldToken); err != nil {
		t.Fatal(err)
	}

	oldPool, oldRegion := databasePool, region
	runID := fmt.Sprintf("loadtest-%d", time.Now().UnixNano())

	databasePoolMu.Lock()
	databasePool = pool
	databasePoolMu.Unlock()
	region = "concurrency-test"

	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(),
			`DELETE FROM atlas_resources WHERE id LIKE $1`, runID+"-%")
		databasePoolMu.Lock()
		databasePool = oldPool
		databasePoolMu.Unlock()
		region = oldRegion
	})

	t.Setenv("ATLAS_FENCING_ADMIN_TOKEN", "integration-test-secret")

	const workers = 24
	const writesPerWorker = 8

	runBatch := func(token int64, phase string) (int64, int64, int64) {
		t.Helper()

		start := make(chan struct{})
		var wg sync.WaitGroup
		var accepted atomic.Int64
		var rejected atomic.Int64
		var unexpected atomic.Int64

		for worker := 0; worker < workers; worker++ {
			wg.Add(1)
			go func(worker int) {
				defer wg.Done()
				<-start

				for iteration := 0; iteration < writesPerWorker; iteration++ {
					id := fmt.Sprintf("%s-%s-%d-%d",
						runID, phase, worker, iteration)

					body, _ := json.Marshal(map[string]any{
						"id": id, "value": "concurrent-write", "token": token,
					})
					req := httptest.NewRequest(http.MethodPost, "/resources",
						bytes.NewReader(body))
					req.Header.Set("Authorization", "Bearer integration-test-secret")
					req.Header.Set("Content-Type", "application/json")

					rec := httptest.NewRecorder()
					resourcesHandler(rec, req)

					switch rec.Code {
					case http.StatusCreated:
						accepted.Add(1)
					case http.StatusConflict:
						rejected.Add(1)
					default:
						unexpected.Add(1)
						t.Errorf("%s: unexpected HTTP %d: %s",
							phase, rec.Code, rec.Body.String())
					}
				}
			}(worker)
		}

		close(start)
		wg.Wait()
		return accepted.Load(), rejected.Load(), unexpected.Load()
	}

	started := time.Now()

	// Phase 1: all concurrent writes use the currently valid token.
	accepted, rejected, unexpected := runBatch(oldToken, "before-transition")
	expected := int64(workers * writesPerWorker)
	if accepted != expected || rejected != 0 || unexpected != 0 {
		t.Fatalf("before transition: accepted=%d rejected=%d unexpected=%d; expected %d accepted",
			accepted, rejected, unexpected, expected)
	}

	// Phase 2: advance the authoritative token, then replay old-token writes.
	if err := store.AdvanceToken(ctx, newToken); err != nil {
		t.Fatalf("advance token during transition: %v", err)
	}

	acceptedAfter, rejectedAfter, unexpectedAfter :=
		runBatch(oldToken, "after-transition")

	if acceptedAfter != 0 || rejectedAfter != expected || unexpectedAfter != 0 {
		t.Fatalf("after transition: accepted=%d rejected=%d unexpected=%d; expected %d stale rejections",
			acceptedAfter, rejectedAfter, unexpectedAfter, expected)
	}

	// Verify the new token remains valid.
	body, _ := json.Marshal(map[string]any{
		"id": runID + "-current-token", "value": "accepted", "token": newToken,
	})
	req := httptest.NewRequest(http.MethodPost, "/resources", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer integration-test-secret")
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	resourcesHandler(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("current token: expected 201, got %d: %s",
			rec.Code, rec.Body.String())
	}

	t.Logf("Concurrent fencing test: workers=%d writes_per_phase=%d duration=%s",
		workers, expected, time.Since(started))
	t.Logf("Before transition: accepted=%d rejected=%d", accepted, rejected)
	t.Logf("After transition: accepted=%d stale_rejected=%d",
		acceptedAfter, rejectedAfter)
}

// TestRegionalRecoveryAfterServerAndDatabasePoolRestart verifies that
// committed resources survive API restart and database-pool replacement.
func TestRegionalRecoveryAfterServerAndDatabasePoolRestart(t *testing.T) {
	dsn := os.Getenv("ATLAS_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set ATLAS_TEST_DATABASE_URL to run PostgreSQL integration test")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pool1, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	if err := pool1.Ping(ctx); err != nil {
		pool1.Close()
		t.Fatal(err)
	}

	store1, err := databasefencing.NewFencingStore(pool1)
	if err != nil {
		pool1.Close()
		t.Fatal(err)
	}
	if err := store1.EnsureSchema(ctx); err != nil {
		pool1.Close()
		t.Fatal(err)
	}

	var previousToken int64
	if err := pool1.QueryRow(ctx,
		`SELECT token FROM atlas_fencing_state WHERE id=1`,
	).Scan(&previousToken); err != nil {
		pool1.Close()
		t.Fatal(err)
	}

	activeToken := previousToken + 1
	if err := store1.AdvanceToken(ctx, activeToken); err != nil {
		pool1.Close()
		t.Fatal(err)
	}

	oldPool, oldRegion := databasePool, region
	resourceID := fmt.Sprintf("recovery-%d", time.Now().UnixNano())

	databasePoolMu.Lock()
	databasePool = pool1
	databasePoolMu.Unlock()
	region = "recovery-test"
	t.Setenv("ATLAS_FENCING_ADMIN_TOKEN", "integration-test-secret")

	t.Cleanup(func() {
		if databasePool != nil {
			_, _ = databasePool.Exec(context.Background(),
				`DELETE FROM atlas_resources WHERE id=$1`, resourceID)
		}
		databasePoolMu.Lock()
		databasePool = oldPool
		databasePoolMu.Unlock()
		region = oldRegion
		pool1.Close()
	})

	newServer := func() *httptest.Server {
		mux := http.NewServeMux()
		mux.HandleFunc("/resources", resourcesHandler)
		mux.HandleFunc("/resources/", resourcesHandler)
		return httptest.NewServer(mux)
	}

	call := func(server *httptest.Server, method, path string, token int64, value string) *http.Response {
		t.Helper()
		var body *bytes.Reader
		if method == http.MethodGet {
			body = bytes.NewReader(nil)
		} else {
			payload, _ := json.Marshal(map[string]any{
				"id": resourceID, "token": token, "value": value,
			})
			body = bytes.NewReader(payload)
		}

		req, err := http.NewRequest(method, server.URL+path, body)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer integration-test-secret")
		req.Header.Set("Content-Type", "application/json")

		resp, err := server.Client().Do(req)
		if err != nil {
			t.Fatalf("%s %s: %v", method, path, err)
		}
		return resp
	}

	// Phase 1: create a committed resource through the first API instance.
	server1 := newServer()
	resp := call(server1, http.MethodPost, "/resources", activeToken, "before-restart")
	resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		server1.Close()
		t.Fatalf("initial create: expected 201, got %d", resp.StatusCode)
	}

	// Phase 2: stop the API and remove its database pool.
	server1.Close()
	pool1.Close()

	databasePoolMu.Lock()
	databasePool = nil
	databasePoolMu.Unlock()

	// Requests while the pool is unavailable must fail closed.
	outageServer := newServer()
	resp = call(outageServer, http.MethodGet, "/resources/"+resourceID, 0, "")
	resp.Body.Close()
	outageServer.Close()
	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("request during database-pool outage: expected 503, got %d", resp.StatusCode)
	}

	// Phase 3: establish a fresh pool and restart the API.
	pool2, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pool2.Close()

	if err := pool2.Ping(ctx); err != nil {
		t.Fatalf("database reconnection failed: %v", err)
	}
	store2, err := databasefencing.NewFencingStore(pool2)
	if err != nil {
		t.Fatal(err)
	}
	if err := store2.EnsureSchema(ctx); err != nil {
		t.Fatal(err)
	}

	databasePoolMu.Lock()
	databasePool = pool2
	databasePoolMu.Unlock()

	server2 := newServer()
	defer server2.Close()

	resp = call(server2, http.MethodGet, "/resources/"+resourceID, 0, "")
	var result resourceResponse
	decodeErr := json.NewDecoder(resp.Body).Decode(&result)
	resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("read after restart: expected 200, got %d", resp.StatusCode)
	}
	if decodeErr != nil {
		t.Fatalf("decode recovered resource: %v", decodeErr)
	}
	if result.Value != "before-restart" || result.ID != resourceID {
		t.Fatalf("resource did not survive restart: %+v", result)
	}

	// Phase 4: advance fencing after recovery and reject the old token.
	recoveredToken := activeToken + 1
	if err := store2.AdvanceToken(ctx, recoveredToken); err != nil {
		t.Fatalf("advance recovered fencing token: %v", err)
	}

	resp = call(server2, http.MethodPut, "/resources/"+resourceID,
		activeToken, "stale-overwrite")
	resp.Body.Close()
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("stale write after recovery: expected 409, got %d", resp.StatusCode)
	}

	resp = call(server2, http.MethodPut, "/resources/"+resourceID,
		recoveredToken, "after-recovery")
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("current-token write after recovery: expected 200, got %d", resp.StatusCode)
	}

	t.Logf("Recovery verified: resource=%s survived API restart and pool replacement; stale token rejected; current token accepted",
		resourceID)
}

// TestDatabasePoolExhaustionAndRecovery verifies that a bounded pgx pool
// rejects an acquisition when exhausted and recovers after a connection
// is released.
func TestDatabasePoolExhaustionAndRecovery(t *testing.T) {
	dsn := os.Getenv("ATLAS_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set ATLAS_TEST_DATABASE_URL to run PostgreSQL integration test")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatalf("parse database config: %v", err)
	}
	config.MaxConns = 4
	config.MinConns = 0

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatalf("create bounded pool: %v", err)
	}
	defer pool.Close()

	connections := make([]*pgxpool.Conn, 0, 4)
	for i := 0; i < 4; i++ {
		conn, err := pool.Acquire(ctx)
		if err != nil {
			t.Fatalf("acquire connection %d: %v", i+1, err)
		}
		connections = append(connections, conn)
	}

	if got := pool.Stat().AcquiredConns(); got != 4 {
		t.Fatalf("expected 4 acquired connections, got %d", got)
	}

	acquireCtx, acquireCancel := context.WithTimeout(ctx, 300*time.Millisecond)
	defer acquireCancel()
	if _, err := pool.Acquire(acquireCtx); err == nil {
		t.Fatal("expected fifth acquisition to time out")
	}

	connections[0].Release()
	connections = connections[1:]

	recoveryCtx, recoveryCancel := context.WithTimeout(ctx, 3*time.Second)
	defer recoveryCancel()
	recovered, err := pool.Acquire(recoveryCtx)
	if err != nil {
		t.Fatalf("pool did not recover after release: %v", err)
	}
	recovered.Release()

	for _, conn := range connections {
		conn.Release()
	}

	t.Log("PASS: four connections acquired, fifth timed out, pool recovered after release")
}
