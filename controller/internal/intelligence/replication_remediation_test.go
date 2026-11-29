package intelligence

import (
	"testing"

	dbobserver "atlas.local/control-plane/controller/internal/database"
)

func TestReplicationRemediationPlan(t *testing.T) {
	tests := []struct {
		name         string
		assessment   DatabaseAssessment
		wantStatus   string
		wantFindings int
	}{
		{
			name: "healthy database",
			assessment: DatabaseAssessment{
				Status: DatabaseHealthy,
			},
			wantStatus: "NO_ACTION",
		},
		{
			name: "warning lag",
			assessment: DatabaseAssessment{
				Region: "Singapore",
				Status: DatabaseReplicationDegraded,
				ReplicationPeers: []dbobserver.ReplicationPeer{
					{ApplicationName: "mumbai", State: "streaming", LagBytes: 20_000_000},
				},
			},
			wantStatus:   "REMEDIATION_RECOMMENDED",
			wantFindings: 1,
		},
		{
			name: "critical lag",
			assessment: DatabaseAssessment{
				Region: "Singapore",
				Status: DatabaseReplicationDegraded,
				ReplicationPeers: []dbobserver.ReplicationPeer{
					{ApplicationName: "frankfurt", State: "streaming", LagBytes: 70_000_000},
				},
			},
			wantStatus:   "REMEDIATION_RECOMMENDED",
			wantFindings: 1,
		},
		{
			name: "disconnected replica",
			assessment: DatabaseAssessment{
				Status: DatabaseReplicationDegraded,
				ReplicationPeers: []dbobserver.ReplicationPeer{
					{ApplicationName: "mumbai", State: "catchup"},
				},
			},
			wantStatus:   "REMEDIATION_RECOMMENDED",
			wantFindings: 1,
		},
		{
			name: "unknown telemetry",
			assessment: DatabaseAssessment{
				Status: DatabaseUnknown,
			},
			wantStatus: "INVESTIGATION_REQUIRED",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			plan, err := BuildReplicationRemediationPlan(tt.assessment, 16<<20, 64<<20)
			if err != nil {
				t.Fatal(err)
			}

			if plan.Status != tt.wantStatus {
				t.Fatalf("expected status %s, got %s", tt.wantStatus, plan.Status)
			}
			if len(plan.Findings) != tt.wantFindings {
				t.Fatalf("expected %d findings, got %d", tt.wantFindings, len(plan.Findings))
			}
			if !plan.RequiresHumanApproval {
				t.Fatal("human approval must always be required")
			}
			if plan.ExecutionAllowed || plan.AutomaticFailover {
				t.Fatal("planner must never execute remediation or failover")
			}
		})
	}
}

func TestReplicationRemediationRejectsInvalidThresholds(t *testing.T) {
	_, err := BuildReplicationRemediationPlan(
		DatabaseAssessment{Status: DatabaseHealthy},
		64<<20,
		16<<20,
	)
	if err == nil {
		t.Fatal("expected invalid threshold error")
	}
}
