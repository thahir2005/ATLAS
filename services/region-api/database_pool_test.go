package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRotateDatabasePoolDisabledWithoutHost(t *testing.T) {
	t.Setenv("ATLAS_DATABASE_HOST", "")

	err := rotateDatabasePool(&DatabaseCredentials{
		Username: "atlas_app",
		Password: "test-only",
	})
	if err != nil {
		t.Fatalf("expected no-op without database host, got: %v", err)
	}
}

func TestRotateDatabasePoolRejectsInvalidPort(t *testing.T) {
	t.Setenv("ATLAS_DATABASE_HOST", "127.0.0.1")
	t.Setenv("ATLAS_DATABASE_PORT", "invalid")

	err := rotateDatabasePool(&DatabaseCredentials{
		Username: "atlas_app",
		Password: "test-only",
	})
	if err == nil {
		t.Fatal("expected invalid database port error")
	}
}

func TestDatabaseHealthWithoutPool(t *testing.T) {
	databasePoolMu.Lock()
	oldPool := databasePool
	databasePool = nil
	databasePoolMu.Unlock()

	defer func() {
		databasePoolMu.Lock()
		databasePool = oldPool
		databasePoolMu.Unlock()
	}()

	req := httptest.NewRequest(http.MethodGet, "/db/health", nil)
	rec := httptest.NewRecorder()

	databaseHealthHandler(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected status %d, got %d", http.StatusServiceUnavailable, rec.Code)
	}
}
