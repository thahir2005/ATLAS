# Experiment 35 — Prometheus Alertmanager Integration

## Objective
Integrate Prometheus with Alertmanager and verify alert delivery.

## Implementation
- Installed Prometheus Alertmanager v0.28.1 on the Colima VM.
- Created a dedicated systemd service.
- Configured Alertmanager on 127.0.0.1:9093.
- Configured Prometheus to discover Alertmanager.
- Added a temporary test alert rule for delivery validation.

## Validation
- Alertmanager configuration validation: PASS.
- Prometheus configuration validation: PASS.
- Prometheus registered Alertmanager successfully.
- Temporary test alert entered FIRING state.
- Alertmanager received the test alert.
- Alertmanager API group endpoint showed the active test alert.
- Prometheus notification errors: 0.
- Prometheus notifications sent: 2.

## Cleanup
- Removed the temporary test rule.
- Restored the original six production alert rules.
- Verified both Prometheus and Alertmanager remained active.

## Result
PASS — Prometheus-to-Alertmanager integration and alert ingestion were verified.

## Limitations
- The configured atlas-log receiver is a placeholder and does not deliver external notifications.
- Email, Slack, Discord, and other external notification channels were not tested.
- The integration runs locally inside the Colima VM, not across independent failure domains.
