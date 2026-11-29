package intelligence

import "testing"

func validRecoveryGateInput() RecoveryGateInput {
	return RecoveryGateInput{
		Decision: RecoveryDecision{
			Region:                              "mumbai",
			Classification:                      RegionDegraded,
			Action:                              ActionInvestigateBoth,
			Mode:                                DecisionModeAdvisory,
			AutomaticFailoverAllowed:            false,
			HumanApprovalRequiredBeforeFailover: true,
		},
		TargetRegion:         "singapore",
		TargetApplication:    ApplicationHealthy,
		TargetNetwork:        NetworkHealthy,
		TargetDatabase:       DatabaseHealthy,
		SourceResourceFenced: true,
	}
}

func TestEvaluateRecoveryGate(t *testing.T) {
	tests := []struct {
		name   string
		modify func(*RecoveryGateInput)
		status string
	}{
		{
			name:   "all checks pass but execution remains disabled",
			status: RecoveryGateReady,
		},
		{
			name: "unhealthy target application",
			modify: func(in *RecoveryGateInput) {
				in.TargetApplication = ApplicationUnhealthy
			},
			status: RecoveryGateBlocked,
		},
		{
			name: "degraded target network",
			modify: func(in *RecoveryGateInput) {
				in.TargetNetwork = NetworkDegraded
			},
			status: RecoveryGateBlocked,
		},
		{
			name: "unknown target database",
			modify: func(in *RecoveryGateInput) {
				in.TargetDatabase = DatabaseUnknown
			},
			status: RecoveryGateBlocked,
		},
		{
			name: "source not resource fenced",
			modify: func(in *RecoveryGateInput) {
				in.SourceResourceFenced = false
			},
			status: RecoveryGateBlocked,
		},
		{
			name: "same source and target",
			modify: func(in *RecoveryGateInput) {
				in.TargetRegion = "mumbai"
			},
			status: RecoveryGateBlocked,
		},
		{
			name: "healthy source",
			modify: func(in *RecoveryGateInput) {
				in.Decision.Classification = Healthy
			},
			status: RecoveryGateBlocked,
		},
		{
			name: "automatic failover accidentally enabled",
			modify: func(in *RecoveryGateInput) {
				in.Decision.AutomaticFailoverAllowed = true
			},
			status: RecoveryGateBlocked,
		},
		{
			name: "human approval requirement removed",
			modify: func(in *RecoveryGateInput) {
				in.Decision.HumanApprovalRequiredBeforeFailover = false
			},
			status: RecoveryGateBlocked,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := validRecoveryGateInput()
			if tt.modify != nil {
				tt.modify(&input)
			}

			result := EvaluateRecoveryGate(input)

			if result.Status != tt.status {
				t.Fatalf("expected status %s, got %s: %s", tt.status, result.Status, result.Reason)
			}
			if result.ExecutionAllowed {
				t.Fatal("recovery gate must never authorize execution")
			}
			if !result.HumanApprovalRequired {
				t.Fatal("human approval must always be required")
			}
			if result.ReadyForHumanReview != (tt.status == RecoveryGateReady) {
				t.Fatal("unexpected human-review readiness")
			}
		})
	}
}
