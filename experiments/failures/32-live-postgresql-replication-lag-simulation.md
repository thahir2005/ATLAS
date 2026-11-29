# Experiment 32 — Live PostgreSQL Replication Lag Simulation

## Objective
Validate ATLAS replication lag monitoring and recovery using a controlled WAL replay delay on one PostgreSQL standby.

## Environment
- Primary: Singapore
- Standby: Mumbai
- Standby: Frankfurt
- Monitoring: ATLAS intelligence controller and Prometheus
- Warning threshold: 16 MiB
- Critical threshold: 64 MiB

## Procedure
1. Verified Singapore was primary and Mumbai and Frankfurt were standbys.
2. Confirmed both replication connections were streaming.
3. Paused WAL replay on Frankfurt using `pg_wal_replay_pause()`.
4. Inserted 500 identifiable test records into `replication_probe`, each containing an 8 KB payload.
5. Measured replication lag from the Singapore primary.
6. Queried Prometheus metrics and alert state.
7. Resumed Frankfurt WAL replay using `pg_wal_replay_resume()`.
8. Verified Frankfurt caught up.
9. Confirmed test records replicated to all three databases.
10. Deleted the 500 experiment records from the primary and verified their deletion replicated to both standbys.

## Observed Results

| Measurement | Result |
|---|---|
| Frankfurt lag during test | 16,902,888 bytes initially |
| Later observed Prometheus lag | 16,923,328 bytes |
| Mumbai lag during test | 0 bytes |
| Frankfurt connection state | streaming |
| Warning alert | AtlasReplicationLagWarning: firing |
| Frankfurt lag after resume | 0 bytes reported |
| Frankfurt recovery state | In recovery; replay resumed |
| Test rows before cleanup | 500 on each database |
| Test rows after cleanup | 0 on each database |

## Result
The controlled Frankfurt WAL replay pause produced measurable replication lag. Prometheus detected the breach of the 16 MiB warning threshold and fired `AtlasReplicationLagWarning`.

After WAL replay resumed, Frankfurt caught up with the primary. Mumbai remained streaming and unaffected. All 500 test records were verified on all three databases and subsequently removed.

## Safety
- Only Frankfurt WAL replay was paused.
- The WAL receiver and PostgreSQL instance remained running.
- No database promotion or automatic failover occurred.
- Only experiment-specific rows with IDs 900001 through 900500 were deleted.
- Both replicas returned to streaming operation.

## Limitations
- The three regions are namespaces within one Colima VM, not independent physical regions.
- The test validates warning-level alerting, not the 64 MiB critical threshold under live load.
- A reported lag of zero is an observation at query time, not a guarantee of zero replication delay or zero RPO.
- This experiment validates monitoring and recovery from a controlled replay pause; it does not validate automatic remediation execution.
