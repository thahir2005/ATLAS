package incident

import (
	"os"
	"path/filepath"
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
