# Experiment 24: Automated PostgreSQL Backup Operations

## Objective
Automate PostgreSQL physical backups, verify backup integrity, enforce base-backup retention, schedule recurring execution, and detect backup job failures.

## Environment
- PostgreSQL 16
- Primary: Singapore (`10.10.2.1:5432`)
- Backup location: `/var/backups/atlas/singapore/`
- Operating system: Ubuntu 24.04 inside the Colima VM
- Scheduler: systemd timer and oneshot service

## Implementation

### 1. Automated physical backup
Created `/usr/local/sbin/atlas-postgres-backup`.

The script:
- Creates timestamped physical backups using `pg_basebackup`.
- Uses a replication account and protected password file.
- Runs `pg_verifybackup` after backup creation.
- Applies restrictive directory permissions.
- Removes base-backup directories older than the configured retention period (7 days).
- Reports the resulting backup size.

### 2. Scheduled execution
Created:
- `atlas-postgres-backup.service`
- `atlas-postgres-backup.timer`

The timer uses a daily 02:00 schedule with persistent execution enabled. The service runs as a oneshot systemd job.

### 3. Failure alerting
Configured the backup service with a systemd `OnFailure` handler.

Created:
- `/usr/local/sbin/atlas-backup-failure-alert`
- `atlas-backup-failure-alert@.service`

The handler records failures in:
- `/var/log/atlas-backup-failures.log`
- The systemd journal through `logger`

A separate synthetic failing systemd unit was used to test the alert path without deliberately breaking the production backup service.

## Validation and Results

| Check | Result |
|---|---|
| Manual backup execution | PASS |
| Scheduled service execution | PASS |
| `pg_verifybackup` integrity verification | PASS |
| Backup directory permissions | PASS |
| Seven-day base-backup retention configured | PASS |
| Daily systemd timer enabled and active | PASS |
| Correct `OnFailure` target configured | PASS |
| Synthetic service failure detected | PASS |
| Failure handler executed successfully | PASS |
| Failure log entry created | PASS |

A successful physical backup of approximately 46 MB was created and verified. The scheduled service also completed successfully with exit status 0.

The synthetic failure test confirmed that systemd invoked the alert handler and recorded the failure.

## Outcome
Automated PostgreSQL backup operations are configured with scheduled execution, post-backup integrity verification, base-backup retention, and local failure logging.

## Limitations
- Backups and WAL archives are stored on the same Colima VM as the database.
- No off-site or independent-region backup copy is configured.
- WAL archive retention and cleanup are not automated by this experiment.
- Failure notifications are local logs and journal entries, not email, PagerDuty, or an external alerting service.
- This local lab setup does not provide independent physical disaster-recovery infrastructure.

## Conclusion
Experiment 24 successfully implemented and tested scheduled PostgreSQL physical backups, integrity verification, retention configuration, and systemd failure handling.
