# Experiment 68 — PostgreSQL Resource-Side Fencing

## Objective
Establish a PostgreSQL-enforced fencing boundary so an outdated
leadership token cannot perform protected writes after a newer token
has been registered.

## Implementation
- PostgreSQL stores one authoritative monotonic fencing token.
- Token advancement locks the authoritative row.
- Protected transactions lock and validate that row before writing.
- A stale token is rejected before the protected callback executes.
- The token check and protected write share one transaction.
- Equal-token advancement is idempotent.

## Safety boundaries
- This mechanism does not promote PostgreSQL replicas.
- It does not initiate failover or recovery.
- It does not automatically approve recovery.
- Callers must use WithFencedTransaction for every protected write.
- Existing observer and health-check paths remain read-only.

## Validation
Run the integration test with ATLAS_TEST_PG_DSN set to a writable
PostgreSQL database. Without that variable, the integration test skips.
