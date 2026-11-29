# Experiment 54 — Prometheus Recovery Gate Scrape Integration

**Date:** 2026-11-30
**Status:** PASS — live scrape integration

## Objective
Integrate the updated atlas-intel recovery-gate exporter into Prometheus as a separate scrape target without replacing the existing controller exporter.

## Configuration
Added a separate scrape job to `observability/prometheus/prometheus.yml`:

- Job: `atlas-recovery-gate`
- Target: `172.30.90.2:9091`
- Existing `atlas-controller` target on port 9090 preserved.

Deployed the configuration to `/etc/prometheus/prometheus.yml` after creating a backup.

## Validation
- `promtool check config` — PASS
- All six existing alert rules validated — PASS
- Prometheus systemd reload — PASS
- Prometheus service remained active — PASS
- Existing `atlas-controller` target — UP
- New `atlas-recovery-gate` target — UP
- Prometheus query `up{job="atlas-recovery-gate"}` returned 1 — PASS
- `atlas_recovery_decision_info` successfully ingested from the new target — PASS

## Limitations
- The isolated exporter has no PostgreSQL DSN environment variables, so its database status is UNKNOWN.
- No recovery-gate samples were emitted because all three regions were healthy.
- No failure was injected to manufacture a gate transition.
- The original exporter and regional services were not restarted.

## Conclusion
Prometheus successfully scrapes the updated recovery-gate exporter through a separate job. Existing monitoring remains intact, and the new target is UP. Live degraded-region gate metric validation remains future work.
