# Experiment 37 — Alertmanager Grouping and Deduplication

## Objective
Verify that alerts sharing the configured grouping labels are delivered together and repeated submissions do not create duplicate notifications.

## Configuration
- Receiver: atlas-webhook
- Grouping labels: alertname, region
- Group wait: 2 seconds
- Group interval: 10 seconds
- Repeat interval: 4 hours

## Test
1. Submitted two alerts with the same alertname and region.
2. Used distinct instance labels: test-node-1 and test-node-2.
3. Resubmitted the exact same alerts.
4. Inspected the webhook notification log.

## Results
- Both Alertmanager API submissions returned HTTP 200.
- Webhook notifications matching the test alert: 1.
- Alerts in that notification: 2.
- Both expected instance labels were present.
- Duplicate submission did not produce an additional notification during the observation window.

## Conclusion
PASS — Alert grouping and short-window duplicate suppression were verified.

## Limitations
- The observation window was approximately 9 seconds; the 4-hour repeat interval was not tested over its full duration.
- The test used Alertmanager API-injected alerts rather than real Prometheus alert rules.
- All testing ran locally inside the Colima VM.
