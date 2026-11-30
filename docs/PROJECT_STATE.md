# ATLAS - Project State and Engineering Handover

## Project
ATLAS - Production-oriented DevOps/SRE infrastructure project.

## Repository
- Remote: https://github.com/thahir2005/ATLAS
- Branch: feature/independent-monitoring
- Working directory: ~/atlas

## Current Git State
- Latest committed baseline before Experiment 69: 5bceff0.
- Branch: feature/independent-monitoring.
- Experiment 69 implementation is currently uncommitted.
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
Connect authoritative etcd leadership changes to PostgreSQL fencing-token
advancement, with safe handling of leadership transitions and failures.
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
- Experiment 69 implementation is not yet committed.
- Branch: `feature/independent-monitoring`.
