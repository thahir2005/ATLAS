package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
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

func TestReadVaultCredentialsIncludesFencingToken(t *testing.T) {
	path := filepath.Join(t.TempDir(), "db-creds")
	content := "username=atlas_app\npassword=test-password\nenvironment=test\nfencing_admin_token=test-fencing-token\n"
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}

	credentials, err := readVaultCredentials(path)
	if err != nil {
		t.Fatal(err)
	}
	if credentials.FencingAdminToken != "test-fencing-token" {
		t.Fatal("fencing admin token was not parsed correctly")
	}
}
