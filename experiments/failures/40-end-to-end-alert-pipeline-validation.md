# Experiment 40 — End-to-End Alert Pipeline Validation

## Objective
Validate delivery of a real Prometheus-generated alert through Alertmanager to the ATLAS webhook receiver.

## Pipeline
Prometheus rule evaluation -> Alertmanager -> HTTP webhook -> JSONL notification log.

## Procedure
1. Backed up the six existing production alert rules.
2. Added a temporary `ATLASFullPipelineTest` rule to the existing rule group.
3. Validated the seven-rule configuration using promtool.
4. Reloaded Prometheus in-process using SIGHUP, without restarting it.
5. Waited for rule evaluation and notification delivery.
6. Checked Prometheus alert state, notification counter and webhook log.
7. Restored and validated the original six production rules.

## Results
- Temporary rule configuration: 7 rules valid.
- Prometheus alert state: firing.
- Prometheus notifications sent counter: 1.
- Webhook received `ATLASFullPipelineTest` with firing status.
- Original production rules restored: 6 valid rules.
- Prometheus remained running throughout the test.

## Conclusion
PASS — Real Prometheus-generated alert delivery through Alertmanager to the webhook receiver was verified.

## Limitations
- The test validated the firing path, not a Prometheus-generated resolved transition.
- All components ran locally inside the Colima VM.
- The regional services and monitoring stack do not represent independent physical failure domains.
