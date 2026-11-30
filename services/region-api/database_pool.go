package main

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"atlas.local/control-plane/pkg/databasefencing"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	databasePoolMu sync.RWMutex
	databasePool   *pgxpool.Pool
)

func rotateDatabasePool(credentials *DatabaseCredentials) error {
	host := os.Getenv("ATLAS_DATABASE_HOST")
	if host == "" {
		return nil
	}

	port := uint64(5432)
	if value := os.Getenv("ATLAS_DATABASE_PORT"); value != "" {
		parsed, err := strconv.ParseUint(value, 10, 16)
		if err != nil || parsed == 0 {
			return fmt.Errorf("invalid ATLAS_DATABASE_PORT")
		}
		port = parsed
	}

	database := os.Getenv("ATLAS_DATABASE_NAME")
	if database == "" {
		database = "atlasdb"
	}

	config, err := pgxpool.ParseConfig("")
	if err != nil {
		return fmt.Errorf("parse database pool config: %w", err)
	}

	config.ConnConfig.Host = host
	config.ConnConfig.Port = uint16(port)
	config.ConnConfig.Database = database
	config.ConnConfig.User = credentials.Username
	config.ConnConfig.Password = credentials.Password
	config.ConnConfig.TLSConfig = nil
	config.ConnConfig.ConnectTimeout = 4 * time.Second
	config.MaxConns = 4

	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()

	newPool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return fmt.Errorf("create database pool: %w", err)
	}

	if err := newPool.Ping(ctx); err != nil {
		newPool.Close()
		return fmt.Errorf("new database credentials were rejected; retaining previous pool: %w", err)
	}

	fencing, err := databasefencing.NewFencingStore(newPool)
	if err != nil {
		newPool.Close()
		return err
	}
	if err := fencing.EnsureSchema(ctx); err != nil {
		newPool.Close()
		return fmt.Errorf("initialize database fencing: %w", err)
	}

	databasePoolMu.Lock()
	oldPool := databasePool
	databasePool = newPool
	databasePoolMu.Unlock()

	if oldPool != nil {
		oldPool.Close()
	}

	return nil
}

func databaseHealthHandler(w http.ResponseWriter, r *http.Request) {
	databasePoolMu.RLock()
	defer databasePoolMu.RUnlock()

	if databasePool == nil {
		http.Error(w, `{"status":"not_connected"}`, http.StatusServiceUnavailable)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	if err := databasePool.Ping(ctx); err != nil {
		http.Error(w, `{"status":"unhealthy"}`, http.StatusServiceUnavailable)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "{\"status\":\"healthy\",\"database\":\"connected\",\"timestamp\":%q}\n",
		time.Now().UTC().Format(time.RFC3339Nano))
}

func authorizeFencingRequest(w http.ResponseWriter, r *http.Request) bool {
	expected := os.Getenv("ATLAS_FENCING_ADMIN_TOKEN")
	if expected == "" {
		http.Error(w, `{"error":"fencing API is not configured"}`, http.StatusServiceUnavailable)
		return false
	}

	provided := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	if subtle.ConstantTimeCompare([]byte(provided), []byte(expected)) != 1 {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return false
	}
	return true
}

func fencingStore() (*databasefencing.FencingStore, func(), error) {
	databasePoolMu.RLock()

	if databasePool == nil {
		databasePoolMu.RUnlock()
		return nil, nil, fmt.Errorf("database is not connected")
	}

	store, err := databasefencing.NewFencingStore(databasePool)
	if err != nil {
		databasePoolMu.RUnlock()
		return nil, nil, err
	}
	return store, databasePoolMu.RUnlock, nil
}

func fencingAdvanceHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, `{"error":"POST required"}`, http.StatusMethodNotAllowed)
		return
	}
	if !authorizeFencingRequest(w, r) {
		return
	}

	var request struct {
		Token int64 `json:"token"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&request); err != nil {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}

	store, release, err := fencingStore()
	if err != nil {
		http.Error(w, `{"error":"database unavailable"}`, http.StatusServiceUnavailable)
		return
	}
	defer release()

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	if err := store.AdvanceToken(ctx, request.Token); err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, databasefencing.ErrTokenRegression) {
			status = http.StatusConflict
		}
		http.Error(w, fmt.Sprintf(`{"error":%q}`, err.Error()), status)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"status": "token_advanced", "token": request.Token})
}

func protectedWriteHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, `{"error":"POST required"}`, http.StatusMethodNotAllowed)
		return
	}
	if !authorizeFencingRequest(w, r) {
		return
	}

	var request struct {
		Token int64  `json:"token"`
		Value string `json:"value"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&request); err != nil {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}
	if request.Value == "" || len(request.Value) > 2048 {
		http.Error(w, `{"error":"value must contain 1 to 2048 bytes"}`, http.StatusBadRequest)
		return
	}

	databasePoolMu.RLock()
	defer databasePoolMu.RUnlock()

	if databasePool == nil {
		http.Error(w, `{"error":"database unavailable"}`, http.StatusServiceUnavailable)
		return
	}

	store, err := databasefencing.NewFencingStore(databasePool)
	if err != nil {
		http.Error(w, `{"error":"fencing unavailable"}`, http.StatusServiceUnavailable)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	err = store.WithFencedTransaction(ctx, request.Token, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx,
			`INSERT INTO atlas_protected_records (region, value) VALUES ($1, $2)`,
			region, request.Value,
		)
		return err
	})
	if err != nil {
		status := http.StatusConflict
		if !errors.Is(err, databasefencing.ErrStaleFencingToken) {
			status = http.StatusServiceUnavailable
		}
		http.Error(w, fmt.Sprintf(`{"error":%q}`, err.Error()), status)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"status": "write_accepted"})
}
