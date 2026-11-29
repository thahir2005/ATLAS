# Experiment 48 — Webhook HTTP 500 Batch Recovery

## Objective
Verify delivery of multiple grouped alerts after the webhook receiver temporarily returns HTTP 500.

## Test
- Modified the local webhook receiver to return HTTP 500.
- Submitted five alerts sharing the same alert name and region, with distinct instances.
- Restored the original webhook receiver.
- Inspected webhook records and Alertmanager journal logs.

## Results
- Alertmanager API response: HTTP 200
- Initial webhook response: HTTP 500
- Alertmanager logged notification failure and retry.
- Successful notification: attempt 6
- Distinct alerts delivered: 5
- Missing alerts: 0
- Webhook service after recovery: active

## Conclusion
**PASS** — Alertmanager retried the failed grouped notification and delivered all five alerts after webhook recovery.

## Limitations
- One controlled HTTP 500 failure and one five-alert group.
- Does not establish recovery guarantees under prolonged failures or production-scale load.
- Test performed inside the local ATLAS lab.
