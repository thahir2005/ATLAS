# Experiment 63 — Recovery Gate Safety Invariants

## Objective
Strengthen automated tests proving that recovery-gate decisions never
authorize failover execution and always require human approval.

## Changes
Extended `recovery_gate_test.go` with safety-invariant cases covering:
- Zero-value input
- Empty and whitespace source region
- Case-insensitive identical source and target regions
- Non-advisory decision mode
- Automatic failover enabled
- Human approval disabled
- Missing source-fencing confirmation

Every case verifies:
- ExecutionAllowed remains false.
- HumanApprovalRequired remains true.
- BLOCKED and READY_FOR_HUMAN_REVIEW readiness flags remain consistent.
- Exactly eight safety checks are returned.

## Validation
- `go test ./controller/internal/intelligence/...` — PASS
- `go test ./controller/...` — PASS
- `git diff --check` — PASS

## Safety boundary
These are unit tests of the advisory recovery-gate logic. They do not
prove real resource-side fencing, physical multi-region resilience,
or actual failover behavior. No failover was executed.

## Result
PASS — Recovery-gate safety invariants are covered by automated tests.
