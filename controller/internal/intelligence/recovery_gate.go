package intelligence

import (
	"fmt"
	"strings"
)

const (
	RecoveryGateBlocked = "BLOCKED"
	RecoveryGateReady   = "READY_FOR_HUMAN_REVIEW"
)

type RecoveryGateInput struct {
	Decision             RecoveryDecision  `json:"decision"`
	TargetRegion         string            `json:"target_region"`
	TargetApplication    ApplicationStatus `json:"target_application_status"`
	TargetNetwork        NetworkStatus     `json:"target_network_status"`
	TargetDatabase       DatabaseStatus    `json:"target_database_status"`
	SourceResourceFenced bool              `json:"source_resource_fenced"`
}

type RecoverySafetyCheck struct {
	Name   string `json:"name"`
	Passed bool   `json:"passed"`
	Reason string `json:"reason"`
}

type RecoveryGateResult struct {
	Status                string                `json:"status"`
	SourceRegion          string                `json:"source_region"`
	TargetRegion          string                `json:"target_region"`
	ReadyForHumanReview   bool                  `json:"ready_for_human_review"`
	HumanApprovalRequired bool                  `json:"human_approval_required"`
	ExecutionAllowed      bool                  `json:"execution_allowed"`
	Checks                []RecoverySafetyCheck `json:"checks"`
	Reason                string                `json:"reason"`
}

// EvaluateRecoveryGate is advisory only. It never authorizes or executes failover.
func EvaluateRecoveryGate(input RecoveryGateInput) RecoveryGateResult {
	checks := []RecoverySafetyCheck{
		{
			Name:   "source_region",
			Passed: strings.TrimSpace(input.Decision.Region) != "",
			Reason: "A source region must be identified",
		},
		{
			Name: "target_region",
			Passed: strings.TrimSpace(input.TargetRegion) != "" &&
				!strings.EqualFold(strings.TrimSpace(input.Decision.Region), strings.TrimSpace(input.TargetRegion)),
			Reason: "A distinct recovery target region is required",
		},
		{
			Name: "actionable_decision",
			Passed: input.Decision.Classification == RegionDegraded ||
				input.Decision.Classification == ApplicationDegraded ||
				input.Decision.Classification == NetworkDegradedResult,
			Reason: "Recovery review requires a known degraded source",
		},
		{
			Name: "advisory_mode",
			Passed: input.Decision.Mode == DecisionModeAdvisory &&
				!input.Decision.AutomaticFailoverAllowed &&
				input.Decision.HumanApprovalRequiredBeforeFailover,
			Reason: "Decision must remain advisory with automatic failover disabled and human approval required",
		},
		{
			Name:   "target_application",
			Passed: input.TargetApplication == ApplicationHealthy,
			Reason: "Target application must be healthy",
		},
		{
			Name:   "target_network",
			Passed: input.TargetNetwork == NetworkHealthy,
			Reason: "Target network must be healthy",
		},
		{
			Name:   "target_database",
			Passed: input.TargetDatabase == DatabaseHealthy,
			Reason: "Target database must be healthy",
		},
		{
			Name:   "source_fencing",
			Passed: input.SourceResourceFenced,
			Reason: "Source resource-side fencing must be confirmed before recovery review",
		},
	}

	failures := make([]string, 0)
	for _, check := range checks {
		if !check.Passed {
			failures = append(failures, check.Name+": "+check.Reason)
		}
	}

	result := RecoveryGateResult{
		Status:                RecoveryGateReady,
		SourceRegion:          input.Decision.Region,
		TargetRegion:          input.TargetRegion,
		ReadyForHumanReview:   true,
		HumanApprovalRequired: true,
		ExecutionAllowed:      false,
		Checks:                checks,
		Reason:                "Safety checks passed; explicit human review is required. No failover execution is permitted.",
	}

	if len(failures) > 0 {
		result.Status = RecoveryGateBlocked
		result.ReadyForHumanReview = false
		result.Reason = fmt.Sprintf("Recovery review blocked: %s", strings.Join(failures, "; "))
	}

	return result
}
