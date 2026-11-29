# Experiment 23: PostgreSQL Backup, Restore and Point-in-Time Recovery

**Date:** 29 November 2026  
**Status:** PASSED

## 1. Objective

Implement PostgreSQL physical backups, continuous WAL archiving and point-in-time recovery (PITR), and verify recovery without disturbing the live primary or replicas.

## 2. Environment

- PostgreSQL: 16.15
- Primary: Singapore (`10.10.2.1`)
- Replicas: Mumbai and Frankfurt
- Database: `atlasdb`
- Backup directory: `/var/backups/atlas/singapore/base`
- WAL archive: `/var/backups/atlas/singapore/wal`

## 3. WAL Archiving Configuration

Enabled WAL archiving on the Singapore primary:

- `archive_mode = on`
- `archive_timeout = 60s`
- Archive command copies completed WAL segments into the dedicated archive directory.

A narrowly scoped replication HBA rule was added for the local backup connection. PostgreSQL configuration was reloaded.

The primary required a restart to activate archive mode. The first restart attempt was made outside its network namespace and failed to bind to `10.10.2.1`. PostgreSQL was subsequently started successfully inside the Singapore namespace.

Both replicas reconnected and resumed streaming.

## 4. Physical Base Backup

Created a physical backup using pg_basebackup with streamed WAL.

Backup directory:

`/var/backups/atlas/singapore/base/base-20261129-181654`

Results:
- Backup size: 46 MB
- PostgreSQL version marker: 16
- Backup label: present
- `pg_verifybackup`: successfully verified

## 5. WAL Archive Verification

| Metric | Result |
|---|---:|
| Archived WAL segments | 5 |
| Archive failures | 0 |
| WAL archive size | 65 MB |

## 6. Point-in-Time Recovery Test

Created a test table named `pitr_experiment`.

Inserted two records:
- `BEFORE_RECOVERY_TARGET`
- `AFTER_RECOVERY_TARGET`

Selected recovery timestamp:

`2026-11-29 12:47:34.138396+00 UTC`

Copied the base backup into a separate recovery directory:

`/var/lib/postgresql/atlas/pitr-restore`

Configured:
- `restore_command` to retrieve archived WAL files.
- `recovery_target_time` to the selected timestamp.
- `recovery_target_action = pause`.
- `recovery.signal` to initiate recovery.

Started the restored instance separately on port 5544 using its own Unix socket directory.

## 7. PITR Verification

| Check | Result |
|---|---|
| Recovery instance started | PASS |
| `pg_is_in_recovery()` | true |
| WAL replay | PASS |
| Before-target record | Present |
| After-target record | Absent |
| Recovery paused at target | PASS |

PostgreSQL logs confirmed that recovery stopped before the transaction committed at `2026-11-29 12:18:29.002399+05:30`, after the selected target.

This demonstrated recovery to the requested point in time.

## 8. Live Infrastructure Verification

After the test, the isolated recovery instance was stopped cleanly.

The original Singapore primary remained operational:
- `pg_is_in_recovery() = false`
- Frankfurt replica: streaming
- Mumbai replica: streaming
- WAL archive failures: 0

The live primary and replicas were not overwritten by the recovery test.

## 9. Limitations

- Backup and WAL archive are stored on the same Colima VM, so they do not protect against loss of the host or its disk.
- The simulated regions share one physical machine.
- WAL archival is not an off-host disaster-recovery solution.
- Backup retention, encryption, off-site replication and automated backup monitoring require additional implementation.
- The experiment validates PITR on an isolated recovery copy, not a production failover procedure.

## 10. Conclusion

ATLAS successfully demonstrated PostgreSQL physical backup, WAL archiving, backup integrity verification and point-in-time recovery.

The restored database contained the transaction committed before the recovery target and excluded the transaction committed afterward. The live Singapore primary and both replicas remained healthy.
