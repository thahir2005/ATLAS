# Experiment 21: Vault Secret Rotation Without Application Restart

## Objective
Demonstrate that the ATLAS regional API can detect updated Vault-managed credentials and reload them into application memory without restarting the application or Kubernetes pod.

## Architecture
- HashiCorp Vault KV v2 stores credentials at `atlas/data/database`.
- Kubernetes authentication uses the `atlas-api` Vault role.
- Vault Agent Injector provides the Frankfurt API pod with a rendered secret file.
- Vault Agent static secret rendering interval: 10 seconds.
- Application credential polling interval: 2 seconds.
- The API reads credentials from `/vault/secrets/db-creds`.

## Implementation
The regional API was enhanced to:
1. Read credentials from the configured Vault-rendered file.
2. Validate username, password and environment.
3. Poll the file every two seconds.
4. Replace in-memory credentials only when valid updated values are available.
5. Retain the last valid credentials if a refresh fails.
6. Log credential refresh events without exposing passwords.

The Frankfurt Deployment was configured with the Vault Agent rendering interval and reduced Vault Agent CPU request to 50m for the local Kind environment.

## Experiment Procedure
1. Recorded the Frankfurt pod UID and application restart count.
2. Confirmed the initial Vault credential load.
3. Updated the dummy lab password in Vault KV v2.
4. Verified that Vault secret version increased from 1 to 2.
5. Waited for Vault Agent rendering and application polling.
6. Checked application logs for the credential refresh event.
7. Compared the pod UID and restart count before and after rotation.

## Results

| Validation | Result |
|---|---|
| Vault secret update | Successful |
| Vault KV version | 1 to 2 |
| Vault Agent rendering | Successful |
| Application refresh event | Confirmed |
| Frankfurt pod UID | Unchanged |
| Application restart count | 0 before and after |
| Frankfurt pod containers | 2/2 Running |

Application log:
`Vault credentials loaded or refreshed: username=atlas_app environment=development`

The password was not printed in the application logs or experiment output.

## Troubleshooting
The first rollout attempt encountered insufficient CPU on the single-node Kind cluster.

The Vault Agent sidecar requested 250m CPU. Its request was reduced to 50m through the Frankfurt Deployment annotation while retaining its CPU limit.

The Frankfurt replacement pod then became Ready.

Kyverno's signature policy mutated image references to include the verified digest. All three regional GitOps image references were pinned to that digest to restore Argo CD synchronization.

Final Argo CD state before the rotation test: Synced / Healthy.

## Security Observations
- Credentials remain managed by Vault rather than embedded in the container image.
- The application logs do not expose passwords.
- Invalid refreshes do not overwrite the last valid in-memory credentials.
- Signed image admission enforcement remains enabled.
- The experiment uses dummy lab credentials.

## Limitations
- This validates credential retrieval and in-memory reload, not a real PostgreSQL connection or authentication using the rotated password.
- The application does not yet implement database connection-pool replacement or verify that a downstream database accepts the new credentials.
- Vault runs in development mode with in-memory storage.
- Vault injection is enabled only for Frankfurt as a canary.
- The Kind cluster is a single-node local environment, not independent physical regions.
- This experiment does not validate production-grade secret rotation, revocation or rollback.

## Conclusion
Experiment 21 successfully demonstrated Vault secret rotation and application-level credential reload without restarting the Frankfurt API pod. Vault KV advanced to version 2, the application logged a successful credential refresh, and the pod UID and application restart count remained unchanged.
