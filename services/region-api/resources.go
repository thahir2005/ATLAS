package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"atlas.local/control-plane/pkg/databasefencing"
	"github.com/jackc/pgx/v5"
)

var (
	errResourceNotFound = errors.New("resource not found")
	errResourceExists   = errors.New("resource already exists")
)

type resourceRequest struct {
	ID    string `json:"id"`
	Value string `json:"value"`
	Token int64  `json:"token"`
}

type resourceResponse struct {
	ID        string `json:"id"`
	Region    string `json:"region"`
	Value     string `json:"value"`
	UpdatedAt string `json:"updated_at"`
}

func resourcesHandler(w http.ResponseWriter, r *http.Request) {
	if !authorizeFencingRequest(w, r) {
		return
	}

	id := strings.TrimPrefix(r.URL.Path, "/resources")
	id = strings.TrimPrefix(id, "/")
	if id == "" && r.Method != http.MethodPost {
		http.Error(w, `{"error":"resource ID required"}`, http.StatusBadRequest)
		return
	}
	if strings.Contains(id, "/") || len(id) > 128 {
		http.Error(w, `{"error":"invalid resource ID"}`, http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodPost:
		if id != "" {
			http.Error(w, `{"error":"POST must target /resources"}`, http.StatusBadRequest)
			return
		}
		createResource(w, r)
	case http.MethodGet:
		getResource(w, r, id)
	case http.MethodPut:
		updateResource(w, r, id)
	case http.MethodDelete:
		deleteResource(w, r, id)
	default:
		w.Header().Set("Allow", "GET, POST, PUT, DELETE")
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
	}
}

func decodeResourceRequest(w http.ResponseWriter, r *http.Request, requireValue bool) (resourceRequest, bool) {
	var request resourceRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&request); err != nil {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return request, false
	}
	if request.Token <= 0 || (requireValue && request.Value == "") || len(request.Value) > 2048 {
		http.Error(w, `{"error":"positive token and valid value are required"}`, http.StatusBadRequest)
		return request, false
	}
	return request, true
}

func resourceStore(w http.ResponseWriter) (*databasefencing.FencingStore, func(), bool) {
	store, release, err := fencingStore()
	if err != nil {
		http.Error(w, `{"error":"database unavailable"}`, http.StatusServiceUnavailable)
		return nil, nil, false
	}
	return store, release, true
}

func resourceWriteError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, databasefencing.ErrStaleFencingToken):
		http.Error(w, `{"error":"stale fencing token"}`, http.StatusConflict)
	case errors.Is(err, errResourceNotFound):
		http.Error(w, `{"error":"resource not found"}`, http.StatusNotFound)
	case errors.Is(err, errResourceExists):
		http.Error(w, `{"error":"resource already exists"}`, http.StatusConflict)
	default:
		http.Error(w, `{"error":"resource operation failed"}`, http.StatusServiceUnavailable)
	}
}

func createResource(w http.ResponseWriter, r *http.Request) {
	request, ok := decodeResourceRequest(w, r, true)
	if !ok {
		return
	}
	if strings.TrimSpace(request.ID) == "" || len(request.ID) > 128 ||
		strings.Contains(request.ID, "/") {
		http.Error(w, `{"error":"valid resource ID is required"}`, http.StatusBadRequest)
		return
	}

	store, release, ok := resourceStore(w)
	if !ok {
		return
	}
	defer release()

	ctx, cancel := requestContext(r)
	defer cancel()

	err := store.WithFencedTransaction(ctx, request.Token, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx,
			`INSERT INTO atlas_resources(id, region, value) VALUES($1, $2, $3)`,
			request.ID, region, request.Value)
		if err != nil {
			if strings.Contains(strings.ToLower(err.Error()), "duplicate key") {
				return errResourceExists
			}
			return err
		}
		return nil
	})
	if err != nil {
		resourceWriteError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"status": "created", "id": request.ID})
}

func getResource(w http.ResponseWriter, r *http.Request, id string) {
	databasePoolMu.RLock()
	defer databasePoolMu.RUnlock()
	if databasePool == nil {
		http.Error(w, `{"error":"database unavailable"}`, http.StatusServiceUnavailable)
		return
	}

	ctx, cancel := requestContext(r)
	defer cancel()

	var result resourceResponse
	var updatedAt time.Time
	err := databasePool.QueryRow(ctx,
		`SELECT id, region, value, updated_at FROM atlas_resources WHERE id=$1 AND region=$2`,
		id, region,
	).Scan(&result.ID, &result.Region, &result.Value, &updatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, `{"error":"resource not found"}`, http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, `{"error":"resource read failed"}`, http.StatusServiceUnavailable)
		return
	}
	result.UpdatedAt = updatedAt.UTC().Format(time.RFC3339Nano)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func updateResource(w http.ResponseWriter, r *http.Request, id string) {
	request, ok := decodeResourceRequest(w, r, true)
	if !ok {
		return
	}
	store, release, ok := resourceStore(w)
	if !ok {
		return
	}
	defer release()

	ctx, cancel := requestContext(r)
	defer cancel()

	err := store.WithFencedTransaction(ctx, request.Token, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx,
			`UPDATE atlas_resources SET value=$1, updated_at=now()
			 WHERE id=$2 AND region=$3`,
			request.Value, id, region)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return errResourceNotFound
		}
		return nil
	})
	if err != nil {
		resourceWriteError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "updated", "id": id})
}

func deleteResource(w http.ResponseWriter, r *http.Request, id string) {
	request, ok := decodeResourceRequest(w, r, false)
	if !ok {
		return
	}
	store, release, ok := resourceStore(w)
	if !ok {
		return
	}
	defer release()

	ctx, cancel := requestContext(r)
	defer cancel()

	err := store.WithFencedTransaction(ctx, request.Token, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx,
			`DELETE FROM atlas_resources WHERE id=$1 AND region=$2`,
			id, region)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return errResourceNotFound
		}
		return nil
	})
	if err != nil {
		resourceWriteError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "deleted", "id": id})
}

func requestContext(r *http.Request) (context.Context, context.CancelFunc) {
	return context.WithTimeout(r.Context(), 5*time.Second)
}
