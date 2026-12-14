# ATLAS
### Reliability Engineering & Multi-Region Infrastructure Simulation

**Observe failures. Coordinate recovery. Protect system integrity.**

ATLAS is a distributed-infrastructure engineering project exploring how regional infrastructure can be monitored, how failures can be classified, and how recovery decisions can be coordinated safely.

The project simulates three regions — Mumbai, Singapore, and Frankfurt — using Go services, Linux networking, FRRouting/eBGP, etcd coordination, PostgreSQL replication, Kubernetes, GitOps, and Prometheus-based observability.

> **Project status:** Functional infrastructure simulation and engineering portfolio project. Includes tested controller logic, incident lifecycle persistence, failure experiments, regional API deployments, and automated validation workflows. It is not a production-ready geographically distributed system.

## Portfolio Quick Links

- [Release Candidate and Validation Summary](docs/RELEASE_CANDIDATE.md)
- [Architecture and Final Validation Evidence](docs/FINAL_VALIDATION.md)
- [Incident Response Runbook](docs/runbooks/01-incident-response.md)
- [PostgreSQL Recovery Runbook](docs/runbooks/02-postgresql-recovery.md)
- [Kubernetes Operations Runbook](docs/runbooks/03-kubernetes-operations.md)
- [Regional API Demo](#reproducible-regional-api-demo)
- [Failure Experiments](experiments/failures/)


---

## Architecture

    Simulated Regional Infrastructure
       Mumbai (ASN 65001) <--eBGP--> Singapore (ASN 65002)
             ^                              ^
             |                              |
             +---------- Frankfurt --------+

    ATLAS Control Plane
       Health and Telemetry Observation
                    |
                    v
       Go Intelligence Controller
                    |
             +------+------+
             |             |
             v             v
       Recovery Gate   Incident Manager
             |
             v
       etcd Leases and Coordination

    Database Layer
       PostgreSQL Primary
          |           |
          v           v
       Mumbai      Frankfurt
       Standby      Standby
       (async replication)

    Observability
       Prometheus --> Alertmanager
            |
            v
          Grafana

The diagram describes the intended logical topology. All three simulated regions currently share one physical development environment; this is not independent geographic infrastructure.

## Technology Stack

| Area | Technologies |
|---|---|
| Backend and control plane | Go |
| Operating environment | macOS, Colima, Ubuntu |
| Networking | Linux network namespaces, veth, IP routing |
| Dynamic routing | FRRouting, BGP, eBGP |
| Coordination | etcd, leases, fencing tokens |
| Database | PostgreSQL 16, physical streaming replication |
| Regional APIs | Go HTTP services |
| Containerization | Docker, Docker Compose |
| Orchestration | Kubernetes, Kind |
| GitOps | Argo CD |
| Policy enforcement | Kyverno |
| Secrets integration | Vault Agent |
| Observability | Prometheus, Grafana, Alertmanager |
| Security and supply chain | Trivy, SBOM, Cosign |
| Testing | Go tests, race detector, integration tests, failure experiments |

## Key Engineering Areas

### 1. Regional Networking

- Linux network namespace-based regional simulation.
- Point-to-point connectivity and IP routing.
- FRRouting and eBGP dynamic routing.
- BGP peer observation and controlled routing failure experiments.

### 2. Consensus and Leadership Coordination

- etcd-based leadership coordination.
- Lease-based ownership.
- Monotonically increasing fencing tokens.
- Stale leadership write rejection in the etcd demonstration.

### 3. Database Replication and Recovery

- PostgreSQL physical streaming replication.
- Primary and standby role observation.
- Replication health classification.
- Controlled promotion and reparenting experiments.
- Separate application health and database health signals.

### 4. Go Intelligence Controller

- Concurrent infrastructure observations.
- Regional application health checks.
- BGP peer monitoring.
- PostgreSQL health observation.
- Recovery decision generation.
- Recovery safety gates.
- Human-review-oriented incident workflows.

### 5. Incident Lifecycle and Persistent State

- Incident opening, acknowledgement, and resolution.
- Persistent incident state.
- Cross-process write serialization using POSIX advisory file locks.
- Reload-before-mutate behavior to avoid lost updates between local processes.
- Subprocess integration tests validating concurrent writers.

**Scope:** The incident store's file lock is intended for supported local POSIX filesystems. It is not a distributed lock or cross-host coordination mechanism.

### 6. Observability and SLO Engineering

- Prometheus metrics collection.
- Application, routing, and database monitoring.
- Warning and critical alert rules.
- Grafana dashboard provisioning.
- SLO reporting and quality-gate workflows.

SLO reports must be interpreted according to their evidence source. Synthetic fixtures and sampled telemetry are validation tools, not proof of sustained production availability or a contractual SLA.

### 7. Kubernetes and GitOps

- Regional API Kubernetes deployments.
- Health probes and resource configuration.
- Argo CD-based GitOps delivery.
- Kyverno policy integration.
- Vault Agent injection configuration.
- Pinned container image references.

### 8. Container Supply-Chain Security

The image publishing workflow includes:

- Automated Go validation.
- Multi-architecture container image builds.
- Trivy vulnerability scanning.
- CycloneDX SBOM generation.
- Cosign image signing.
- GitOps manifest image updates.

These controls improve build traceability and artifact integrity; they do not by themselves establish complete production security.

## Recovery Decision Model

ATLAS separates observation, decision-making, and recovery authorization.

| Observed condition | Controller behavior |
|---|---|
| Components healthy | Continue monitoring |
| Application degraded | Investigate application |
| Database unavailable | Investigate database |
| Recovery conditions uncertain | Block recovery or request human review |

The recovery gate is advisory. A recovery recommendation is not permission to perform a destructive operation.

**Automatic database failover is disabled. Human approval remains required.**

## Failure Experiments

The repository contains documented failure experiments covering:

| Experiment | Description |
|---:|---|
| 01 | Static route failure |
| 02 | BGP dynamic routing |
| 03 | BGP link failover |
| 04 | HTTP service failover |
| 05 | Application health detection |
| 06 | Hysteresis-based failure detection |
| 07 | Go BGP event detection |
| 08 | Independent monitoring under latency |
| 09 | etcd consensus and leader failover |
| 10 | etcd leases and fencing |
| 11 | PostgreSQL streaming replication and failover |
| 12 | Prometheus application failure alerting |
| 13 | PostgreSQL database failure alerting |
| 14 | Recovery decision validation |

Additional experiments and benchmarks are maintained in `experiments/`.

## CI and Validation

GitHub Actions workflows provide automated validation for the project.

| Workflow | Purpose |
|---|---|
| CI | Go tests, integration checks, race detection, static analysis |
| Container publishing | Image build, vulnerability scan, SBOM, signing |
| SLO reporting | Deterministic SLO validation and report artifact |

### Run locally

Run the Go test suite:

    go test ./... -count=1 -p 1

Run race detection:

    go test -race ./...

Run static analysis:

    go vet ./...

Check patch formatting:

    git diff --check

Validate the observability deployment script syntax:

    bash -n scripts/deploy-observability.sh

Deploying observability changes the configured Colima environment. Review the script and environment before executing it.

## Reproducible Regional API Demo

Start the regional APIs:

    docker compose up -d --build

Run the regional smoke test:

    ./scripts/validate-regional-apis.sh

The validator checks API health and regional identity for Mumbai, Singapore, and Frankfurt. Database endpoint responses are reported separately and do not independently prove regional database connectivity.

See [Regional API Demo](docs/REGIONAL_API_DEMO.md) for prerequisites, endpoints, troubleshooting, and validation boundaries.

## Observability Dashboard

**Dashboard:** ATLAS - Multi-Region Observability

Local Grafana URL:

http://localhost:3000/d/atlas-overview/atlas-multi-region-observability

The dashboard is designed to display:

- Application health by region.
- Application response latency.
- BGP peer status.
- Established BGP peer counts.
- Database availability.
- Replication lag.
- Recovery decisions.
- Prometheus scrape health.

Prometheus and Grafana configuration files are maintained in `observability/`.

## Operational Documentation

Runbooks are maintained in `docs/runbooks/`.

- [Incident Response](docs/runbooks/01-incident-response.md)
- [PostgreSQL Recovery](docs/runbooks/02-postgresql-recovery.md)
- [Kubernetes Operations](docs/runbooks/03-kubernetes-operations.md)

Additional project documentation:

- [Final Validation Evidence](docs/FINAL_VALIDATION.md)
- [SLO Documentation](docs/SLO.md)
- [Regional API Demo](docs/REGIONAL_API_DEMO.md)
- [Architecture Decision Records](docs/adr/)

## Repository Structure

    atlas/
    ├── architecture/
    ├── controller/
    │   ├── cmd/
    │   └── internal/
    ├── services/
    ├── infra/
    │   ├── network/
    │   ├── regions/
    │   ├── consensus/
    │   └── database/
    ├── gitops/
    ├── experiments/
    │   ├── failures/
    │   └── benchmarks/
    ├── observability/
    │   ├── prometheus/
    │   └── grafana/
    ├── docs/
    │   ├── adr/
    │   └── runbooks/
    ├── scripts/
    ├── build/
    ├── .github/
    │   └── workflows/
    ├── compose.yaml
    ├── go.mod
    └── README.md

## Important Limitations

ATLAS is an infrastructure simulation and engineering portfolio project, not a production-ready geographically distributed deployment.

- All three simulated regions currently run inside one Colima VM on one physical Mac.
- They do not represent independent physical or geographic failure domains.
- PostgreSQL replication is asynchronous; zero data loss is not guaranteed.
- The etcd fencing demonstration protects etcd writes; it does not automatically fence PostgreSQL or arbitrary external resources.
- The incident store's POSIX file lock does not provide distributed cross-host consistency.
- Vault is configured in development mode and is not a production secrets deployment.
- Shared regional database relay paths do not demonstrate independent regional database connectivity.
- SLO fixtures and sampled telemetry do not prove continuous production availability.
- Recovery decisions require human review; automatic database failover is not enabled.
- Failure experiments demonstrate selected behaviors, not production disaster-recovery guarantees.

## Project Roadmap

The next engineering milestones are:

- Independent regional deployment environments.
- Resource-side database fencing.
- Stronger secrets management and production Vault configuration.
- Measured recovery objectives backed by longer-running telemetry.
- Independent regional database paths and failure validation.
- More comprehensive restore and disaster-recovery testing.

---

**ATLAS — Observe failures. Coordinate recovery. Protect system integrity.**
