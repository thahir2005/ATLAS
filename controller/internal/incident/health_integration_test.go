package incident

import (
	"testing"
	"time"

	"atlas.local/control-plane/controller/internal/health"
)

func TestHealthFailureCreatesIncidentAndRecoveryIsConfirmed(t *testing.T) {
	tracker, err := health.NewTrackerWithThresholds(3, 2)
	if err != nil {
		t.Fatal(err)
	}

	now := time.Now().UTC()
	checkedAt := func() string {
		return now.Format(time.RFC3339Nano)
	}

	result := func(healthy bool) health.Result {
		now = now.Add(time.Second)
		return health.Result{
			Region:    "Mumbai",
			Healthy:   healthy,
			CheckedAt: checkedAt(),
			StatusCode: func() int {
				if healthy {
					return 200
				}
				return 503
			}(),
			Error: func() string {
				if healthy {
					return ""
				}
				return "service unavailable"
			}(),
		}
	}

	tracker.Observe([]health.Result{result(true)})

	for i := 1; i <= 3; i++ {
		transitions := tracker.Observe([]health.Result{result(false)})

		if i < 3 {
			for _, transition := range transitions {
				if transition.Event == "REGION_STATE_CHANGED" {
					t.Fatalf("incident confirmed too early at failure %d", i)
				}
			}
			continue
		}

		var confirmed *health.Transition
		for j := range transitions {
			if transitions[j].Event == "REGION_STATE_CHANGED" &&
				transitions[j].CurrentStatus == "unhealthy" {
				confirmed = &transitions[j]
			}
		}

		if confirmed == nil {
			t.Fatal("third failure did not confirm unhealthy state")
		}

		observationTime, err := time.Parse(time.RFC3339Nano, confirmed.ObservedAt)
		if err != nil {
			t.Fatal(err)
		}

		report, err := BuildReport([]Observation{{
			Region:     "Mumbai",
			Component:  "application",
			Status:     "unhealthy",
			Healthy:    false,
			Severity:   Critical,
			ObservedAt: observationTime,
			StatusCode: 503,
			Error:      confirmed.Reason,
		}}, now)
		if err != nil {
			t.Fatal(err)
		}

		if len(report.Incidents) != 1 {
			t.Fatalf("expected one incident, got %d", len(report.Incidents))
		}

		got := report.Incidents[0]
		if got.Region != "Mumbai" ||
			!got.RequiresHumanApproval ||
			got.ExecutionAllowed ||
			got.AutomaticFailover {
			t.Fatalf("incident safety or evidence incorrect: %+v", got)
		}
	}

	if tracker.Status("Mumbai") != "unhealthy" {
		t.Fatal("region should be unhealthy after three failures")
	}

	for i := 1; i <= 2; i++ {
		transitions := tracker.Observe([]health.Result{result(true)})
		recovered := false

		for _, transition := range transitions {
			if transition.Event == "REGION_STATE_CHANGED" &&
				transition.CurrentStatus == "healthy" {
				recovered = true
			}
		}

		if i == 1 && recovered {
			t.Fatal("recovery confirmed after only one success")
		}
		if i == 2 && !recovered {
			t.Fatal("recovery not confirmed after two successes")
		}
	}

	if tracker.Status("Mumbai") != "healthy" {
		t.Fatal("region should be healthy after confirmed recovery")
	}
}
