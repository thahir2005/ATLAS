package main

import (
	"strings"
	"testing"

	"atlas.local/control-plane/controller/internal/intelligence"
)

func TestApplyRecoveryGatesKeepsUnverifiedFencingBlocked(t *testing.T) {
	regions := []regionReport{
		{
			Assessment: intelligence.RegionAssessment{
				Region:            "mumbai",
				ApplicationStatus: intelligence.ApplicationUnhealthy,
				Network:           intelligence.NetworkEvidence{Status: intelligence.NetworkDegraded},
				Classification:    intelligence.RegionDegraded,
			},
			RecoveryDecision: intelligence.RecoveryDecision{
				Region:                              "mumbai",
				Classification:                      intelligence.RegionDegraded,
				Mode:                                intelligence.DecisionModeAdvisory,
				HumanApprovalRequiredBeforeFailover: true,
			},
			Database: intelligence.DatabaseAssessment{Status: intelligence.DatabaseUnavailable},
		},
		{
			Assessment: intelligence.RegionAssessment{
				Region:            "singapore",
				ApplicationStatus: intelligence.ApplicationHealthy,
				Network:           intelligence.NetworkEvidence{Status: intelligence.NetworkHealthy},
				Classification:    intelligence.Healthy,
			},
			Database: intelligence.DatabaseAssessment{Status: intelligence.DatabaseHealthy},
		},
	}

	applyRecoveryGates(regions)

	gate := regions[0].RecoveryGate
	if gate.Status != intelligence.RecoveryGateBlocked {
		t.Fatalf("expected blocked gate, got %q", gate.Status)
	}
	if gate.TargetRegion != "singapore" {
		t.Fatalf("expected Singapore target, got %q", gate.TargetRegion)
	}
	if gate.ExecutionAllowed || gate.ReadyForHumanReview {
		t.Fatal("unverified source fencing must prevent readiness and execution")
	}

	foundFencingFailure := false
	for _, check := range gate.Checks {
		if check.Name == "source_fencing" && !check.Passed {
			foundFencingFailure = true
		}
	}
	if !foundFencingFailure {
		t.Fatal("expected source fencing check to fail")
	}
}

func TestRecoveryGateMetricsAreExposed(t *testing.T) {
	gate := intelligence.EvaluateRecoveryGate(intelligence.RecoveryGateInput{
		Decision: intelligence.RecoveryDecision{
			Region:                              "mumbai",
			Classification:                      intelligence.RegionDegraded,
			Mode:                                intelligence.DecisionModeAdvisory,
			HumanApprovalRequiredBeforeFailover: true,
		},
		TargetRegion:         "singapore",
		TargetApplication:    intelligence.ApplicationHealthy,
		TargetNetwork:        intelligence.NetworkHealthy,
		TargetDatabase:       intelligence.DatabaseHealthy,
		SourceResourceFenced: false,
	})

	handler := &metricsHandler{}
	handler.Update(report{
		Regions: []regionReport{{
			Assessment:   intelligence.RegionAssessment{Region: "mumbai"},
			RecoveryGate: gate,
		}},
	})

	var response strings.Builder
	handler.mu.RLock()
	response.WriteString(handler.body)
	handler.mu.RUnlock()

	for _, expected := range []string{
		"atlas_recovery_gate_ready{region=\"mumbai\",target=\"singapore\"} 0",
		"atlas_recovery_gate_info{region=\"mumbai\",target=\"singapore\",status=\"BLOCKED\"} 1",
		"atlas_recovery_gate_check_passed",
		"check=\"source_fencing\"} 0",
	} {
		if !strings.Contains(response.String(), expected) {
			t.Errorf("metrics output missing %q", expected)
		}
	}
}

func TestRecoveryGateLifecycleBlockedToHumanReview(t *testing.T) {
	input := intelligence.RecoveryGateInput{
		Decision: intelligence.RecoveryDecision{
			Region:                              "mumbai",
			Classification:                      intelligence.RegionDegraded,
			Mode:                                intelligence.DecisionModeAdvisory,
			AutomaticFailoverAllowed:            false,
			HumanApprovalRequiredBeforeFailover: true,
		},
		TargetRegion:      "singapore",
		TargetApplication: intelligence.ApplicationHealthy,
		TargetNetwork:     intelligence.NetworkHealthy,
		TargetDatabase:    intelligence.DatabaseHealthy,
	}

	handler := &metricsHandler{}

	assertLifecycleState := func(name string, fenced bool, wantStatus, wantReady string) {
		t.Helper()
		input.SourceResourceFenced = fenced
		gate := intelligence.EvaluateRecoveryGate(input)

		if gate.Status != wantStatus {
			t.Fatalf("%s: expected %s, got %s", name, wantStatus, gate.Status)
		}
		if gate.ExecutionAllowed {
			t.Fatalf("%s: execution must remain disabled", name)
		}
		if !gate.HumanApprovalRequired {
			t.Fatalf("%s: human approval must remain required", name)
		}

		handler.Update(report{Regions: []regionReport{{
			Assessment:   intelligence.RegionAssessment{Region: "mumbai"},
			RecoveryGate: gate,
		}}})

		handler.mu.RLock()
		metrics := handler.body
		handler.mu.RUnlock()

		if !strings.Contains(metrics, "atlas_recovery_gate_ready{region=\"mumbai\",target=\"singapore\"} "+wantReady) {
			t.Fatalf("%s: readiness metric mismatch", name)
		}
		if !strings.Contains(metrics, "status=\""+wantStatus+"\"} 1") {
			t.Fatalf("%s: status metric missing", name)
		}
	}

	assertLifecycleState("initially blocked", false, intelligence.RecoveryGateBlocked, "0")
	assertLifecycleState("fencing confirmed", true, intelligence.RecoveryGateReady, "1")
}
