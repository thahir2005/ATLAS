package incident

import (
	"sync"
	"testing"
	"time"
)

func testManagedIncident() Incident {
	return Incident{
		Region: "Mumbai", Component: "application", Severity: Critical,
		Summary: "application unhealthy",
		Evidence: Observation{
			Region: "Mumbai", Component: "application",
			Status: "unhealthy", Severity: Critical,
			ObservedAt: time.Now().UTC(),
		},
		RequiresHumanApproval: true,
		ExecutionAllowed:      false,
		AutomaticFailover:     false,
	}
}

func TestIncidentLifecycleAndDeduplication(t *testing.T) {
	manager := NewManager()
	now := time.Now().UTC()
	incident := testManagedIncident()

	first, created, err := manager.Open(incident, now)
	if err != nil || !created || first.Status != Open {
		t.Fatalf("initial incident open failed: %+v %v", first, err)
	}

	second, created, err := manager.Open(incident, now.Add(time.Second))
	if err != nil || created || second.ID != first.ID {
		t.Fatalf("duplicate incident was not deduplicated: %+v %v", second, err)
	}

	ack, err := manager.Acknowledge("Mumbai", "application", now.Add(2*time.Second))
	if err != nil || ack.Status != Acknowledged || ack.AcknowledgedAt == nil {
		t.Fatalf("acknowledgement failed: %+v %v", ack, err)
	}

	resolved, err := manager.Resolve("Mumbai", "application", "two consecutive healthy checks", now.Add(3*time.Second))
	if err != nil || resolved.Status != Resolved || resolved.ResolvedAt == nil {
		t.Fatalf("resolution failed: %+v %v", resolved, err)
	}

	reopened, created, err := manager.Open(incident, now.Add(4*time.Second))
	if err != nil || !created || reopened.Status != Open {
		t.Fatalf("resolved incident did not permit a new incident: %+v %v", reopened, err)
	}
}

func TestIncidentManagerConcurrentDeduplication(t *testing.T) {
	manager := NewManager()
	incident := testManagedIncident()
	now := time.Now().UTC()

	var wg sync.WaitGroup
	var mu sync.Mutex
	createdCount := 0
	errs := make(chan error, 20)

	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, created, err := manager.Open(incident, now)
			if err != nil {
				errs <- err
				return
			}
			if created {
				mu.Lock()
				createdCount++
				mu.Unlock()
			}
		}()
	}

	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}
	if createdCount != 1 {
		t.Fatalf("expected exactly one incident creation, got %d", createdCount)
	}
}

func TestIncidentManagerRejectsUnsafeIncident(t *testing.T) {
	manager := NewManager()
	incident := testManagedIncident()
	incident.AutomaticFailover = true

	if _, _, err := manager.Open(incident, time.Now()); err == nil {
		t.Fatal("expected unsafe incident to be rejected")
	}
}

func TestIncidentLifecycleRejectsInvalidTransitions(t *testing.T) {
	now := time.Now().UTC()
	manager := NewManager()

	if _, err := manager.Acknowledge("Mumbai", "application", now); err == nil {
		t.Fatal("acknowledgement without an incident must fail")
	}

	if _, err := manager.Resolve("Mumbai", "application", "recovered", now); err == nil {
		t.Fatal("resolution without an incident must fail")
	}

	if _, _, err := manager.Open(testManagedIncident(), now); err != nil {
		t.Fatal(err)
	}

	if _, err := manager.Acknowledge("Mumbai", "application", now.Add(-time.Second)); err == nil {
		t.Fatal("acknowledgement before opening must fail")
	}

	if _, err := manager.Resolve("Mumbai", "application", "recovered", now.Add(-time.Second)); err == nil {
		t.Fatal("resolution before opening must fail")
	}

	if _, err := manager.Resolve("Mumbai", "application", "  ", now.Add(time.Second)); err == nil {
		t.Fatal("empty resolution evidence must fail")
	}

	if _, err := manager.Resolve("Mumbai", "application", "recovered", time.Time{}); err == nil {
		t.Fatal("zero resolution time must fail")
	}
}

func TestIncidentLifecycleRejectsRepeatedTerminalTransitions(t *testing.T) {
	now := time.Now().UTC()
	manager := NewManager()

	if _, _, err := manager.Open(testManagedIncident(), now); err != nil {
		t.Fatal(err)
	}
	if _, err := manager.Resolve("Mumbai", "application", "recovery verified", now.Add(time.Second)); err != nil {
		t.Fatal(err)
	}

	if _, err := manager.Acknowledge("Mumbai", "application", now.Add(2*time.Second)); err == nil {
		t.Fatal("acknowledgement after resolution must fail")
	}
	if _, err := manager.Resolve("Mumbai", "application", "duplicate resolution", now.Add(2*time.Second)); err == nil {
		t.Fatal("duplicate resolution must fail")
	}
}

func TestIncidentLifecycleCannotResolveBeforeAcknowledgement(t *testing.T) {
	now := time.Now().UTC()
	manager := NewManager()

	if _, _, err := manager.Open(testManagedIncident(), now); err != nil {
		t.Fatal(err)
	}
	if _, err := manager.Acknowledge("Mumbai", "application", now.Add(2*time.Second)); err != nil {
		t.Fatal(err)
	}
	if _, err := manager.Resolve("Mumbai", "application", "recovered", now.Add(time.Second)); err == nil {
		t.Fatal("resolution before acknowledgement must fail")
	}
}
