# Experiment 25: Automated PostgreSQL Restore Validation

## Objective
Validate that a physical PostgreSQL backup can be restored and opened successfully without modifying the live primary database.

## Environment
- PostgreSQL 16
- Singapore primary: `10.10.2.1:5432`
- Backup source: `/var/backups/atlas/singapore/base/`
- Isolated restore port: `5545`
- Isolated restore socket: `/var/run/postgresql-atlas-restore`

## Procedure
1. Located the latest physical backup.
2. Ran `pg_verifybackup` to verify backup integrity.
3. Copied the backup into a separate restore-validation data directory.
4. Started PostgreSQL using the copied data directory on port 5545.
5. Connected to the restored `atlasdb` database.
6. Checked the recovery state and queried `replication_probe`.
7. Confirmed the original primary remained available.
8. Stopped the isolated PostgreSQL instance cleanly.

## Results

| Validation | Result |
|---|---|
| Source backup integrity verification | PASS |
| Isolated PostgreSQL startup | PASS |
| Restore socket readiness | PASS |
| Database connection | PASS |
| Database name is `atlasdb` | PASS |
| Restored `pg_is_in_recovery()` is false | PASS |
| Restored `replication_probe` rows | 4 |
| Live primary remained available | PASS |
| Isolated instance stopped cleanly | PASS |

## Outcome
The physical backup was successfully restored into an independent data directory and started as a separate PostgreSQL instance. The restored database contained four probe rows. The original Singapore primary continued accepting connections throughout the validation.

## Limitations
- The restore was performed on the same Colima VM, not on independent infrastructure.
- This experiment validates a full physical backup restore, not a fresh point-in-time recovery drill.
- Restore validation was performed manually; scheduled automated restore testing is not yet configured.
- No off-site backup verification was performed.

## Conclusion
Experiment 25 demonstrated that the generated PostgreSQL physical backup is usable for restoration. The isolated restore test succeeded without disrupting the live primary.
