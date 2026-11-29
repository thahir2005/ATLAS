# Experiment 59 — Prometheus Alert Rule Lifecycle

## Objective
Validate the real Prometheus rule evaluation and notification path
through Alertmanager to the ATLAS webhook.

## Method
- Backed up the live Prometheus alert rule file.
- Added a temporary synthetic alert using expr: vector(1).
- Validated the temporary rule with promtool.
- Reloaded Prometheus using systemd.
- Confirmed ATLASExp59PrometheusPipeline entered firing state.
- Removed the temporary rule and restored the original rule file.
- Alertmanager retained the alert until its endsAt expiry.
- Verified the resolved notification in the webhook log.

## Results
- Temporary Prometheus rules validated: 10.
- Original rules restored and validated: 9.
- Prometheus firing state: confirmed.
- Webhook firing notification: received.
- Webhook resolved notification: received.
- Total verified notifications: 2.
- Prometheus service remained active and ready.

## Limitations
The synthetic vector(1) rule tested Prometheus evaluation and
the notification pipeline. It did not simulate a real regional
recovery-gate metric transition or execute failover.
Resolution was observed after Alertmanager alert expiry.

## Safety
No regional services were stopped.
No database promotion or failover was triggered.
Automatic failover remains disabled.

## Result
Prometheus -> Alertmanager -> webhook firing and resolved
notification lifecycle successfully validated.
