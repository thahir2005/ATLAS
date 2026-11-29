# Experiment 34 — Prometheus Replication Alert Recovery and Resolution Validation

## Objective
Validate the complete lifecycle of the PostgreSQL replication-lag warning alert: normal state, alert firing during replication backlog, and alert resolution after replica recovery.

## Environment
- Primary: Singapore
- Standby under test: Frankfurt
- Unaffected comparison standby: Mumbai
- Monitoring: Prometheus
- Warning threshold: 16 MiB
- Critical threshold: 64 MiB
- Alert pending duration: 30 seconds

## Baseline
Before the experiment:
- Singapore reported 0 bytes of replication lag.
- Frankfurt and Mumbai were streaming.
- No replication-lag alerts were active.

## Failure Simulation
Frankfurt WAL replay was paused using `pg_wal_replay_pause()`.

Two controlled workloads were inserted into the Singapore primary:
- 500 rows with IDs 930001–930500.
- 1,000 rows with IDs 940001–941000 and varied payloads.

The initial workload produced insufficient WAL to cross the warning threshold. The varied workload increased the measured backlog.

Observed replication lag:
- Frankfurt: 34,584,288 bytes (approximately 32.98 MiB).
- Mumbai: 3,837,312 bytes (approximately 3.66 MiB).

Prometheus reported approximately 34,584,344 bytes for the Singapore primary's replication-lag metric.

## Alert Validation
Prometheus reported:
- `AtlasReplicationLagWarning`: FIRING.
- `AtlasReplicationLagCritical`: not firing.

This confirmed warning-level detection without crossing the critical threshold.

## Recovery
Frankfurt WAL replay was resumed using `pg_wal_replay_resume()`.

The observed Frankfurt lag was initially 50,331,744 bytes and then reached 0 bytes. Both Frankfurt and Mumbai returned to streaming state with 0 bytes of lag.

After allowing 40 seconds for Prometheus evaluation:
- Replication-lag metric: 0 bytes.
- Active replication-lag alerts: none.

The warning alert's disappearance from the active-alert API after recovery confirmed the resolved state.

## Cleanup
Deleted only the 1,500 experiment rows from the Singapore primary.

Verified matching test-row counts:
- Singapore: 0
- Mumbai: 0
- Frankfurt: 0

Both replicas remained streaming with 0 bytes of lag.

## Result
**PASS**

The experiment demonstrated the complete observed alert lifecycle:
1. Normal replication with no active alert.
2. Replication backlog exceeding the warning threshold.
3. Prometheus warning alert entering FIRING.
4. WAL replay recovery and replication catch-up.
5. Warning alert disappearing from the active-alert list.

## Limitations
- This validates Prometheus rule evaluation and active-alert resolution, not Alertmanager notification delivery.
- The test uses a local lab environment with all simulated regions hosted within one Colima VM.
- No automatic database promotion or remediation was performed.
- The initial repetitive payload was highly compressible and did not produce sufficient WAL; a varied payload was used to reach the warning threshold.
