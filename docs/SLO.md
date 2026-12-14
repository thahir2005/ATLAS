# ATLAS Service Level Objectives

**Status:** Proposed baseline — pending sustained measurement

## 1. Purpose

Define measurable reliability indicators for the ATLAS regional
application simulation. These objectives are engineering targets,
not claims of production availability.

## 2. Service Level Indicators

| SLI | Existing metric | Measurement |
|---|---|---|
| Regional application availability | atlas_application_up | Fraction of observed samples equal to 1 |
| Database availability | atlas_database_up | Fraction of observed samples equal to 1 |
| Monitoring target availability | up | Fraction of scrape samples equal to 1 |

Application and database SLIs must be reported separately.
A healthy HTTP API does not prove database connectivity.

## 3. Proposed objectives

| Service indicator | Proposed objective | Window |
|---|---:|---|
| Regional application availability | 99.5% | 30 days |
| Database availability | 99.5% | 30 days |
| Monitoring target availability | 99.0% | 30 days |

These are initial design targets for the lab. They are not measured
results, contractual SLAs, or production guarantees. Revisit them after
collecting representative baseline data.

## 4. Error budget

Error budget = 1 - SLO target.

For a 30-day window:

- 99.5% objective: 0.5% error budget (216 minutes).
- 99.0% objective: 1.0% error budget (432 minutes).

These calculations describe the proposed objectives only.
They do not represent observed downtime.

## 5. Prometheus measurement examples

Use the controller exporter only. The recovery-gate exporter also
publishes application and database metric names, but its database value
of -1 means unknown and must not be mixed into the regional database SLI.

Per-region application availability over 30 days:

    avg by (region) (
      avg_over_time(atlas_application_up{job="atlas-controller"}[30d])
    )

Per-region database availability over 30 days:

    avg by (region) (
      avg_over_time(
        (atlas_database_up{job="atlas-controller"} == 0
         or atlas_database_up{job="atlas-controller"} == 1)[30d]
      )
    )

Controller scrape availability over 30 days:

    avg_over_time(up{job="atlas-controller"}[30d])

These are preliminary query examples, not validated SLO reports.
The database expression filters out values other than 0 and 1;
missing samples still require separate detection. Confirm metric
semantics, sample coverage, and regional series presence before
formal reporting. Current live queries returned three controller
series each for application and database metrics, all with value 1.

## 6. Existing alert coverage

The current alert rules include:

- AtlasApplicationDown
- AtlasBGPPeerDown
- AtlasDatabaseUnavailable
- AtlasControllerScrapeFailed
- AtlasReplicationLagWarning
- AtlasReplicationLagCritical
- AtlasRecoveryGateBlocked
- AtlasRecoveryGateReadyForHumanReview
- AtlasRecoveryGateExporterScrapeFailed

Application and database alerts use a 15-second pending duration.
Replication lag alerts use 30 seconds.

Alert thresholds are detection policies; they are not SLO definitions.

## 7. Operational interpretation

- Application availability and database availability are independent signals.
- BGP peer health is an infrastructure indicator, not an end-user SLO.
- Recovery-gate readiness means eligible for human review only.
- A recovery alert never authorizes automatic failover.
- All simulated regions share one physical development environment.
  These measurements do not establish geographic availability.

## 8. Measurement gaps

Before treating these objectives as operationally reliable:

1. Confirm metric labels and scrape coverage for every region.
2. Add detection for missing application and database time series.
3. Validate metric behavior during controlled outages.
4. Collect at least 30 days of representative samples.
5. Verify Prometheus retention covers the measurement window.
6. Document exclusions and maintenance periods.
7. Reassess targets using observed reliability and user impact.

## 9. Evidence policy

Never report an SLO percentage without:
- The exact PromQL expression.
- The measurement window.
- The query evaluation timestamp.
- The number of expected and observed samples.
- Missing-series and scrape-gap handling.

ATLAS currently has alerting and health metrics. A sustained,
validated SLO report is a separate deliverable.
