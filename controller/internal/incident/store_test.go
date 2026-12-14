package incident

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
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

func TestPersistentManagerUsesRestrictedPermissions(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "private", "incidents.json")

	manager, err := NewPersistentManager(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := manager.Open(testManagedIncident(), time.Now().UTC()); err != nil {
		t.Fatal(err)
	}

	fileInfo, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := fileInfo.Mode().Perm(); got != 0600 {
		t.Fatalf("store permissions = %04o, want 0600", got)
	}

	dirInfo, err := os.Stat(filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}
	if got := dirInfo.Mode().Perm(); got != 0700 {
		t.Fatalf("directory permissions = %04o, want 0700", got)
	}
}

func TestPersistentManagerCleansTemporaryFilesAfterWriteFailure(t *testing.T) {
	parent := t.TempDir()
	target := filepath.Join(parent, "incidents.json")

	// Renaming a temporary file over a non-empty directory must fail.
	if err := os.Mkdir(target, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(target, "existing"), []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}

	manager := NewManager()
	manager.storePath = target

	if _, _, err := manager.Open(testManagedIncident(), time.Now().UTC()); err == nil {
		t.Fatal("expected persistence failure")
	}

	entries, err := os.ReadDir(parent)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".incidents-") {
			t.Fatalf("temporary file was not cleaned up: %s", entry.Name())
		}
	}
}

func TestPersistentManagerRepeatedLifecycleRestarts(t *testing.T) {
	path := filepath.Join(t.TempDir(), "incidents.json")
	now := time.Now().UTC()

	manager, err := NewPersistentManager(path)
	if err != nil {
		t.Fatal(err)
	}

	for cycle := 0; cycle < 5; cycle++ {
		_, created, err := manager.Open(testManagedIncident(), now.Add(time.Duration(cycle)*time.Minute))
		if err != nil || !created {
			t.Fatalf("cycle %d open failed: created=%v err=%v", cycle, created, err)
		}

		manager, err = NewPersistentManager(path)
		if err != nil {
			t.Fatalf("cycle %d open restart failed: %v", cycle, err)
		}

		_, err = manager.Acknowledge("Mumbai", "application", now.Add(time.Duration(cycle)*time.Minute+time.Second))
		if err != nil {
			t.Fatalf("cycle %d acknowledge failed: %v", cycle, err)
		}

		manager, err = NewPersistentManager(path)
		if err != nil {
			t.Fatalf("cycle %d acknowledge restart failed: %v", cycle, err)
		}

		_, err = manager.Resolve("Mumbai", "application", "recovery verified", now.Add(time.Duration(cycle)*time.Minute+2*time.Second))
		if err != nil {
			t.Fatalf("cycle %d resolve failed: %v", cycle, err)
		}

		manager, err = NewPersistentManager(path)
		if err != nil {
			t.Fatalf("cycle %d resolve restart failed: %v", cycle, err)
		}

		item, exists := manager.Get("Mumbai", "application")
		if !exists || item.Status != Resolved || item.ResolutionEvidence != "recovery verified" {
			t.Fatalf("cycle %d restored invalid state: %+v", cycle, item)
		}
	}
}

func TestPersistentManagerRejectsInvalidLifecycleInvariants(t *testing.T) {
	now := time.Now().UTC()

	tests := []struct {
		name   string
		mutate func(*ManagedIncident)
	}{
		{
			name: "acknowledgement timestamp missing",
			mutate: func(item *ManagedIncident) {
				item.Status = Acknowledged
			},
		},
		{
			name: "resolution timestamp missing",
			mutate: func(item *ManagedIncident) {
				item.Status = Resolved
				item.ResolutionEvidence = "recovery verified"
			},
		},
		{
			name: "resolution evidence missing",
			mutate: func(item *ManagedIncident) {
				item.Status = Resolved
				item.ResolvedAt = timePointer(now.Add(time.Minute))
			},
		},
		{
			name: "acknowledgement precedes opening",
			mutate: func(item *ManagedIncident) {
				item.Status = Acknowledged
				item.AcknowledgedAt = timePointer(now.Add(-time.Second))
			},
		},
		{
			name: "resolution precedes opening",
			mutate: func(item *ManagedIncident) {
				item.Status = Resolved
				item.ResolvedAt = timePointer(now.Add(-time.Second))
				item.ResolutionEvidence = "recovery verified"
			},
		},
		{
			name: "identity mismatch",
			mutate: func(item *ManagedIncident) {
				item.Incident.Region = "Singapore"
			},
		},
		{
			name: "unexpected resolution details",
			mutate: func(item *ManagedIncident) {
				item.ResolvedAt = timePointer(now.Add(time.Minute))
				item.ResolutionEvidence = "unexpected"
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			item := ManagedIncident{
				ID:       "mumbai/application",
				Incident: testManagedIncident(),
				Status:   Open,
				OpenedAt: now,
			}
			tt.mutate(&item)

			data, err := json.Marshal(map[string]ManagedIncident{
				item.ID: item,
			})
			if err != nil {
				t.Fatal(err)
			}

			path := filepath.Join(t.TempDir(), "incidents.json")
			if err := os.WriteFile(path, data, 0600); err != nil {
				t.Fatal(err)
			}

			if _, err := NewPersistentManager(path); err == nil {
				t.Fatal("expected invalid lifecycle state to be rejected")
			}
		})
	}
}

func timePointer(value time.Time) *time.Time {
	return &value
}

// TestPersistentManagerIndependentProcessesPreserveAllWrites verifies
// that separate OS processes cannot overwrite one another's updates.
func TestPersistentManagerIndependentProcessesPreserveAllWrites(t *testing.T) {
	if worker := os.Getenv("ATLAS_INCIDENT_WRITER"); worker != "" {
		path := os.Getenv("ATLAS_INCIDENT_STORE")
		manager, err := NewPersistentManager(path)
		if err != nil {
			t.Fatal(err)
		}

		incident := testManagedIncident()
		incident.Region = worker
		incident.Component = "application"

		if _, created, err := manager.Open(incident, time.Now().UTC()); err != nil || !created {
			t.Fatalf("writer %s failed: created=%v err=%v", worker, created, err)
		}
		return
	}

	path := filepath.Join(t.TempDir(), "incidents.json")
	regions := []string{"Mumbai", "Singapore", "Frankfurt", "Tokyo"}

	var wg sync.WaitGroup
	errs := make(chan error, len(regions))

	for _, region := range regions {
		wg.Add(1)
		go func(region string) {
			defer wg.Done()

			cmd := exec.Command(os.Args[0], "-test.run=^TestPersistentManagerIndependentProcessesPreserveAllWrites$")
			cmd.Env = append(os.Environ(),
				"ATLAS_INCIDENT_WRITER="+region,
				"ATLAS_INCIDENT_STORE="+path,
			)
			if output, err := cmd.CombinedOutput(); err != nil {
				errs <- fmt.Errorf("writer %s: %w: %s", region, err, output)
			}
		}(region)
	}

	wg.Wait()
	close(errs)

	for err := range errs {
		t.Error(err)
	}

	manager, err := NewPersistentManager(path)
	if err != nil {
		t.Fatal(err)
	}

	items := manager.List()
	if len(items) != len(regions) {
		t.Fatalf("lost process writes: got %d incidents, want %d", len(items), len(regions))
	}

	for _, region := range regions {
		if _, exists := manager.Get(region, "application"); !exists {
			t.Errorf("missing incident written by process %s", region)
		}
	}
}
