# Experiment 51 — Safe Recovery Orchestration Gate

**Date:** 2026-11-30
**Status:** PASS — implementation and automated tests
**Package:** controller/internal/intelligence

## Objective

Introduce a safety gate between ATLAS recovery intelligence and any future recovery workflow. The gate evaluates whether a proposed recovery is suitable for human review without executing or authorizing failover.

## Implementation

Added:
- `recovery_gate.go`
- `recovery_gate_test.go`

The gate evaluates eight conditions:

1. Source region is identified.
2. Target region is identified and differs from the source.
3. Source has a known degraded classification.
4. Recovery decision remains advisory, automatic failover is disabled, and human approval is required.
5. Target application is healthy.
6. Target network is healthy.
7. Target database is healthy.
8. Source resource-side fencing is confirmed by the caller.

The result is either:
- `BLOCKED`
- `READY_FOR_HUMAN_REVIEW`

Even when every check passes:
- `ExecutionAllowed` remains false.
- Human approval remains required.
- No failover or infrastructure mutation is performed.

## Tests

Automated tests cover:
- All checks passing.
- Unhealthy target application.
- Degraded target network.
- Unknown target database.
- Missing source fencing confirmation.
- Source and target being identical.
- Healthy source classification.
- Automatic failover accidentally enabled.
- Human approval requirement removed.

## Validation

- `go test ./...` — PASS
- `go test -race ./...` — PASS
- `go vet ./...` — PASS
- `gofmt` — PASS
- `git diff --check` — PASS

## Safety boundaries and limitations

This is a pure decision gate. It does not perform fencing, verify fencing against an external resource, authenticate an approver, or execute recovery. `SourceResourceFenced` is caller-supplied evidence and must be independently verified by a future orchestration layer.

A READY result means only that the supplied evidence passed the gate and the proposal may be presented for human review. It is not authorization to fail over.

The gate is not yet wired into the live controller or connected to a recovery executor. No running infrastructure was changed.

## Conclusion

The recovery safety gate and its tests passed. ATLAS now has a separately testable safety boundary for future human-reviewed recovery orchestration, while automatic failover remains disabled.
