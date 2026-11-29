# Experiment 62 — Recovery Gate Readiness Transition

## Objective
Validate the recovery gate's simulated transition from BLOCKED to
READY_FOR_HUMAN_REVIEW and verify the Prometheus and Alertmanager alert path.

## Test setup
- Used an isolated synthetic exporter on port 9092.
- Added a temporary Prometheus scrape job named
  `atlas-exp62-simulation`.
- Simulated the source region as Mumbai and the recovery target as Singapore.
- Kept the existing regional services and original exporter running.

## BLOCKED state
- `atlas_recovery_gate_ready`: 0
- `atlas_recovery_gate_info` status: BLOCKED
- `source_fencing` check: 0
- The remaining seven recovery checks: 1

## READY_FOR_HUMAN_REVIEW state
Changed the simulator state to READY_FOR_HUMAN_REVIEW.

Verified:
- `atlas_recovery_gate_ready`: 1
- `atlas_recovery_gate_info` status: READY_FOR_HUMAN_REVIEW
- All eight recovery checks: 1
- Prometheus alert `AtlasRecoveryGateReadyForHumanReview`: firing
- Alertmanager received the readiness alert as active.

The source_fencing value of 1 was a synthetic test signal only. It does
not demonstrate that a real source resource was fenced or independently
verified.

## Safety and test results
- Recovery-gate Go tests passed:
  - `controller/internal/intelligence`
  - `controller/cmd/atlas-intel`
- The recovery gate remains advisory.
- Human approval remains mandatory.
- Execution remains disabled; no automatic failover was performed.
- No regional services were stopped.

## Cleanup
- Restored `/etc/prometheus/prometheus.yml` from the Experiment 62 backup.
- Prometheus configuration validation succeeded.
- Prometheus reloaded and reported healthy.
- Removed the temporary scrape job.
- Stopped only the Experiment 62 synthetic exporter.
- Confirmed port 9092 was no longer listening.
- Confirmed the original exporter on port 9091 remained reachable.

## Result
PASS — The simulated BLOCKED to READY_FOR_HUMAN_REVIEW transition,
readiness alert propagation, Go tests, and cleanup were verified.

This experiment validates the monitoring and advisory recovery-gate
workflow using synthetic state. It does not validate physical
multi-region failover or real resource fencing.
