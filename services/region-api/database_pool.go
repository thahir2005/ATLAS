package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"sync"
	"time"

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
