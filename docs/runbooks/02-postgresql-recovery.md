# ATLAS PostgreSQL Fencing and Recovery Runbook

## Purpose
Provide a safety-first procedure for inspecting PostgreSQL health,
replication and fencing before any recovery decision.

## 1. Establish current state
- Identify the current primary and standby roles.
- Inspect PostgreSQL connectivity and server readiness.
- Check replication receiver and sender state.
- Measure replication lag where telemetry is available.
- Record the current fencing token.

## 2. Validate write safety
- Confirm which database is authorized to accept writes.
- Verify that stale fencing tokens are rejected.
- Never assume that an etcd leadership lease alone fences PostgreSQL.
- Do not allow two nodes to accept writes as primary.

## 3. Before recovery
- Confirm the old primary is isolated or safely fenced.
- Verify the candidate standby has acceptable recovery state.
- Check backup availability and restore evidence.
- Obtain explicit human approval.

## 4. Recovery restrictions
- Do not promote a standby when the old primary may still accept writes.
- Do not claim zero data loss with asynchronous replication.
- Do not execute promotion based only on monitoring alerts.
- Automatic failover remains disabled.

## 5. After recovery
- Verify the selected primary role.
- Verify application database connectivity.
- Verify stale-writer rejection.
- Confirm replication is re-established where configured.
- Record recovery evidence and operator approval.

## Stop conditions
Stop and escalate if primary identity, fencing state, replication state,
or data consistency cannot be established.
