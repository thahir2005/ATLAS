# Experiment 28: Automated Backup Recovery Readiness Monitoring

## Objective
Build an automated recovery-readiness checker that validates PostgreSQL backup integrity, required WAL availability, archiver health, and disk capacity.

## Environment
- PostgreSQL 16
- Singapore primary: `10.10.2.1:5432`
- Base backups: `/var/backups/atlas/singapore/base`
- WAL archive: `/var/backups/atlas/singapore/wal`
- Ubuntu 24.04 inside Colima

## Implementation

Created `/usr/local/sbin/atlas-recovery-readiness`.

The checker validates:

1. Latest physical backup integrity using `pg_verifybackup`.
2. Presence of the WAL segment required by the latest retained backup.
3. PostgreSQL WAL archiver statistics and availability.
4. Root filesystem utilization, requiring usage below 85%.

The checker produces either:
- `RECOVERY READY`
- `RECOVERY NOT READY`

Each execution records its result in `/var/log/atlas-recovery-readiness.log` and returns a non-zero exit status when a required check fails.

### Scheduling and failure handling

Created:
- `atlas-recovery-readiness.service`
- `atlas-recovery-readiness.timer`

The systemd timer runs the check every 15 minutes. The service uses the existing systemd backup failure handler through `OnFailure`.

## Validation Results

| Validation | Result |
|---|---|
| Latest backup integrity | PASS |
| Required WAL segment availability | PASS |
| WAL archiver query | PASS |
| WAL archiver failures | 0 |
| Disk utilization | 33% |
| Recovery readiness result | READY |
| Systemd service execution | PASS |
| 15-minute timer | ACTIVE |
| Failure handler configuration | PASS |

The observed WAL statistics were 12 archived segments and zero failures. The latest backup's required WAL segment was present.

## Outcome
Automated recovery-readiness validation is configured and scheduled. The checker successfully reported `RECOVERY READY`.

## Limitations
- This checks backup and WAL prerequisites but does not perform a restore during each monitoring cycle.
- It does not guarantee a specific recovery point objective or recovery time objective.
- Backup and WAL storage remain on the same Colima VM.
- Alerts are local logs and systemd journal events, not external notifications.
- The disk threshold is currently a fixed 85% limit.

## Conclusion
Experiment 28 successfully implemented recurring PostgreSQL recovery-readiness checks covering backup integrity, WAL availability, archiver health, and storage capacity.
