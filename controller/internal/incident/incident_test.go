package incident

import (
	"testing"
	"time"
)

func TestBuildReport(t *testing.T) {
	now := time.Now().UTC()

	observations := []Observation{
		{
			Region: "Mumbai", Component: "application",
			Status: "healthy", Healthy: true,
			ObservedAt: now,
		},
		{
			Region: "Singapore", Component: "database",
			Status: "unavailable", Healthy: false,
			Severity: Critical, Error: "connection refused",
			ObservedAt: now, StatusCode: 503,
		},
	}

	report, err := BuildReport(observations, now)
	if err != nil {
		t.Fatal(err)
	}

	if report.TotalObservations != 2 ||
		report.HealthyObservations != 1 ||
		len(report.Incidents) != 1 {
		t.Fatalf("unexpected report: %+v", report)
	}

	incident := report.Incidents[0]

	if incident.Region != "Singapore" ||
		incident.Severity != Critical {
		t.Fatalf("incorrect incident classification: %+v", incident)
	}

	if !incident.RequiresHumanApproval ||
		incident.ExecutionAllowed ||
		incident.AutomaticFailover {
		t.Fatal("incident collector violated recovery safety rules")
	}

	if len(incident.RecommendedActions) == 0 {
		t.Fatal("expected investigation recommendations")
	}
}

func TestBuildReportRejectsInvalidEvidence(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name        string
		observation Observation
	}{
		{
			name: "missing region",
			observation: Observation{
				Component: "database", Status: "down",
				Severity: Critical, ObservedAt: now,
			},
		},
		{
			name: "missing observation time",
			observation: Observation{
				Region: "Mumbai", Component: "database",
				Status: "down", Severity: Critical,
			},
		},
		{
			name: "missing severity",
			observation: Observation{
				Region: "Mumbai", Component: "database",
				Status: "down", ObservedAt: now,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := BuildReport([]Observation{tt.observation}, now)
			if err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}

func TestBuildReportRejectsMissingGenerationTime(t *testing.T) {
	_, err := BuildReport(nil, time.Time{})
	if err == nil {
		t.Fatal("expected generation time validation error")
	}
}

func TestBuildReportEmptyObservations(t *testing.T) {
	report, err := BuildReport(nil, time.Now())
	if err != nil {
		t.Fatal(err)
	}

	if report.TotalObservations != 0 || len(report.Incidents) != 0 {
		t.Fatalf("expected empty report, got %+v", report)
	}
}
