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

	start := make(chan struct{})
	var wg sync.WaitGroup
	var success atomic.Int64
	var rejected atomic.Int64
	var unexpected atomic.Int64

	started := time.Now()

	for worker := 0; worker < workers; worker++ {
		wg.Add(1)
		go func(worker int) {
			defer wg.Done()
			<-start

			for iteration := 0; iteration < writesPerWorker; iteration++ {
				id := fmt.Sprintf("%s-%d-%d", runID, worker, iteration)

				body, _ := json.Marshal(map[string]any{
					"id": id, "value": "concurrent-write", "token": oldToken,
				})
				req := httptest.NewRequest(http.MethodPost, "/resources",
					bytes.NewReader(body))
				req.Header.Set("Authorization", "Bearer integration-test-secret")
				req.Header.Set("Content-Type", "application/json")

				rec := httptest.NewRecorder()
				resourcesHandler(rec, req)

				switch rec.Code {
				case http.StatusCreated:
					success.Add(1)
				case http.StatusConflict:
					rejected.Add(1)
				default:
					unexpected.Add(1)
					t.Logf("unexpected response %d: %s", rec.Code, rec.Body.String())
				}
			}
		}(worker)
	}

	close(start)

	// Advance the authoritative token while the workload is running.
	if err := store.AdvanceToken(ctx, newToken); err != nil {
		t.Fatalf("advance token during workload: %v", err)
	}

	wg.Wait()
	elapsed := time.Since(started)
	total := int64(workers * writesPerWorker)

	t.Logf("Concurrent workload: workers=%d requests=%d duration=%s",
		workers, total, elapsed)
	t.Logf("Accepted=%d stale_rejected=%d unexpected=%d",
		success.Load(), rejected.Load(), unexpected.Load())

	if unexpected.Load() != 0 {
		t.Fatalf("unexpected HTTP responses: %d", unexpected.Load())
	}

	// Once the new token is installed, every old-token write must be rejected.
	body, _ := json.Marshal(map[string]any{
		"id":    runID + "-post-transition",
		"value": "must-be-rejected",
		"token": oldToken,
	})
	req := httptest.NewRequest(http.MethodPost, "/resources", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer integration-test-secret")
	rec := httptest.NewRecorder()
	resourcesHandler(rec, req)

	if rec.Code != http.StatusConflict {
		t.Fatalf("old token after transition: expected 409, got %d: %s",
			rec.Code, rec.Body.String())
	}

	// Verify the current fencing token can still write successfully.
	body, _ = json.Marshal(map[string]any{
		"id":    runID + "-current-token",
		"value": "accepted",
		"token": newToken,
	})
	req = httptest.NewRequest(http.MethodPost, "/resources", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer integration-test-secret")
	rec = httptest.NewRecorder()
	resourcesHandler(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("current token: expected 201, got %d: %s",
			rec.Code, rec.Body.String())
	}
}
