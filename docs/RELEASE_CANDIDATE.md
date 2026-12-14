# ATLAS — Release Candidate

**Project:** Reliability Engineering & Multi-Region Infrastructure Simulation  
**Status:** Release Candidate  
**Branch:** `feature/independent-monitoring`

## 1. Overview

ATLAS is an engineering simulation for exploring reliability, regional infrastructure, failure detection, incident coordination, database recovery and operational safety.

Its guiding principle is:

**Observe failures. Coordinate recovery. Protect system integrity.**

## 2. Architecture

The project brings together:

- Go-based regional APIs and intelligence controller.
- etcd-based coordination and lease experiments.
- FRR and eBGP routing experiments.
- PostgreSQL primary/standby replication and fencing experiments.
- Kubernetes deployments and Horizontal Pod Autoscaling.
- Argo CD GitOps reconciliation.
- Kyverno image policy and Cosign signature verification.
- Prometheus, Grafana and Alertmanager observability.
- Persistent incident lifecycle and recovery decision gates.

## 3. Verified Release Checks

The following checks passed during the December 14, 2026 validation:

| Validation | Result |
|---|---|
| Go test suite | PASS |
| Go race detector | PASS |
| Go vet | PASS |
| PostgreSQL integration tests in CI | PASS |
| Trivy filesystem security scan in CI | PASS |
| Regional Kubernetes deployments | 3/3 available |
| Regional API pods | 3/3 running |
| Metrics-server | Running, zero restarts at last check |
| Kubernetes Metrics API | Available |
| HPA metrics | Working |
| Argo CD | Synced and Healthy |
| Git working tree | Clean |
| ATLAS CI run 49350560660 | Success |

These results are point-in-time validation, not a guarantee of continuous availability.

## 4. Regional API Demo

The validation script checks health, region identity and database connectivity.

Prerequisites:
- Running Kind cluster.
- ATLAS namespace and regional deployments.
- `kubectl`, `curl` and Bash.

Start three port-forward sessions in separate terminals:

- Mumbai: `kubectl port-forward -n atlas svc/mumbai-api 18081:8080`
- Singapore: `kubectl port-forward -n atlas svc/singapore-api 18082:8080`
- Frankfurt: `kubectl port-forward -n atlas svc/frankfurt-api 18083:8080`

Then execute:

`bash scripts/validate-regional-apis.sh`

Expected result: `ALL REGIONAL API CHECKS PASSED`.

The database health response demonstrates connectivity through the configured shared relay; it does not prove independent regional database paths.

## 5. Operational Documentation

Runbooks:

- `docs/runbooks/01-incident-response.md`
- `docs/runbooks/02-postgresql-recovery.md`
- `docs/runbooks/03-kubernetes-operations.md`

Additional architecture, validation and experiment documentation is maintained in `docs/` and `experiments/`.

## 6. Known Limitations

- All simulated regions share one physical machine and one Kind cluster node.
- The deployment does not demonstrate geographically independent high availability.
- Regional APIs currently use a shared Frankfurt relay to the Singapore PostgreSQL primary.
- PostgreSQL asynchronous replication does not guarantee zero data loss.
- Recovery decisions require human review; autonomous failover is not implemented.
- The etcd fencing experiment does not automatically fence PostgreSQL or arbitrary external resources.
- Live stale fencing-token rejection against the database remains unverified.
- Vault development mode is not production-ready.
- SLO evidence is based on sampled telemetry and synthetic experiments, not a contractual SLA.

## 7. Release Scope

This release candidate demonstrates infrastructure engineering, operational testing, security controls, observability and failure-handling experiments.

It is not presented as a production-ready geographically distributed platform.

## 8. Next Improvements

- Persist and validate complete cluster bootstrap configuration.
- Demonstrate independent regional database paths.
- Validate database-side fencing with stale-token rejection.
- Replace development-only secrets configuration with production-grade Vault deployment.
- Add longer-duration reliability and recovery testing.

---

**ATLAS Release Candidate — December 14, 2026**
