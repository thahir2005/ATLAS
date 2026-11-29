# Experiment 56 — Recovery Gate Alerting

## Objective
Integrate recovery-gate safety states into Prometheus alerting so operators
can identify blocked recovery decisions, gates ready for human review, and
recovery-gate exporter failures.

## Changes
- Corrected newline escaping in recovery-gate metric exposition.
- Added `AtlasRecoveryGateBlocked` for BLOCKED gate states.
- Added `AtlasRecoveryGateReadyForHumanReview` when the gate is ready for
  human review.
- Added `AtlasRecoveryGateExporterScrapeFailed` for exporter scrape failures.
- Preserved the existing six infrastructure alerts.

## Validation
- `go test ./controller/...` passed.
- `promtool check rules` passed with 9 rules.
- `git diff --check` passed.
- Prometheus reloaded successfully and remained active.
- All 9 loaded alert rules reported healthy.
- All 9 alerts were inactive at verification time.
- `up{job="atlas-recovery-gate"}` returned 1.

## Safety and limitations
- A ready alert means READY_FOR_HUMAN_REVIEW, not authorization to execute.
- Automatic failover remains disabled.
- No failure was injected to force a real alert notification in this experiment.
- No recovery-gate samples were exposed during verification because no
  degraded source region required a gate.
- The exporter scrape-failure rule was validated and loaded, but no exporter
  outage was induced.

## Result
Prometheus recovery-gate alert rules were deployed and loaded successfully.
Live alert firing and notification delivery under an actual recovery-gate
transition remain separate validation work.
