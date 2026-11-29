# Experiment 47 — Alertmanager HTTP 500 Retry Recovery

## Objective
Validate Alertmanager retry behavior when the webhook receiver responds with HTTP 500 and subsequently recovers.

## Test
- Temporarily modified the local webhook receiver to return HTTP 500.
- Submitted a uniquely identified alert to Alertmanager.
- Restored the original webhook receiver.
- Inspected the webhook notification log and Alertmanager journal.

## Results
- Alertmanager API response: HTTP 200
- Initial webhook response: HTTP 500
- Alertmanager logged: "Notify attempt failed, will retry later"
- Successful notification: attempt 6
- Webhook delivery after recovery: 1 matching alert
- Webhook service: active

## Conclusion
**PASS** — Alertmanager retried after the HTTP 500 response and successfully delivered the alert after the webhook receiver was restored.

## Limitations
- One controlled HTTP 500 failure and one alert.
- Does not establish retry behavior under prolonged failures or production-scale load.
- Test performed inside the local ATLAS lab.
