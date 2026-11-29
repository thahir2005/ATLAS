package intelligence

import "fmt"

type ReplicaFinding struct {
	ApplicationName string `json:"application_name"`
	ClientAddress   string `json:"client_address"`
	State           string `json:"state"`
	LagBytes        int64  `json:"lag_bytes"`
	Severity        string `json:"severity"`
}

type ReplicationRemediationPlan struct {
	Status                string           `json:"status"`
	PrimaryRegion         string           `json:"primary_region"`
	Findings              []ReplicaFinding `json:"findings"`
	RecommendedActions    []string         `json:"recommended_actions"`
	RequiresHumanApproval bool             `json:"requires_human_approval"`
	ExecutionAllowed      bool             `json:"execution_allowed"`
	AutomaticFailover     bool             `json:"automatic_failover"`
	Reason                string           `json:"reason"`
}

// BuildReplicationRemediationPlan creates recommendations only.
// It never changes PostgreSQL state or performs failover.
func BuildReplicationRemediationPlan(
	assessment DatabaseAssessment,
	warningThreshold int64,
	criticalThreshold int64,
) (ReplicationRemediationPlan, error) {
	if warningThreshold <= 0 || criticalThreshold < warningThreshold {
		return ReplicationRemediationPlan{}, fmt.Errorf("invalid replication lag thresholds")
	}

	plan := ReplicationRemediationPlan{
		Status:                "NO_ACTION",
		PrimaryRegion:         assessment.Region,
		Findings:              []ReplicaFinding{},
		RecommendedActions:    []string{},
		RequiresHumanApproval: true,
		ExecutionAllowed:      false,
		AutomaticFailover:     false,
		Reason:                assessment.Reason,
	}

	if assessment.Status == DatabaseUnknown ||
		assessment.Status == DatabaseUnavailable {
		plan.Status = "INVESTIGATION_REQUIRED"
		plan.RecommendedActions = []string{
			"Restore database telemetry and verify primary connectivity",
			"Inspect PostgreSQL logs and replication health",
		}
		return plan, nil
	}

	if assessment.Status == DatabaseHealthy {
		plan.Reason = "Database replication is healthy"
		return plan, nil
	}

	if assessment.Status != DatabaseReplicationDegraded {
		return ReplicationRemediationPlan{}, fmt.Errorf(
			"unsupported database status: %q", assessment.Status,
		)
	}

	for _, peer := range assessment.ReplicationPeers {
		severity := ""

		switch {
		case peer.State != "streaming":
			severity = "CRITICAL"
		case peer.LagBytes >= criticalThreshold:
			severity = "CRITICAL"
		case peer.LagBytes >= warningThreshold:
			severity = "WARNING"
		default:
			continue
		}

		plan.Findings = append(plan.Findings, ReplicaFinding{
			ApplicationName: peer.ApplicationName,
			ClientAddress:   peer.ClientAddress,
			State:           peer.State,
			LagBytes:        peer.LagBytes,
			Severity:        severity,
		})
	}

	if len(plan.Findings) == 0 {
		plan.Status = "INVESTIGATION_REQUIRED"
		plan.RecommendedActions = []string{
			"Inspect replication topology and database telemetry",
			"Verify replica connectivity and WAL receiver status",
		}
		plan.Reason = "Replication is degraded but no individual peer exceeded the configured thresholds"
		return plan, nil
	}

	plan.Status = "REMEDIATION_RECOMMENDED"
	plan.RecommendedActions = []string{
		"Inspect the affected replica PostgreSQL logs and WAL receiver",
		"Verify network connectivity and replication slot health",
		"Check primary WAL generation rate and replica replay progress",
		"Obtain human approval before any restart or reconfiguration",
	}

	return plan, nil
}
