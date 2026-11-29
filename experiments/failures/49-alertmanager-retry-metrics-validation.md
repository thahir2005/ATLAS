# Experiment 49 — Alertmanager Retry Metrics Validation

## Objective
Validate Alertmanager webhook failure metrics during a controlled HTTP 500 failure and confirm successful delivery after recovery.

## Test
- Captured the webhook failed-request counter before testing.
- Temporarily configured the local webhook receiver to return HTTP 500.
- Submitted a uniquely identified alert.
- Observed the failed-request counter.
- Restored the original webhook receiver and checked delivery.

## Results
- Failed-request counter before test: 20
- Failed-request counter during failure: 25
- Failed-request counter increase: 5
- Counter after recovery: 25
- Matching webhook deliveries after recovery: 1
- Webhook service: active

## Conclusion
**PASS** — Alertmanager recorded five failed webhook requests during the HTTP 500 condition and successfully delivered the alert after receiver recovery.

## Limitations
- One controlled alert and one temporary HTTP 500 test.
- Counter increase represents failed HTTP requests, not necessarily five distinct alerts.
- Does not establish production-scale retry or queue guarantees.
- Test performed inside the local ATLAS lab.
