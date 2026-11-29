# Experiment 38 — Alertmanager Webhook Outage and Recovery

## Objective
Verify webhook notification delivery after a temporary receiver outage.

## Procedure
1. Confirmed Alertmanager and the webhook receiver were active.
2. Stopped only the atlas-webhook systemd service.
3. Submitted ATLASWebhookRecoveryTest through the Alertmanager API during the outage.
4. Kept the receiver unavailable briefly.
5. Restarted atlas-webhook.
6. Inspected the notification log and Alertmanager delivery failure metrics.

## Results
- Alert submission during outage: HTTP 200.
- Webhook receiver after restart: active.
- ATLASWebhookRecoveryTest: received with firing status.
- Alertmanager webhook failure counters at verification: 0.

## Conclusion
PASS — The notification was delivered after the webhook receiver recovered.

## Limitations
- The test used an API-injected alert, not a Prometheus-generated alert.
- The outage was brief and did not test prolonged downtime or Alertmanager restart.
- Failure counters were zero at the final observation; transient failures during the outage were not independently captured.
- The test ran locally inside the Colima VM.
