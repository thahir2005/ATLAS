# Experiment 20: Application-Level Vault Secret Consumption

## Objective
Integrate HashiCorp Vault with the ATLAS regional API so that the application reads database credentials from a Vault Agent rendered secret file at startup, rather than storing credentials in Kubernetes manifests or the container image.

## Architecture
- Vault KV v2 stores the lab database credentials at `atlas/data/database`.
- Kubernetes authentication uses the `atlas-api` Vault role.
- The role is restricted to the `default` service account in the `atlas` namespace.
- Vault Agent Injector adds a sidecar to the Frankfurt API pod.
- A projected Kubernetes service-account token uses the `vault` audience.
- Vault Agent renders the secret to `/vault/secrets/db-creds`.
- The regional API reads the file using `ATLAS_DB_CREDENTIALS_FILE`.

## Implementation
The Go regional API was updated to:
1. Read the credentials file configured by `ATLAS_DB_CREDENTIALS_FILE`.
2. Parse username, password and environment fields.
3. Reject missing or invalid required fields.
4. Fail startup when the credential file is configured but unavailable or invalid.
5. Log only the username and environment, never the password.

The Frankfurt Kubernetes Deployment was updated with Vault injection annotations, a projected service-account token volume and the credentials-file environment variable.

## Validation Results

| Check | Result |
|---|---|
| Vault Kubernetes authentication | Successful |
| Vault Agent sidecar injection | Successful |
| Vault Agent authentication | Successful |
| Secret template rendering | Successful |
| Application credential-file loading | Successful |
| Password excluded from application logs | Verified |
| Frankfurt `/health` endpoint | Healthy |
| Frankfurt pod containers | 2/2 Running |
| Mumbai Deployment | 1/1 Ready |
| Singapore Deployment | 1/1 Ready |
| Frankfurt Deployment | 1/1 Ready |
| Argo CD | Synced / Healthy |

Application log confirmed:
`Vault credentials loaded successfully: username=atlas_app environment=development`

The Frankfurt health endpoint returned `status: healthy`.

No secret password was included in logs or this report.

## Troubleshooting and Resolution

### 1. Injector TLS certificate errors
The Vault injector initially reported TLS handshake errors from the Kubernetes API server. Because the webhook used `failurePolicy: Ignore`, pods could be admitted without the Vault Agent sidecar.

The injector was restarted so its automatic TLS handler could generate a fresh CA and certificate bundle.

### 2. Injector scheduling deadlock
The single-node Kind cluster could not schedule a replacement injector because of required pod anti-affinity.

For this local lab, the injector Deployment was changed to preferred anti-affinity and its rolling-update strategy was adjusted to allow the old pod to terminate before scheduling the replacement.

The new injector became Ready and received its updated certificate bundle.

### 3. Frankfurt pod recreation
Only the failed Frankfurt pod was deleted. Its ReplicaSet created a replacement, and the new pod received both `regional-api` and `vault-agent` containers.

Vault Agent authenticated, rendered the secret, and the application successfully loaded the credentials.

### 4. Argo CD digest drift
Kyverno's `mutateDigest: true` changed the live image references from tags to digest-pinned references. Argo CD therefore reported the three regional Deployments as OutOfSync.

The verified image digest was added to all three GitOps manifest references:
`sha256:e1a5aaa37d33f718c12644b3852aa351c1dd151d3c416cf2df6068c26d3e8be1`

The manifest change was committed and pushed. Argo CD returned to Synced / Healthy.

## Security Observations
- Credentials are retrieved at runtime through Vault Agent.
- The Vault policy grants read access only to the required database secret path.
- Kubernetes authentication uses an audience-specific projected token.
- The application does not log the password.
- Signed container image admission enforcement remains enabled.
- Regional image references are pinned to the verified digest.

## Limitations
- This experiment validates secret retrieval and application-level loading; it does not establish a PostgreSQL connection.
- The application loads credentials at startup. Automatic secret rotation and application reload are not implemented.
- The Vault server uses development mode with in-memory storage. This is a lab configuration, not production storage.
- Vault injection was enabled for Frankfurt as a canary; Mumbai and Singapore were not converted in this experiment.
- The Kind cluster is single-node and does not represent independent physical regions.
- Injector scheduling and rollout changes were applied to the local lab Deployment and should be made persistent in Helm configuration before a fresh production-style installation.

## Conclusion
Experiment 20 successfully demonstrated application-level consumption of Vault-managed credentials through Kubernetes authentication and Vault Agent injection. The Frankfurt API loaded the rendered credentials without exposing the password, remained healthy, and all three regional Deployments returned to Ready. Argo CD finished Synced / Healthy after the image digest references were aligned.

