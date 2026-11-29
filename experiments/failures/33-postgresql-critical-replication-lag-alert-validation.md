# Experiment 33 — PostgreSQL Critical Replication Lag Alert Validation

## Objective
Validate Prometheus warning and critical PostgreSQL replication lag alerts using a controlled WAL replay pause on Frankfurt standby.

## Thresholds
- Warning: 16 MiB (16,777,216 bytes)
- Critical: 64 MiB (67,108,864 bytes)

## Procedure
1. Verified Singapore primary and both streaming standbys.
2. Paused WAL replay on Frankfurt.
3. Generated 3,000 initial test rows.
4. Generated another 2,500 rows with varied payloads to produce sufficient WAL.
5. Queried live replication lag on Singapore.
6. Queried Prometheus metrics and alert states.
7. Resumed Frankfurt WAL replay.
8. Waited for Frankfurt to catch up.
9. Deleted experiment rows and verified cleanup on all regions.

## Results

| Measurement | Result |
|---|---:|
| Frankfurt peak observed lag | 106,552,880 bytes |
| Frankfurt peak lag in MiB | 101.62 MiB |
| Mumbai lag during test | 0 bytes |
| Warning alert | FIRING |
| Critical alert | FIRING |
| Frankfurt lag after recovery | 0 bytes reported |
| Experiment rows inserted | 5,500 |
| Experiment rows remaining | 0 on all regions |

Prometheus confirmed:
- `AtlasReplicationLagWarning`: firing
- `AtlasReplicationLagCritical`: firing

Frankfurt WAL replay resumed successfully. Both replicas returned to streaming state, and all experiment records were removed.

## Safety
- Only Frankfurt WAL replay was paused.
- PostgreSQL and its WAL receiver remained running.
- No database promotion or automatic failover occurred.
- Only experiment-specific IDs were deleted.
- Mumbai remained unaffected.

## Limitations
- The three regions are namespaces inside one Colima VM, not independent physical regions.
- This validates alert firing at both thresholds, not a full alert-resolution lifecycle in Prometheus.
- Zero reported lag is a point-in-time observation, not a zero-RPO guarantee.
- No automated remediation was executed.
