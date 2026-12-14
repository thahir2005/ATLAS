# ATLAS - Project State and Engineering Handover

## Project
ATLAS - Production-oriented DevOps/SRE infrastructure project.

## Repository
- Remote: https://github.com/thahir2005/ATLAS
- Branch: feature/independent-monitoring
- Working directory: ~/atlas

## Current Git State
- Latest committed baseline before Experiment 71: 38f4b16.
- Branch: feature/independent-monitoring.
- Experiment 71 implementation and documentation are currently uncommitted.
- Remote synchronization will be verified after committing.

## Engineering Principles
- Production-oriented reliability engineering.
- Safety-first recovery architecture.
- Advisory recovery decisions only.
- Automatic failover must never be authorized.
- Human approval is mandatory.
- Prefer free and open-source infrastructure.
- Avoid unnecessary dashboards, IDPs and basic CI/CD projects.

## Recovered Completed Milestones
- Experiment 62: Recovery readiness alert path.
- Experiment 63: Recovery gate safety invariants.
- Experiment 64: Independent fault injection.
- Experiment 65: Native Go fuzz testing.
- Experiment 66: Concurrent recovery gate evaluation.
- Experiment 67: Concurrent recovery gate isolation.

## Latest Verified Tests
- go test ./controller/internal/intelligence
- go test -race ./controller/...
- git diff --check

Experiment 67 validation:
- 100 concurrent evaluations.
- 50 READY scenarios.
- 50 BLOCKED scenarios.
- Independent result verification.
- Eight safety checks per result.
- No execution authorization.
- Human approval required.
- Full controller race tests passed.

## Important Source Files
- controller/internal/intelligence/recovery_gate.go
- controller/internal/intelligence/recovery_gate_test.go
- controller/internal/intelligence/decision.go

## Recovery Gate Safety Invariants
- ExecutionAllowed = false.
- HumanApprovalRequired = true.
- Exactly eight safety checks.
- Status must be BLOCKED or READY_FOR_HUMAN_REVIEW.
- ReadyForHumanReview must match READY status.

## Development Environment
- Go
- macOS
- Apple Silicon
- Colima
- Docker

## Next Action
Extend PostgreSQL resource-side fencing to all relevant application write
paths, and continue validating leadership transitions and recovery safety.
Keep automatic failover disabled and human approval mandatory.

## Working Protocol
1. Inspect before modifying.
2. Define measurable acceptance criteria.
3. Implement one milestone at a time.
4. Run targeted tests.
5. Run race-enabled controller tests where relevant.
6. Run git diff --check.
7. Commit verified changes.
8. Push to the remote branch.
9. Update this document.

Never reset or discard uncommitted work without explicit approval.

## Experiment 68 — PostgreSQL Resource-Side Fencing

Implemented and validated a reusable PostgreSQL fencing boundary.

- Monotonic fencing-token advancement.
- Transactional token validation before protected writes.
- Stale-token rejection.
- Idempotent token advancement.
- PostgreSQL 16 integration test passed repeatedly.
- Full Go tests, race tests, and go vet passed.

### Remaining limitations

- Existing application write paths have not yet been migrated to use the fencing boundary.
- Automatic failover remains disabled.
- The three simulated regions share one physical development environment.
- Independent geographic failure domains have not been demonstrated.

### Latest verified Git state

- Experiment 68: `4a0bc6e`
- Documentation update: `458b5c9`
- Branch: `feature/independent-monitoring`


## Experiment 69 — Regional API PostgreSQL Fencing Integration

Implemented a shared PostgreSQL fencing package and integrated it into the
regional API.

### Implementation
- Added shared package: `pkg/databasefencing`.
- Preserved controller compatibility through type and function aliases.
- Database credential rotation initializes fencing and protected-record schemas.
- Added authenticated `POST /db/fencing/advance` endpoint.
- Added authenticated `POST /db/protected-write` endpoint.
- Protected writes validate the authoritative token and execute in the same
  PostgreSQL transaction.
- Database pool read locks are held during protected operations to prevent
  credential rotation from closing the active pool mid-operation.
- Fencing endpoints require `ATLAS_FENCING_ADMIN_TOKEN`.
- Database credentials require schema-creation permissions for initialization.

### Live PostgreSQL 16 API validation
- Database health endpoint: HTTP 200.
- Token advancement from 808 to 809: HTTP 200.
- Protected write using current token 809: HTTP 201.
- Protected write using stale token 808: HTTP 409.
- Token regression attempt from 808 to 101 was rejected.
- Temporary API test process stopped after validation.

### Automated validation
- `go test ./...` — PASS.
- `go test -race ./...` — PASS.
- `go vet ./...` — PASS.
- `git diff --check` — PASS.

### Remaining limitations
- Token advancement is currently an authenticated API operation; it is not
  automatically connected to etcd leadership transitions.
- The protected-record endpoint is a demonstration write path. Existing
  domain/application write paths have not all been migrated.
- Automatic failover remains disabled.
- Human approval remains mandatory.
- Three simulated regions still share one physical development environment;
  independent geographic failure domains have not been demonstrated.

### Git status
- Experiment 69 implementation committed as `1c51885`.
- Branch: `feature/independent-monitoring`.


## Experiment 70 — etcd-to-PostgreSQL Fencing Integration

Connected etcd leadership acquisition to PostgreSQL resource-side fencing.

### Implementation
- Added an injectable `TokenAdvancer` interface to the consensus manager.
- After acquiring the etcd mutex and registering the etcd fencing token,
  the manager advances the PostgreSQL fencing token before returning
  leadership to the caller.
- PostgreSQL advancement failure causes acquisition to fail and the manager
  attempts to release the etcd mutex and close the session.
- The manager verifies etcd leadership again after successful PostgreSQL
  advancement.
- The `atlas-lease` command now requires a PostgreSQL DSN through
  `--postgres-dsn` or `ATLAS_DATABASE_URL`.
- The lease command initializes the fencing schema and checks database
  connectivity before attempting leadership.
- PostgreSQL fencing remains optional for other consensus-manager callers
  through dependency injection; the lease CLI refuses etcd-only operation.

### Automated validation
- `go test ./...` — PASS.
- `go test -race ./...` — PASS.
- `go vet ./...` — PASS.
- `git diff --check` — PASS.

### Live etcd and PostgreSQL validation
Test environment:
- Temporary etcd 3.5.18 single-node container.
- PostgreSQL 16 test container.
- Isolated database: `atlas_exp70`.

Results:
- Normal leadership acquisition: etcd fencing token 2 was advanced in
  PostgreSQL before `LEADERSHIP_ACQUIRED`.
- First protected write was accepted using token 2.
- PostgreSQL token was deliberately raised to 999999; a subsequent lease
  acquisition failed with `fencing token cannot move backwards`.
- The failed acquisition did not log `LEADERSHIP_ACQUIRED`.
- After restoring the test database token to 17, a fresh acquisition
  succeeded with token 24.
- The first protected write was accepted using token 24.
- Final PostgreSQL fencing row was verified to contain token 24.

### Remaining limitations
- The live etcd validation used a temporary single-node etcd instance; it
  does not demonstrate quorum behavior or a multi-node etcd failure.
- The lease CLI is integrated with PostgreSQL fencing, but all regional
  application write paths have not yet been migrated to use the same
  resource-side fencing boundary.
- The fencing token is advanced after a new etcd leader acquires the mutex.
  This does not independently eliminate the interval between old-leader
  lease expiry and successful resource-side token advancement.
- Automatic failover remains disabled.
- Human approval remains mandatory.
- Three simulated regions still share one physical development environment;
  independent geographic failure domains have not been demonstrated.

### Git status
- Experiment 70 implementation and documentation are not yet committed.
- Branch: `feature/independent-monitoring`.


## Experiment 71 — Competing Leader Stale-Write Rejection

Added a live integration test proving PostgreSQL rejects writes from a
previous leader after a successor advances the resource-side fencing token.

### Implementation
- Added `controller/internal/consensus/stale_leader_integration_test.go`.
- Uses real etcd and PostgreSQL when the integration-test environment
  variables are supplied.
- Acquires leadership for Leader A and performs an initial protected write.
- Revokes Leader A's etcd lease and waits for its session to observe loss.
- Acquires leadership for Leader B and verifies its token is higher.
- Attempts a PostgreSQL write with Leader A's stale token and expects
  `ErrStaleFencingToken`.
- Performs a protected write with Leader B's current token.
- Verifies PostgreSQL stores Leader B's token.

### Live validation
- etcd endpoint: local temporary etcd test node.
- PostgreSQL database: isolated `atlas_exp70`.
- Leader A token: 28.
- Leader B token: 31.
- Stale Leader A write: rejected.
- Current Leader B write: accepted.
- Final integration test: PASS.

### Automated validation
- `go test ./...` — PASS.
- `go test -race ./...` — PASS.
- `go vet ./...` — PASS.
- `git diff --check` — PASS.

### Remaining limitations
- The test validates resource-side PostgreSQL fencing after successor
  advancement; it does not eliminate the interval between old lease expiry
  and the successor's successful token advancement.
- The integration test uses a single-node etcd test instance, not a
  multi-node quorum or geographic failure-domain test.
- All application write paths are not yet migrated to PostgreSQL fencing.
- Automatic failover remains disabled; human approval remains mandatory.
- Three simulated regions still share one physical development environment.

### Git status
- Experiment 71 implementation and documentation are not yet committed.
- Branch: `feature/independent-monitoring`.

## Experiment 72 — Fenced Regional Resource API

### Implementation
- Added the `atlas_resources` PostgreSQL table to the shared fencing schema.
- Added regional resource endpoints:
  - `POST /resources` creates a resource.
  - `GET /resources/{id}` reads a resource scoped to the serving region.
  - `PUT /resources/{id}` updates a resource.
  - `DELETE /resources/{id}` deletes a resource.
- Every mutation runs inside `FencingStore.WithFencedTransaction`, which validates the supplied fencing token while holding the authoritative fencing row lock in the same PostgreSQL transaction as the resource mutation.
- Resource writes are scoped to the configured region. Resource IDs are globally unique in the table.
- Resource endpoints use the existing `ATLAS_FENCING_ADMIN_TOKEN` bearer authentication. This is shared with fencing administration and is a known security limitation; separate application and fencing-administration credentials are still required before production exposure.
- Reads require authentication but do not require a fencing token because they do not mutate state.
- DELETE accepts a token-only JSON body.

### Live PostgreSQL validation
- PostgreSQL-backed HTTP integration test passed against the `atlas_exp70` test database.
- Verified create, read, update, read-after-update, and delete.
- Stale-token create returned HTTP 409 and created no resource.
- Stale-token update returned HTTP 409 and left the existing value unchanged.
- Duplicate create returned HTTP 409.
- Missing bearer credential returned HTTP 401.
- Unsupported HTTP method returned HTTP 405.
- The integration test is gated by `ATLAS_TEST_DATABASE_URL`; without it, the live test is skipped.

### Automated validation
- `go test ./...` — PASS
- `go test -race ./...` — PASS
- `go vet ./...` — PASS
- `git diff --check` — PASS

### Remaining limitations
- This is a regional resource registry workflow, not migration of a pre-existing business CRUD service; the repository had no other application database mutation paths.
- Resource mutation requests currently carry the fencing token in their JSON body and use the shared fencing-admin bearer credential. A production design should authenticate regional application clients separately and deliver fencing tokens only through a trusted internal control-plane path.
- The three simulated regions still share one physical development environment; this does not demonstrate geographically independent failure domains.
- No automatic failover is authorized by this API. Existing human-approval recovery gates remain unchanged.

## Experiment 73 — Concurrent Fencing and Failure Testing

### Workload
- Added `TestConcurrentResourceWritesDuringFencingTransition`.
- Exercised the regional resource HTTP handler with 24 concurrent workers and 192 total create requests.
- Advanced the authoritative PostgreSQL fencing token while the concurrent workload was running.

### Live PostgreSQL result
- Total requests: 192
- Workload duration: 115.20 ms under the race detector (single observed run; not a benchmark guarantee)
- Accepted requests: 0
- Stale-token rejections: 192
- Unexpected HTTP responses: 0
- Old-token write after transition: HTTP 409, rejected
- Current-token write after transition: HTTP 201, accepted

All 192 concurrent requests reached the protected transaction after the new token had become authoritative in this run. This demonstrates stale-write rejection after token advancement, but does not measure a mixed pre-/post-transition race or establish a throughput benchmark.

### Automated validation
- Regional CRUD and concurrency integration tests — PASS against PostgreSQL.
- `go test ./...` — PASS
- `go test -race ./...` — PASS
- Live PostgreSQL CRUD and concurrency integration tests under `go test -race` — PASS
- `go vet ./...` — PASS
- `git diff --check` — PASS

### Remaining limitations
- The test uses concurrent HTTP handler calls in one process and one shared PostgreSQL test database; it is not a multi-host or geographically distributed load test.
- The 92.47 ms observation is a single test duration, not a production capacity or latency claim.
- Existing shared bearer credential and client-supplied fencing-token limitations from Experiment 72 remain.


## Experiment 74 — Regional API Recovery After Restart

### Objective
Verify that regional resources remain available after an API server restart
and database connection-pool replacement, while preserving fencing safety.

### Validation
- Created a resource through the first API server.
- Stopped the first server and closed its database pool.
- Verified the API returned HTTP 503 while no database pool was available.
- Reconnected using a replacement PostgreSQL pool and started a new API server.
- Verified the previously created resource remained readable.
- Verified an old fencing token was rejected with HTTP 409.
- Verified the current fencing token successfully updated the resource.

### Result
The live PostgreSQL integration test passed under the Go race detector.
The resource survived API restart and pool replacement, and fencing
validation remained effective after recovery.

### Scope and Limitations
This experiment validates API-process restart and database connection-pool
replacement against the same PostgreSQL database. It does not simulate a
PostgreSQL server crash, database failover, host failure, or geographic
recovery. The regional environments still share the development environment.

## Experiment 75 — PostgreSQL Process Restart and Persistence

### Objective
Validate PostgreSQL recovery after an actual database container restart
and verify that committed data remains available.

### Environment
- PostgreSQL: `postgres:16-alpine`
- Test container: `atlas-pg-fencing-test`
- Test database: `atlas_exp70`

### Execution and Results
- Confirmed PostgreSQL was accepting connections before restart.
- Inserted a uniquely identified persistence probe.
- Restarted the PostgreSQL container.
- Confirmed PostgreSQL returned to accepting connections.
- Queried the persistence probe successfully after restart.
- Ran regional API integration tests after the database restart.
- Regional resource CRUD and fencing tests passed.
- Concurrent fencing test passed: 24 workers, 192 requests,
  192 stale rejections, zero unexpected results.
- API server and database-pool recovery integration test passed.

### Automated Validation
- `go test ./...` — PASS
- `go test -race ./...` — PASS
- `go vet ./...` — PASS
- `git diff --check` — PASS

### Scope and Limitations
This experiment verifies a real PostgreSQL container restart and
persistence, followed by API integration tests against the recovered
database. It does not yet verify an API request made during the actual
PostgreSQL outage, automatic database failover, or multi-host recovery.
The test uses a shared local development environment.


## Experiment 76 — Live PostgreSQL Outage Detection and Recovery

### Objective
Verify that the running regional API detects an actual PostgreSQL outage
and reports database health correctly after PostgreSQL recovery.

### Environment
- Regional API: Experiment76, port 38082
- PostgreSQL: `postgres:16-alpine`
- Test container: `atlas-pg-fencing-test`
- Test database: `atlas_exp70`

### Execution and Results
- Started the regional API as an independent compiled process.
- Confirmed the database connection before the outage: HTTP 200,
  `healthy`, `connected`.
- Stopped the PostgreSQL container while keeping the API running.
- Queried `/db/health` during the outage: HTTP 503, `unhealthy`.
- Restarted PostgreSQL and confirmed it was accepting connections.
- Queried `/db/health` after recovery: HTTP 200, `healthy`, `connected`.

### Result
PASS — the live regional API detected the PostgreSQL outage and
reported healthy database connectivity after PostgreSQL recovery.

### Scope and Limitations
This experiment validates live database health detection and recovery
reporting after a PostgreSQL container stop and restart. It does not
validate automatic database failover, regional failover, data recovery
from corruption, or multi-host geographic recovery. The test uses a
shared local development environment.


## Experiment 77 — PostgreSQL Restart and API Runtime Recovery

### Objective
Verify that the existing regional API process remains available and
recovers database connectivity after PostgreSQL restarts.

### Execution and Results
- Confirmed API process PID 5870 was listening on port 38082.
- Confirmed PostgreSQL was accepting connections.
- Restarted the PostgreSQL test container.
- Confirmed PostgreSQL returned to accepting connections.
- Queried the API database health endpoint after recovery.
- API returned HTTP 200 with `healthy` and `connected`.
- Confirmed the API listener remained on port 38082 with the same PID.

### Result
PASS — the API process remained running and reported healthy database
connectivity after the PostgreSQL container restart.

### Scope and Limitations
This validates runtime database connectivity recovery using the existing
API process and PostgreSQL connection pool. It does not validate
automatic database failover or multi-host recovery.


## Experiment 78 — Repeated PostgreSQL Restart Resilience

### Objective
Verify repeatable database connectivity recovery across three consecutive
PostgreSQL restarts while keeping the same regional API process running.

### Execution and Results
- Recorded the regional API listener PID: 5870.
- Restarted the PostgreSQL test container three consecutive times.
- Verified PostgreSQL readiness after every restart.
- Queried the API database health endpoint after every restart.
- All three recovery checks returned HTTP 200 with `healthy` and
  `connected`.
- Confirmed the API listener PID remained 5870 throughout.

### Result
PASS — all three restart cycles recovered successfully without
restarting the regional API process.

### Scope and Limitations
This validates repeated PostgreSQL container restart recovery in the
local development environment. It does not establish automatic database
failover, multi-host resilience, or geographic high availability.


## Experiment 79 — Database Connection-Pool Exhaustion and Recovery

### Objective
Verify bounded pgx connection-pool behavior under exhaustion and
successful recovery after a connection is released.

### Execution and Results
- Configured a PostgreSQL integration-test pool with MaxConns=4.
- Successfully acquired all four connections.
- Verified a fifth acquisition timed out.
- Released one acquired connection.
- Successfully acquired another connection within the recovery timeout.
- Ran the test with the Go race detector.

### Result
PASS — pool exhaustion was enforced and connection acquisition recovered
after releasing a connection.

### Scope and Limitations
This validates pgxpool acquisition limits and recovery using a dedicated
integration-test pool. It does not establish that the live API pool was
exhausted under production request traffic or validate production load
capacity.

## Experiment 80 — End-to-End Monitoring Runtime Verification

**Date:** 2026-11-30
**Status:** PASS

### Validation
- Prometheus service active and healthy.
- Prometheus active scrape targets: 3/3 UP.
- atlas-controller target: UP.
- atlas-recovery-gate target: UP.
- Prometheus self-monitoring target: UP.
- All 9 alert rules loaded with health=ok.
- All 9 alerts inactive at verification time.
- Alertmanager health: OK.
- Alertmanager cluster: ready.
- Grafana health: OK.
- Grafana database: OK.

### Limitations
- No new failure was injected.
- No new alert notification was triggered during this experiment.
- Existing historical alert-delivery experiments remain separate evidence.

### Conclusion
The existing ATLAS monitoring stack is operational in the Colima
environment. Prometheus successfully scrapes both ATLAS exporters,
all configured alert rules are healthy, Alertmanager is ready,
and Grafana is healthy. No monitoring services needed to be
reinstalled or restarted.

## Experiment 81 — Incident Evidence Collection

**Date:** 2026-11-30
**Status:** PASS — implementation and automated validation

### Implementation
- Added structured incident observations and reports.
- Added evidence validation for region, component, status, timestamp and latency.
- Integrated incident generation into atlas-intel.
- Incidents are created only after confirmed unhealthy state transitions.
- Preserved application status, HTTP status, latency, timestamp and error evidence.
- Added advisory investigation recommendations.

### Validation
- Incident package tests — PASS.
- Full controller test suite — PASS.
- Race detection — PASS.
- go vet — PASS.
- git diff --check — PASS.

### Safety
- Human approval remains mandatory.
- Execution remains disabled.
- Automatic failover remains disabled.

### Limitations
- Live failure-to-incident generation has not yet been demonstrated.
- Persistent incident lifecycle and automated incident resolution are not implemented.

## Experiment 82 — Health-to-Incident Integration
**Date:** 2026-11-30
**Status:** PASS — automated integration validation

Verified that three consecutive application failures produce a critical incident, while two consecutive successful checks confirm recovery. The incident retains failure evidence and enforces human approval, with execution and automatic failover disabled. Validation uses an isolated Go test; no running services were disrupted.

## Experiment 83 — Incident Lifecycle and Deduplication
**Date:** 2026-11-30
**Status:** PASS — automated validation

Added a concurrency-safe in-memory incident manager with deduplication by region/component, OPEN, ACKNOWLEDGED and RESOLVED states, required resolution evidence, and safe reopening after resolution. Unsafe automatic failover or execution policies are rejected. Lifecycle state is currently in-memory and is not durable across process restarts.

## Experiment 84 — Persistent Incident Lifecycle Integration
**Date:** 2026-11-30
**Status:** PASS — persistence and integration tests

Connected incident lifecycle management to atlas-intel. Incident state is stored in an atomic JSON file and restored on startup. Confirmed application failures open or update deduplicated incidents; confirmed health recovery resolves active incidents with evidence. Reports include managed incident state. Persistence is local-file based, not replicated across hosts.


## Experiment 85 — Cross-Process Incident Store Serialization

**Date:** 2026-12-14
**Status:** PASS — automated multi-process validation

### Implementation
- Added POSIX advisory file locking for persistent incident-store mutations.
- Incident lifecycle operations acquire the lock and reload the latest persisted state before modifying it.
- The lock is held across reload, mutation and atomic persistence.
- Lock-file permissions are restricted to `0600`.
- Added a subprocess integration test with four independent writers.

### Validation
- Four independent processes concurrently wrote incidents for Mumbai, Singapore, Frankfurt and Tokyo.
- All four incidents were preserved after reload.
- Incident package tests — PASS.
- Incident package race detector — PASS.
- Full Go test suite — PASS.
- go vet — PASS.
- git diff --check — PASS.

### Limitations
- File locking is local POSIX filesystem coordination, not distributed locking.
- This does not provide cross-host consistency or replicated storage.
- Get and List may return process-local snapshots until that manager reloads state.
- Human approval remains mandatory; execution and automatic failover remain disabled.

### Conclusion
Persistent incident mutations are serialized across independent local processes, preventing concurrent writers from silently overwriting one another's updates under the tested conditions.
