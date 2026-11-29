# Experiment 53 — Live Recovery Gate Observability

**Date:** 2026-11-30
**Status:** PASS — live endpoint validation

## Objective
Validate the Experiment 52 recovery-gate metrics integration using the updated Linux ARM64 atlas-intel binary without disrupting existing regional services.

## Execution
- Built the updated atlas-intel binary for Linux ARM64.
- Installed it separately as `/opt/atlas/bin/atlas-intel-exp52`.
- Started an isolated exporter in the existing Mumbai network namespace on port 9091.
- Preserved the original exporter on port 9090.

## Observations
- Updated exporter process remained running.
- Metrics endpoint on port 9091 responded successfully.
- Endpoint was reachable through the monitoring network address `172.30.90.2:9091`.
- Application health checks reported all three regions healthy.
- All six observed BGP peer sessions were Established.
- Recovery decisions reported GATHER_TELEMETRY because database DSNs were not configured in the isolated test process.
- No recovery-gate samples were emitted because no region was classified as degraded.

## Limitations
- Port 9091 was not added to Prometheus scrape configuration; reachability was validated directly.
- No failure was injected to manufacture a recovery-gate result.
- This experiment did not validate a live degraded-region gate transition.
- The original exporter and regional services were not restarted.

## Conclusion
The updated exporter was built, launched independently, and reached over the monitoring network. The healthy regional state produced no recovery-gate samples, as expected. Prometheus scrape integration and live degraded-state validation remain future work.
