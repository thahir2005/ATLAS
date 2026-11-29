# Experiment 42 — Alert Notification Latency

## Objective
Measure the elapsed time between submitting an alert to Alertmanager and receiving its notification at the ATLAS webhook.

## Test setup
- Alertmanager API: `127.0.0.1:9093`
- Webhook receiver: `127.0.0.1:5001`
- Alert: `ATLASNotificationLatencyTest`
- Region label: Singapore
- Severity: warning

## Result
- Alertmanager accepted the alert: HTTP 200
- Webhook delivery: successful
- Measured delivery latency: **2,060.77 ms (~2.06 seconds)**

## Method
Recorded the submission timestamp, sent a uniquely identified alert to the Alertmanager API, and matched its webhook receipt timestamp in the notification log.

## Conclusion
**PASS** — The test alert reached the webhook and its delivery latency was measured.

## Limitations
- This was one API-injected test, not a Prometheus-generated alert.
- One measurement does not establish a latency SLO or percentile.
- Alertmanager and the webhook receiver ran inside the local ATLAS lab environment, not independent production regions.
