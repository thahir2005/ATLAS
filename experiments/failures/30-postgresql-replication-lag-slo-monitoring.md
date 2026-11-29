# Experiment 30: PostgreSQL Replication Lag SLO Monitoring

## Objective
Monitor PostgreSQL streaming replication lag using Prometheus and introduce warning and critical alert thresholds to identify delayed replicas.

## Existing Implementation
The ATLAS database observer reads PostgreSQL replication statistics from `pg_stat_replication` and calculates replica lag using `pg_wal_lsn_diff(sent_lsn, replay_lsn)`.

The intelligence layer calculates maximum observed replica lag in bytes. The metrics endpoint exports:

`atlas_database_replication_lag_bytes`

## Alert Thresholds

| Alert | Threshold | Pending duration | Severity |
|---|---:|---:|---|
| AtlasReplicationLagWarning | Above 16 MiB | 30 seconds | Warning |
| AtlasReplicationLagCritical | Above 64 MiB | 30 seconds | Critical |

Prometheus evaluates the rules every five seconds.

## Implementation
Updated `observability/prometheus/atlas-alerts.yml` with two replication lag alert rules.

Updated the running Prometheus configuration through the existing `scripts/deploy-observability.sh` deployment process.

Added `observability/prometheus/atlas-alerts.test.yml` with automated Prometheus rule tests.

## Validation Results
- Prometheus configuration validation: successful.
- Alert rule validation: 6 rules found.
- Prometheus service: active.
- Grafana service: active.
- Both replication lag rules loaded successfully.
- Both rules reported healthy evaluation with no errors.
- Actual observed Singapore replication lag: 0 bytes.
- Simulated 20,000,000 bytes: warning alert test passed.
- Simulated 70,000,000 bytes: warning and critical alert tests passed.
- `promtool test rules`: SUCCESS.

The threshold tests used synthetic Prometheus test series and did not interrupt PostgreSQL replication or modify live database metrics.

## Conclusion
ATLAS now monitors PostgreSQL replication lag and evaluates warning and critical thresholds through Prometheus. Automated rule tests verify both alert conditions, providing a repeatable validation mechanism.

## Limitations
- Thresholds are initial lab SLO thresholds and require workload-specific tuning before production use.
- The current metric represents maximum observed byte lag on the primary; it is not a time-based replication-delay measurement.
- This experiment validates alert rules using synthetic series, not a real production replication backlog.
- All regional infrastructure runs within one Colima VM and does not represent independent physical failure domains.
