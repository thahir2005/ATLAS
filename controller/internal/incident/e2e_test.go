package incident

import (
	"path/filepath"
	"testing"
	"time"

	"atlas.local/control-plane/controller/internal/health"
)

func TestPersistentIncidentEndToEndLifecycle(t *testing.T) {
	path := filepath.Join(t.TempDir(), "incidents.json")
	manager, err := NewPersistentManager(path)
	if err != nil {
		t.Fatal(err)
	}

	tracker, err := health.NewTrackerWithThresholds(3, 2)
	if err != nil {
		t.Fatal(err)
	}

	now := time.Now().UTC()
	next := func() time.Time {
		now = now.Add(time.Second)
		return now
	}

	result := func(healthy bool) health.Result {
		status := 503
		message := "service unavailable"
		if healthy {
			status = 200
			message = ""
		}
		return health.Result{
			Region: "Mumbai", Healthy: healthy,
			CheckedAt:  next().Format(time.RFC3339Nano),
			StatusCode: status, Error: message,
		}
	}

	tracker.Observe([]health.Result{result(true)})

	var created bool
	for i := 0; i < 3; i++ {
		transitions := tracker.Observe([]health.Result{result(false)})
		for _, transition := range transitions {
			if transition.Event == "REGION_STATE_CHANGED" &&
				transition.CurrentStatus == "unhealthy" {
				observedAt, err := time.Parse(time.RFC3339Nano, transition.ObservedAt)
				if err != nil {
					t.Fatal(err)
				}

				report, err := BuildReport([]Observation{{
					Region: "Mumbai", Component: "application",
					Status: "unhealthy", Severity: Critical,
					ObservedAt: observedAt, StatusCode: 503,
					Error: transition.Reason,
				}}, next())
				if err != nil {
					t.Fatal(err)
				}
				if len(report.Incidents) != 1 {
					t.Fatalf("expected one incident, got %d", len(report.Incidents))
				}

				_, created, err = manager.Open(report.Incidents[0], next())
				if err != nil {
					t.Fatal(err)
				}
			}
		}
	}

	if !created {
		t.Fatal("confirmed health failure did not create an incident")
	}

	manager, err = NewPersistentManager(path)
	if err != nil {
		t.Fatal(err)
	}
	item, exists := manager.Get("Mumbai", "application")
	if !exists || item.Status != Open {
		t.Fatalf("opened incident not restored: %+v", item)
	}

	acknowledged, err := manager.Acknowledge("Mumbai", "application", next())
	if err != nil || acknowledged.Status != Acknowledged {
		t.Fatalf("human acknowledgement failed: %+v %v", acknowledged, err)
	}

	manager, err = NewPersistentManager(path)
	if err != nil {
		t.Fatal(err)
	}
	item, exists = manager.Get("Mumbai", "application")
	if !exists || item.Status != Acknowledged {
		t.Fatalf("acknowledged incident not restored: %+v", item)
	}

	var recoveryConfirmed bool
	for i := 0; i < 2; i++ {
		transitions := tracker.Observe([]health.Result{result(true)})
		for _, transition := range transitions {
			if transition.Event == "REGION_STATE_CHANGED" &&
				transition.CurrentStatus == "healthy" {
				recoveryConfirmed = true
			}
		}
	}

	if !recoveryConfirmed {
		t.Fatal("health tracker did not confirm recovery")
	}

	resolved, err := manager.Resolve(
		"Mumbai", "application",
		"health monitor confirmed recovery after consecutive successful checks",
		next(),
	)
	if err != nil || resolved.Status != Resolved {
		t.Fatalf("incident resolution failed: %+v %v", resolved, err)
	}

	manager, err = NewPersistentManager(path)
	if err != nil {
		t.Fatal(err)
	}
	item, exists = manager.Get("Mumbai", "application")
	if !exists || item.Status != Resolved ||
		item.ResolvedAt == nil || item.ResolutionEvidence == "" {
		t.Fatalf("final resolved state not restored: %+v", item)
	}

	if item.Incident.ExecutionAllowed || item.Incident.AutomaticFailover ||
		!item.Incident.RequiresHumanApproval {
		t.Fatal("incident recovery safety policy was violated")
	}
}
