# Experiment 26: Automated PostgreSQL WAL Archive Retention and Storage Protection

## Objective
Implement safe PostgreSQL WAL archive cleanup based on the recovery requirements of retained physical backups.

## Environment
- PostgreSQL 16
- Primary: Singapore (`10.10.2.1:5432`)
- WAL archive: `/var/backups/atlas/singapore/wal`
- Base backups: `/var/backups/atlas/singapore/base`
- OS: Ubuntu 24.04 inside Colima

## Implementation

### 1. Archive inspection
Inspected WAL archive size, archived segments, retained base backups, and PostgreSQL archiver statistics.

Initial observations:
- WAL archive size: 145 MB
- WAL files: 12
- Archived segments: 12
- Archiver failures: 0

### 2. Recovery-aware cleanup
Used each retained backup's `backup_label` to identify its required starting WAL segment.

The oldest retained backup was `base-20261129-181654`, requiring WAL segment `000000020000000000000008`.

Used PostgreSQL's `pg_archivecleanup`:
- First executed a dry run.
- Confirmed only segment `000000020000000000000007` was eligible for removal.
- Applied cleanup.
- Verified the oldest required segment and all newer WAL files remained.

Archive size decreased from 145 MB to 129 MB.

### 3. Automated retention script
Created `/usr/local/sbin/atlas-wal-retention`.

The script:
- Identifies the oldest retained base backup.
- Verifies that backup using `pg_verifybackup`.
- Reads the required WAL segment from `backup_label`.
- Refuses cleanup if backup metadata or the required WAL segment is missing.
- Supports `--dry-run` and `--apply` modes.
- Uses PostgreSQL's `pg_archivecleanup`.

### 4. Scheduling and failure handling
Created:
- `atlas-wal-retention.service`
- `atlas-wal-retention.timer`

Configured daily execution at 03:00 with persistent timer behavior and randomized delay. The service uses the existing local backup failure handler through systemd `OnFailure`.

## Validation Results

| Validation | Result |
|---|---|
| Backup integrity verification | PASS |
| Required WAL boundary detection | PASS |
| Cleanup dry run | PASS |
| Obsolete WAL removal | PASS |
| Required WAL preservation | PASS |
| Archive size reduction | 145 MB to 129 MB |
| Retention script execution | PASS |
| Systemd service execution | PASS |
| Daily timer enabled and active | PASS |
| Failure handler configuration | PASS |

## Limitations
- WAL and base backups remain on the same Colima VM.
- This is local archive retention, not off-site backup protection.
- Cleanup is based on the oldest retained backup's starting WAL segment; it does not establish a complete recovery-point or point-in-time recovery retention policy.
- No independent storage-capacity alert or external notification service is configured.
- Physical multi-region disaster recovery is not provided by this local lab setup.

## Conclusion
Experiment 26 successfully implemented recovery-aware WAL archive cleanup and scheduled retention. PostgreSQL's required WAL segments are preserved while obsolete archived segments can be removed safely.
