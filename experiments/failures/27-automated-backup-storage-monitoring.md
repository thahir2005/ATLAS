# Experiment 27: Automated Backup Storage Monitoring and Disk-Space Alerts

## Objective
Monitor filesystem capacity used by ATLAS backups and WAL archives, detect storage pressure, and generate local alerts before disk exhaustion.

## Initial Observations
- Root filesystem capacity: 19 GB
- Initial usage: 33%
- Available space: approximately 13 GB
- Base backup storage: 138 MB
- WAL archive storage: 129 MB
- Total ATLAS backup storage: approximately 266 MB
- Retained base backups: 3

## Implementation

Created `/usr/local/sbin/atlas-storage-monitor`.

The monitoring script:
- Checks root filesystem utilization using `df`.
- Measures ATLAS backup storage using `du`.
- Uses a 75% warning threshold.
- Uses an 85% critical threshold.
- Tracks the previous alert state to avoid repeated alerts while the state remains unchanged.
- Writes state-change alerts to `/var/log/atlas-storage-alerts.log`.
- Sends messages to the systemd journal through `logger`.

Created:
- `atlas-storage-monitor.service`
- `atlas-storage-monitor.timer`

The systemd timer runs the storage check every five minutes.

## Validation Results

| Validation | Result |
|---|---|
| Initial filesystem usage inspection | PASS |
| Backup storage measurement | PASS |
| Normal storage state detection | PASS |
| Critical alert simulation | PASS |
| Local alert log creation | PASS |
| State restoration to actual usage | PASS |
| Five-minute systemd timer | PASS |
| Timer active verification | PASS |

The initial filesystem utilization was 33%, below both alert thresholds.

A synthetic critical state was used to verify the alert path. The actual state was subsequently restored to OK.

## Limitations
- Alerts are local log and journal entries, not external notifications.
- Monitoring currently checks the root filesystem only.
- The critical simulation validates alert logic, not an actual disk-full condition.
- No automatic cleanup or database shutdown is performed when thresholds are crossed.
- Backup storage remains on the same Colima VM.

## Conclusion
Experiment 27 successfully implemented automated storage capacity monitoring with warning and critical thresholds, state-change alert logging, and recurring systemd execution.
