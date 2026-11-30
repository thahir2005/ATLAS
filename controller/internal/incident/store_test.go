package incident

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func TestPersistentManagerSurvivesRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "incidents.json")
	now := time.Now().UTC()

	first, err := NewPersistentManager(path)
	if err != nil {
		t.Fatal(err)
	}

	opened, created, err := first.Open(testManagedIncident(), now)
	if err != nil || !created || opened.Status != Open {
		t.Fatalf("open failed: %+v %v", opened, err)
	}

	second, err := NewPersistentManager(path)
	if err != nil {
		t.Fatal(err)
	}
	restored, exists := second.Get("Mumbai", "application")
	if !exists || restored.Status != Open {
		t.Fatalf("incident not restored: %+v", restored)
	}

	_, err = second.Acknowledge("Mumbai", "application", now.Add(time.Second))
	if err != nil {
		t.Fatal(err)
	}

	third, err := NewPersistentManager(path)
	if err != nil {
		t.Fatal(err)
	}
	restored, exists = third.Get("Mumbai", "application")
	if !exists || restored.Status != Acknowledged {
		t.Fatalf("acknowledged state not restored: %+v", restored)
	}

	_, err = third.Resolve("Mumbai", "application", "confirmed recovery", now.Add(2*time.Second))
	if err != nil {
		t.Fatal(err)
	}

	fourth, err := NewPersistentManager(path)
	if err != nil {
		t.Fatal(err)
	}
	restored, exists = fourth.Get("Mumbai", "application")
	if !exists || restored.Status != Resolved ||
		restored.ResolutionEvidence != "confirmed recovery" {
		t.Fatalf("resolved state not restored: %+v", restored)
	}
}

func TestPersistentManagerRejectsCorruptStore(t *testing.T) {
	path := filepath.Join(t.TempDir(), "broken.json")
	if err := os.WriteFile(path, []byte("{invalid"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := NewPersistentManager(path); err == nil {
		t.Fatal("expected corrupt store to be rejected")
	}
}

func TestPersistentManagerWriteFailureRollsBackMemory(t *testing.T) {
	blocked := filepath.Join(t.TempDir(), "not-a-directory")
	if err := os.WriteFile(blocked, []byte("file"), 0600); err != nil {
		t.Fatal(err)
	}

	manager := NewManager()
	manager.storePath = filepath.Join(blocked, "incidents.json")

	_, created, err := manager.Open(testManagedIncident(), time.Now().UTC())
	if err == nil || created {
		t.Fatal("expected persistence failure")
	}

	if _, exists := manager.Get("Mumbai", "application"); exists {
		t.Fatal("failed open left an incident in memory")
	}
}

func TestPersistentManagerRejectsInvalidLifecycleState(t *testing.T) {
	path := filepath.Join(t.TempDir(), "incidents.json")
	data := []byte(`{"mumbai/application":{"id":"mumbai/application","status":"UNKNOWN"}}`)
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}

	if _, err := NewPersistentManager(path); err == nil {
		t.Fatal("expected invalid lifecycle state to be rejected")
	}
}

func TestPersistentManagerConcurrentUpdatesSurviveRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "incidents.json")
	manager, err := NewPersistentManager(path)
	if err != nil {
		t.Fatal(err)
	}

	const workers = 32
	type result struct {
		created bool
		err     error
	}
	results := make(chan result, workers)

	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, created, err := manager.Open(testManagedIncident(), time.Now().UTC())
			results <- result{created: created, err: err}
		}()
	}
	wg.Wait()
	close(results)

	createdCount := 0
	for result := range results {
		if result.err != nil {
			t.Fatalf("concurrent open failed: %v", result.err)
		}
		if result.created {
			createdCount++
		}
	}

	if createdCount != 1 {
		t.Fatalf("expected exactly one incident creation, got %d", createdCount)
	}
	if got := len(manager.List()); got != 1 {
		t.Fatalf("expected one managed incident, got %d", got)
	}

	restarted, err := NewPersistentManager(path)
	if err != nil {
		t.Fatalf("restart failed to load concurrent updates: %v", err)
	}
	if got := len(restarted.List()); got != 1 {
		t.Fatalf("expected one restored incident, got %d", got)
	}
	if _, exists := restarted.Get("Mumbai", "application"); !exists {
		t.Fatal("concurrently updated incident was not restored")
	}
}
