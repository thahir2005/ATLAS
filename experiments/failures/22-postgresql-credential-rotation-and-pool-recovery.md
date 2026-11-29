# Experiment 22: PostgreSQL Credential Rotation and Connection Pool Recovery

**Date:** 29 November 2026  
**Status:** PASSED

## 1. Objective

Integrate PostgreSQL connection pooling into the ATLAS regional API and demonstrate automatic connection-pool replacement when database credentials rotate in HashiCorp Vault, without restarting the application.

## 2. Architecture

- Application: Frankfurt regional API
- Database: PostgreSQL 16
- Database primary: Singapore (`10.10.2.1:5432`)
- Database: `atlasdb`
- Database role: `atlas_app`
- Secret manager: HashiCorp Vault KV v2
- Secret path: `atlas/data/database`
- Connection pool: pgxpool (pgx v5)
- Secret refresh: Vault Agent template, 10-second interval
- Application credential polling: 2 seconds

The local Kind cluster reaches PostgreSQL through a temporary TCP relay in the Colima VM. This is a lab networking arrangement, not a production network architecture.

## 3. Implementation

Added `services/region-api/database_pool.go`.

The implementation:
1. Reads database connection settings from environment variables.
2. Builds a PostgreSQL connection pool using the current Vault credentials.
3. Pings the new pool before accepting it.
4. Retains the existing pool if the replacement connection fails.
5. Atomically swaps the pool after successful validation.
6. Closes the previous pool after the replacement succeeds.
7. Exposes `/db/health` to verify an actual database connection.

The pool is configured with a maximum of four connections and a four-second connection timeout. The initial pool validation uses a six-second context timeout.

The credential watcher detects changed Vault credentials and attempts pool replacement. Failed replacement attempts retain the existing pool and can be retried.

## 4. Credential Rotation Procedure

1. Confirmed Vault secret version 2 and a healthy Frankfurt database connection.
2. Generated a new random password without printing or exposing it in command output.
3. Updated the Vault KV v2 database secret, advancing it to version 3.
4. Updated the `atlas_app` PostgreSQL role password on the Singapore primary.
5. Allowed Vault Agent to render the updated credentials.
6. Allowed the Frankfurt application watcher to detect the change.
7. Verified that the application authenticated and established a replacement connection pool.

The old application pool remained available while the replacement credentials were being applied.

## 5. Verification Results

| Check | Observed result |
|---|---|
| Vault KV version | Advanced from 2 to 3 |
| Credential refresh | Confirmed in application logs |
| PostgreSQL connection | Healthy |
| `/db/health` | HTTP 200 |
| Database status | `connected` |
| Frankfurt pod UID | Unchanged |
| Regional API restarts | 0 |
| Vault Agent restarts | 0 |

Observed application log:

`Vault credentials loaded or refreshed: username=atlas_app environment=development`

Observed health response:

`{"status":"healthy","database":"connected",...}`

The Frankfurt pod UID remained:

`cd1086f8-a459-4b3b-a7c3-fade8ff19d70`

Both containers reported zero restarts after rotation.

## 6. Result

**PASS**

The Frankfurt application detected the updated Vault credentials, authenticated to PostgreSQL using the rotated credential, and maintained a healthy connection pool without restarting its pod.

This validates application-level credential refresh and connection-pool recovery, rather than only secret-file rendering.

## 7. Security and Operational Limitations

- TLS is explicitly disabled for this local PostgreSQL lab connection because the lab PostgreSQL endpoint does not accept TLS. Production deployments must use verified TLS.
- Vault is running in development mode with in-memory storage. This is not production secret storage.
- The PostgreSQL relay and all simulated regions share the same Colima host; they are not independent physical failure domains.
- This experiment validates the Frankfurt application integration, not simultaneous pool rotation across all regions.
- The experiment does not establish production-grade zero-downtime guarantees under every failure condition.
- The temporary relay must be replaced with a properly secured network design for production.

## 8. Conclusion

ATLAS successfully demonstrated Vault-driven PostgreSQL credential rotation with application-level connection-pool replacement. The Frankfurt API reauthenticated using the new credential while retaining its pod identity and zero container restarts.
