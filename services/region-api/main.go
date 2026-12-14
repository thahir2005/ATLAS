package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

type Response struct {
	Service   string `json:"service"`
	Region    string `json:"region"`
	Status    string `json:"status"`
	Timestamp string `json:"timestamp"`
}

type DatabaseCredentials struct {
	Username          string
	Password          string
	Environment       string
	FencingAdminToken string
}

var region string
var version = "1.0.0"
var dbCredentials *DatabaseCredentials
var credentialsMu sync.RWMutex

func readVaultCredentials(path string) (*DatabaseCredentials, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read Vault credentials: %w", err)
	}

	values := make(map[string]string)
	for _, line := range strings.Split(string(data), "\n") {
		key, value, ok := strings.Cut(strings.TrimSpace(line), "=")
		if ok {
			values[strings.TrimSpace(key)] = strings.TrimSpace(value)
		}
	}

	credentials := &DatabaseCredentials{
		Username:          values["username"],
		Password:          values["password"],
		Environment:       values["environment"],
		FencingAdminToken: values["fencing_admin_token"],
	}

	if credentials.Username == "" || credentials.Password == "" || credentials.Environment == "" {
		return nil, fmt.Errorf("Vault credentials are incomplete")
	}

	return credentials, nil
}

func loadVaultCredentials() error {
	path := os.Getenv("ATLAS_DB_CREDENTIALS_FILE")
	if path == "" {
		return nil
	}

	credentials, err := readVaultCredentials(path)
	if err != nil {
		return err
	}

	credentialsMu.RLock()
	previous := dbCredentials
	changed := previous == nil || *previous != *credentials
	databaseChanged := previous == nil ||
		previous.Username != credentials.Username ||
		previous.Password != credentials.Password ||
		previous.Environment != credentials.Environment
	credentialsMu.RUnlock()

	if !changed {
		return nil
	}

	if databaseChanged && os.Getenv("ATLAS_DATABASE_HOST") != "" {
		if err := rotateDatabasePool(credentials); err != nil {
			return err
		}
	}

	credentialsMu.Lock()
	dbCredentials = credentials
	credentialsMu.Unlock()

	log.Printf("Vault credentials loaded or refreshed: username=%s environment=%s",
		credentials.Username, credentials.Environment)

	return nil
}

func watchVaultCredentials(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for range ticker.C {
		if err := loadVaultCredentials(); err != nil {
			log.Printf("Vault credential refresh failed; retaining last valid credentials: %v", err)
		}
	}
}

func respond(w http.ResponseWriter, status string) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(Response{
		Service:   "ATLAS Regional API",
		Region:    region,
		Status:    status,
		Timestamp: time.Now().UTC().Format(time.RFC3339Nano),
	})
}

func main() {
	listen := flag.String("listen", "127.0.0.1:8080", "HTTP listen address")
	healthcheck := flag.Bool("healthcheck", false, "Check local HTTP health endpoint")
	regionFlag := flag.String("region", "unknown", "Region name")
	flag.Parse()

	if *healthcheck {
		resp, err := http.Get("http://127.0.0.1:8080/health")
		if err != nil {
			log.Fatal(err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			log.Fatalf("health check failed: %s", resp.Status)
		}
		return
	}

	if err := loadVaultCredentials(); err != nil {
		log.Fatal(err)
	}

	if os.Getenv("ATLAS_DB_CREDENTIALS_FILE") != "" {
		go watchVaultCredentials(2 * time.Second)
	}

	region = *regionFlag

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		respond(w, "running")
	})
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		respond(w, "healthy")
	})
	http.HandleFunc("/region", func(w http.ResponseWriter, r *http.Request) {
		respond(w, "available")
	})
	http.HandleFunc("/db/health", databaseHealthHandler)
	http.HandleFunc("/db/protected-write", protectedWriteHandler)
	http.HandleFunc("/resources", resourcesHandler)
	http.HandleFunc("/resources/", resourcesHandler)
	http.HandleFunc("/version", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"service": "ATLAS Regional API",
			"version": version,
			"region":  region,
		})
	})

	log.Printf("ATLAS Regional API starting: region=%s address=%s", region, *listen)

	server := &http.Server{
		Addr:              *listen,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Fatal(server.ListenAndServe())
}
