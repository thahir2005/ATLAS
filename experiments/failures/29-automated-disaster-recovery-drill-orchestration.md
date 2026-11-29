# Experiment 29: Automated Disaster Recovery Drill Orchestration

## Objective
Automate a repeatable disaster recovery drill that verifies a PostgreSQL backup can be restored independently, validates the restored database, and confirms that the live primary remains healthy.

## Environment
- PostgreSQL 16
- Singapore region: `10.10.2.1:5432`
- Backup location: `/var/backups/atlas/singapore/base`
- Isolated restore port: `5546`
- Isolated restore directory: `/var/lib/postgresql/atlas/dr-drill-*`
- Colima Ubuntu VM with regional network namespaces

## Implementation
Created `/usr/local/sbin/atlas-dr-drill` to:
1. Locate the newest retained base backup.
2. Verify backup integrity using `pg_verifybackup`.
3. Create a separate restore directory and socket.
4. Start an isolated PostgreSQL instance on port 5546.
5. Verify database readiness and query the restored database.
6. Stop the isolated instance and remove its temporary data directory after a successful run.
7. Check that the live Singapore primary remains available.
8. Record drill output under `/var/log/atlas-dr-drill/`.

Added a systemd oneshot service, `atlas-dr-drill.service`, with an `OnFailure` handler using the existing backup failure alert service.

Added `atlas-dr-drill.timer` to schedule the drill every Sunday at 04:00 IST, with persistent scheduling and a short randomized delay.

## Execution Results
The initial automated execution completed successfully:
- `pg_verifybackup`: passed.
- Isolated PostgreSQL startup: successful.
- Isolated database readiness: accepting connections.
- Restored database: `atlasdb`.
- `pg_is_in_recovery`: false.
- Restored `replication_probe` rows: 4.
- Isolated instance: stopped successfully.
- Live Singapore primary: accepting connections.
- Final result: `RESULT: PASS`.

Evidence log:
`/var/log/atlas-dr-drill/drill-20261129-141339.log`

The systemd timer was enabled and verified active:
- Timer: `atlas-dr-drill.timer`
- Schedule: Sunday 04:00 IST
- First scheduled run: 2026-12-06 04:00 IST
- Failure handling: `atlas-backup-failure-alert@` service template

## Conclusion
The automated disaster recovery drill successfully restored and validated a PostgreSQL base backup in an isolated instance without interrupting the live primary. A weekly systemd schedule and failure handler are configured to make restore validation repeatable.

## Limitations
- The drill validates a full base-backup restore; it does not independently test point-in-time recovery in this experiment.
- The regional services and restore environment share one Colima VM and are not independent physical failure domains.
- The weekly timer runs inside the local Colima VM and therefore depends on that VM being available.
