package intelligence

import (
	"fmt"
	"sync"
	"testing"
)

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

func TestRecoveryGateSafetyInvariantsAcrossInputs(t *testing.T) {
	tests := []struct {
		name   string
		modify func(*RecoveryGateInput)
	}{
		{"zero value input", func(in *RecoveryGateInput) {
			*in = RecoveryGateInput{}
		}},
		{"empty source region", func(in *RecoveryGateInput) {
			in.Decision.Region = ""
		}},
		{"whitespace source region", func(in *RecoveryGateInput) {
			in.Decision.Region = "   "
		}},
		{"case insensitive same region", func(in *RecoveryGateInput) {
			in.TargetRegion = "MUMBAI"
		}},
		{"non advisory mode", func(in *RecoveryGateInput) {
			in.Decision.Mode = "AUTOMATIC"
		}},
		{"automatic failover enabled", func(in *RecoveryGateInput) {
			in.Decision.AutomaticFailoverAllowed = true
		}},
		{"approval disabled", func(in *RecoveryGateInput) {
			in.Decision.HumanApprovalRequiredBeforeFailover = false
		}},
		{"source fencing absent", func(in *RecoveryGateInput) {
			in.SourceResourceFenced = false
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := validRecoveryGateInput()
			tt.modify(&input)

			result := EvaluateRecoveryGate(input)

			if result.ExecutionAllowed {
				t.Fatal("execution must always remain disabled")
			}
			if !result.HumanApprovalRequired {
				t.Fatal("human approval must always be required")
			}
			if result.Status == RecoveryGateBlocked && result.ReadyForHumanReview {
				t.Fatal("blocked gate cannot be ready for human review")
			}
			if result.Status == RecoveryGateReady && !result.ReadyForHumanReview {
				t.Fatal("ready gate must be ready for human review")
			}
			if len(result.Checks) != 8 {
				t.Fatalf("expected 8 safety checks, got %d", len(result.Checks))
			}
		})
	}
}

func TestRecoveryGateIndependentFaultInjection(t *testing.T) {
	tests := []struct {
		name   string
		modify func(*RecoveryGateInput)
		check  string
	}{
		{"application failure", func(in *RecoveryGateInput) {
			in.TargetApplication = ApplicationUnhealthy
		}, "target_application"},
		{"network failure", func(in *RecoveryGateInput) {
			in.TargetNetwork = NetworkDegraded
		}, "target_network"},
		{"database failure", func(in *RecoveryGateInput) {
			in.TargetDatabase = DatabaseUnknown
		}, "target_database"},
		{"fencing failure", func(in *RecoveryGateInput) {
			in.SourceResourceFenced = false
		}, "source_fencing"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := validRecoveryGateInput()
			tt.modify(&input)
			result := EvaluateRecoveryGate(input)

			if result.Status != RecoveryGateBlocked {
				t.Fatalf("expected BLOCKED, got %s", result.Status)
			}

			for _, check := range result.Checks {
				if check.Name == tt.check && check.Passed {
					t.Fatalf("expected %s to fail", tt.check)
				}
				if check.Name != tt.check && !check.Passed {
					t.Fatalf("unexpected failure: %s", check.Name)
				}
			}
		})
	}

	t.Run("multiple simultaneous failures", func(t *testing.T) {
		input := validRecoveryGateInput()
		input.TargetApplication = ApplicationUnhealthy
		input.TargetNetwork = NetworkDegraded
		input.TargetDatabase = DatabaseUnknown
		input.SourceResourceFenced = false

		result := EvaluateRecoveryGate(input)
		if result.Status != RecoveryGateBlocked {
			t.Fatalf("expected BLOCKED, got %s", result.Status)
		}

		failures := 0
		for _, check := range result.Checks {
			if !check.Passed {
				failures++
			}
		}
		if failures != 4 {
			t.Fatalf("expected 4 failed checks, got %d", failures)
		}
		if result.ExecutionAllowed || !result.HumanApprovalRequired {
			t.Fatal("recovery safety invariant violated")
		}
	})
}

func FuzzRecoveryGateSafetyInvariants(f *testing.F) {
	f.Add([]byte{1, 1, 1, 1, 1, 1, 1, 1})
	f.Add([]byte{0, 0, 0, 0, 0, 0, 0, 0})
	f.Add([]byte{1, 0, 1, 0, 1, 0, 1, 0})

	f.Fuzz(func(t *testing.T, data []byte) {
		input := validRecoveryGateInput()

		value := func(i int) byte {
			if len(data) == 0 {
				return 0
			}
			return data[i%len(data)]
		}

		input.TargetApplication = ApplicationStatus(value(0))
		input.TargetNetwork = NetworkStatus(value(1))
		input.TargetDatabase = DatabaseStatus(value(2))
		input.SourceResourceFenced = value(3)%2 == 1
		input.Decision.AutomaticFailoverAllowed = value(4)%2 == 1
		input.Decision.HumanApprovalRequiredBeforeFailover = value(5)%2 == 1
		input.Decision.Region = string([]byte{value(6)})
		input.TargetRegion = string([]byte{value(7)})

		result := EvaluateRecoveryGate(input)

		if result.ExecutionAllowed {
			t.Fatal("execution must never be authorized")
		}
		if !result.HumanApprovalRequired {
			t.Fatal("human approval must always be required")
		}
		if result.ReadyForHumanReview != (result.Status == RecoveryGateReady) {
			t.Fatal("status and readiness are inconsistent")
		}
		if result.Status != RecoveryGateReady && result.Status != RecoveryGateBlocked {
			t.Fatalf("unexpected gate status: %s", result.Status)
		}
		if len(result.Checks) != 8 {
			t.Fatalf("expected 8 checks, got %d", len(result.Checks))
		}
	})
}

func TestRecoveryGateConcurrentEvaluation(t *testing.T) {
	input := validRecoveryGateInput()
	const workers = 100

	var wg sync.WaitGroup
	errs := make(chan string, workers)

	for i := 0; i < workers; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			result := EvaluateRecoveryGate(input)

			if result.Status != RecoveryGateReady {
				errs <- "expected READY status"
			}
			if result.ExecutionAllowed {
				errs <- "execution must never be authorized"
			}
			if !result.HumanApprovalRequired {
				errs <- "human approval must always be required"
			}
			if !result.ReadyForHumanReview {
				errs <- "ready-for-review invariant violated"
			}
			if len(result.Checks) != 8 {
				errs <- "expected exactly 8 safety checks"
			}
		}()
	}

	wg.Wait()
	close(errs)

	for err := range errs {
		t.Error(err)
	}
}

func TestRecoveryGateConcurrentIsolation(t *testing.T) {
	const workers = 100

	type testCase struct {
		input    RecoveryGateInput
		expected string
	}

	type testResult struct {
		index  int
		result RecoveryGateResult
	}

	cases := make([]testCase, workers)
	results := make(chan testResult, workers)

	for i := range cases {
		input := validRecoveryGateInput()
		input.Decision.Region = fmt.Sprintf("source-%d", i)
		input.TargetRegion = fmt.Sprintf("target-%d", i)

		expected := RecoveryGateReady
		if i >= workers/2 {
			input.TargetApplication = ApplicationUnhealthy
			expected = RecoveryGateBlocked
		}

		cases[i] = testCase{input: input, expected: expected}
	}

	var wg sync.WaitGroup

	for i, tc := range cases {
		wg.Add(1)

		go func(index int, tc testCase) {
			defer wg.Done()
			results <- testResult{
				index:  index,
				result: EvaluateRecoveryGate(tc.input),
			}
		}(i, tc)
	}

	wg.Wait()
	close(results)

	seen := make([]bool, workers)

	for item := range results {
		i := item.index
		result := item.result
		seen[i] = true

		if result.Status != cases[i].expected {
			t.Errorf("case %d: expected %s, got %s",
				i, cases[i].expected, result.Status)
		}
		if result.SourceRegion != cases[i].input.Decision.Region ||
			result.TargetRegion != cases[i].input.TargetRegion {
			t.Errorf("case %d: evaluation data crossed between inputs", i)
		}
		if result.ExecutionAllowed {
			t.Errorf("case %d: execution must never be authorized", i)
		}
		if !result.HumanApprovalRequired {
			t.Errorf("case %d: human approval is mandatory", i)
		}
		if result.ReadyForHumanReview != (result.Status == RecoveryGateReady) {
			t.Errorf("case %d: readiness/status mismatch", i)
		}
		if len(result.Checks) != 8 {
			t.Errorf("case %d: expected 8 checks, got %d", i, len(result.Checks))
		}
	}

	for i, ok := range seen {
		if !ok {
			t.Errorf("case %d: no result received", i)
		}
	}
}
