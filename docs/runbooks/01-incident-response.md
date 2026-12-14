# ATLAS Incident Response Runbook

## Purpose
Guide operators through detection, investigation, acknowledgement and
resolution of ATLAS incidents.

## 1. Detect
- Review Prometheus alerts and regional application health.
- Check database health separately from HTTP API health.
- Confirm the affected region and component.
- Record the alert time and available evidence.

## 2. Investigate
- Inspect the relevant service logs.
- Verify the regional API health and identity endpoints.
- Check database connectivity and replication state where applicable.
- Inspect BGP peer and controller health when routing is implicated.
- Distinguish a monitoring failure from an application failure.

## 3. Acknowledge
- Record the responsible operator and acknowledgement time.
- Preserve the original incident evidence.
- Do not treat a recovery recommendation as authorization to execute it.

## 4. Recovery safety
- Require explicit human approval for recovery actions.
- Verify leadership and fencing state before database write operations.
- Do not promote a standby solely because an alert fired.
- Automatic failover is not enabled by this runbook.

## 5. Resolve
- Confirm application and database health independently.
- Record recovery evidence and resolution notes.
- Resolve the incident through the incident lifecycle manager.
- Verify that the persisted incident state survives a manager restart.

## 6. Evidence to retain
- Alert and observation timestamps.
- Region and affected component.
- Relevant logs and health responses.
- Database and fencing observations.
- Operator acknowledgement and resolution evidence.

## Escalation
Stop recovery activity if database role, fencing state, or data consistency
cannot be established. Escalate for human review.
