# ATLAS Regional API Demo

## Scope

This demo validates three regional API instances through Docker Compose.
It is a regional API smoke test, not proof of geographically independent
multi-region availability.

## Prerequisites

- Docker Engine and Docker Compose
- curl
- Bash

## Start the regional APIs

From the repository root:

    docker compose up -d --build

Check container status:

    docker compose ps

## Run validation

    ./scripts/validate-regional-apis.sh

The validator checks:
- HTTP health endpoint for each region.
- Region identity returned by each API.
- Database health endpoint response, reported separately.

## Regional endpoints

| Region | Local URL |
|---|---|
| Mumbai | http://localhost:18081 |
| Singapore | http://localhost:18082 |
| Frankfurt | http://localhost:18083 |

## Useful endpoints

| Endpoint | Purpose |
|---|---|
| /health | API health |
| /region | Regional identity |
| /db/health | Database health response |
| /version | API version information |

## Troubleshooting

    docker compose ps
    docker compose logs --tail=100
    curl -i http://localhost:18081/health

## Validation boundaries

A successful API smoke test proves that the tested API endpoints respond
and report the expected region identity at validation time.

It does not prove:
- Independent geographic failure domains.
- Independent regional database paths.
- PostgreSQL replication health or successful database failover.
- Production-grade secrets management.
- End-to-end disaster recovery.
