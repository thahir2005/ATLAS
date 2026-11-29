# Experiment 31 — PostgreSQL Replica Lag Remediation Planning

## Objective
Build a controlled remediation planner that converts PostgreSQL replication evidence into actionable recommendations without automatically changing database state or promoting replicas.

## Existing Evidence
The ATLAS PostgreSQL observer provides:
- Replica application name and client address.
- Replication streaming state.
- Sent and replay LSN values.
- Replication lag measured in bytes.

The existing database intelligence layer classifies database health and identifies replication degradation.

## Implementation
Added:
- `controller/internal/intelligence/replication_remediation.go`
- `controller/internal/intelligence/replication_remediation_test.go`

The planner:
1. Accepts a database assessment and configurable warning and critical lag thresholds.
2. Identifies replicas exceeding the thresholds.
3. Marks non-streaming replicas as critical findings.
4. Recommends investigation of PostgreSQL logs, WAL receiver state, network connectivity, replication slots, WAL generation and replay progress.
5. Requests human approval before any restart or reconfiguration.
6. Returns an investigation recommendation when database telemetry is unavailable or insufficient.

## Safety Controls
- `requires_human_approval` is always true.
- `execution_allowed` is always false.
- `automatic_failover` is always false.
- The planner only generates findings and recommendations.
- No PostgreSQL configuration, replication state or database role is modified.

## Validation
The following tests passed:
- Healthy database produces no remediation action.
- Warning-level replication lag is identified.
- Critical replication lag is identified.
- A non-streaming replica is identified as critical.
- Unknown database telemetry requests investigation.
- Invalid lag thresholds are rejected.

Validation commands:
- `go test ./...`
- `go test -race ./...`
- `gofmt` verification
- `git diff --check`

All checks passed.

## Result
The remediation planner successfully translates replication health assessments into structured, human-reviewed recommendations. It does not execute remediation or perform automatic database failover.

## Limitations
- This experiment validates planning logic with unit tests, not a live induced replication backlog.
- Recommendations are advisory and are not an approval or execution workflow.
- The planner does not restart PostgreSQL, alter replication slots, reconfigure replicas or promote a standby.
- The existing regional database topology remains a local lab simulation, not independent physical regions.
