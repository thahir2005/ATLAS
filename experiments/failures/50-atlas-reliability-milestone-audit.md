# Experiment 50 — ATLAS Reliability Milestone Audit

**Date:** 2026-11-30
**Branch:** feature/independent-monitoring
**Audit type:** Read-only consolidated health and evidence audit
**Overall result:** PASS — all checked components healthy at audit time

## 1. Regional application services

- Docker Compose regional API containers: Mumbai, Singapore, and Frankfurt all healthy.
- Kubernetes regional deployments: all three deployments available at 1/1.
- Regional API health endpoints: all three returned healthy status from their respective network namespaces.
- Kubernetes pods: all running, with no observed restarts in the regional application pods.

## 2. Network and routing

- All three regional network namespaces exist.
- All six eBGP peer sessions are Established.
- Each region has two BGP peers and receives two prefixes from each peer.
- Regional loopback routes are present in all three routing tables.
- FRR processes are running in the named regional instances.

## 3. Consensus

- All three etcd endpoints passed endpoint health checks when queried from the Mumbai namespace.
- All members reported etcd 3.4.30.
- All members reported Raft term 3, Raft index 59, and applied index 59.
- Frankfurt was the elected leader at audit time.

The initial health check from the VM root namespace timed out because it used regional namespace addresses from the wrong network context. The namespace-scoped check passed.

## 4. Database

- PostgreSQL accepted connections in all three regional namespaces.
- Local socket role checks confirmed:
  - Singapore: PRIMARY
  - Mumbai: STANDBY
  - Frankfurt: STANDBY

The initial TCP checks using the postgres role were rejected by pg_hba.conf. The local socket checks successfully verified the roles.

## 5. Kubernetes and GitOps

- Kind control-plane node: Ready.
- Regional deployments: all 1/1 available.
- Argo CD application `atlas-regions`: Synced and Healthy.
- Kyverno controllers: running.
- ImageValidatingPolicy `atlas-verify-cosign-signatures`: Ready.

## 6. Secrets management

- Vault server pod: Running and Ready.
- Vault Agent injector pod: Running and Ready.
- No secret values were included in this audit report.

## 7. Observability and alert delivery

- Prometheus: Ready.
- Prometheus active scrape targets observed: `atlas-controller` and `prometheus`, both UP.
- Alertmanager: Ready.
- Grafana: `grafana-server` active and listening on port 3000.
- Atlas webhook service: active.

Grafana emitted manifest-watcher warnings indicating that a discovery source listed zero manifests. The Grafana service itself remained active; this warning was not treated as a service outage.

## 8. Audit conclusion

All components checked during this read-only audit were healthy at the time of observation. This validates the current local lab state; it is not a new failover, load, or disaster-recovery exercise.

## 9. Scope and limitations

- Mumbai, Singapore, and Frankfurt are simulated network namespaces hosted within one Colima VM on one physical machine.
- The Kubernetes environment is a single-node Kind cluster.
- These checks do not establish independent physical regional failure domains or production-grade geographic disaster recovery.
- BGP, database, and service health are point-in-time observations.
- The audit does not prove zero data loss, continuous availability, or production resource-side fencing.

**Final status:** PASS for the checks performed, with the above scope limitations.
