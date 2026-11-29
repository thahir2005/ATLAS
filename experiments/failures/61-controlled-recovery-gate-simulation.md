# Experiment 61 — Controlled Recovery Gate Simulation

## Objective
Validate a simulated BLOCKED recovery gate through Prometheus,
Alertmanager, webhook, and Grafana dashboard queries.

## Simulation
- Source: Mumbai
- Target: Singapore
- Recovery status: BLOCKED
- Readiness: 0
- Eight safety checks exposed.
- Seven checks passed.
- Source fencing failed (0).

## Monitoring Results
- Isolated exporter: reachable.
- Prometheus scrape target: UP.
- BLOCKED metric: value 1.
- AtlasRecoveryGateBlocked: firing.
- Alertmanager: alert received and active.
- Webhook: firing notification received.
- Grafana recovery panels: queries verified.
- Grafana health: OK.
- Go recovery-gate tests: passed.

## Cleanup
- Original Prometheus configuration restored.
- Temporary scrape target removed.
- Temporary exporter stopped.
- Original exporter remained reachable.
- Prometheus remained healthy.

## Limitation
Only the firing webhook notification was verified.
A resolved webhook notification was not observed.

## Safety
No regional service was stopped.
No database promotion or failover occurred.
Automatic failover remains disabled.
Human approval remains mandatory.

## Conclusion
The controlled BLOCKED-state metrics and Prometheus alert
pipeline were successfully validated.
