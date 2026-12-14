# ATLAS Kubernetes Operations Runbook

## Purpose
Deploy and inspect the regional API workloads in the ATLAS namespace.

## 1. Confirm cluster context
    kubectl config current-context
    kubectl get nodes -o wide

Verify the intended cluster before making changes.

## 2. Inspect deployment state
    kubectl get deployments,pods,services -n atlas -o wide
    kubectl get events -n atlas --sort-by=.lastTimestamp

## 3. Apply manifests
Review image references, secrets configuration and namespace settings
before applying:

    kubectl diff -f infra/kubernetes/atlas-regions.yaml
    kubectl apply -f infra/kubernetes/atlas-regions.yaml

## 4. Verify rollouts
    kubectl rollout status deployment/mumbai-api -n atlas
    kubectl rollout status deployment/singapore-api -n atlas
    kubectl rollout status deployment/frankfurt-api -n atlas

## 5. Troubleshoot
    kubectl describe pods -n atlas
    kubectl logs deployment/mumbai-api -n atlas --all-containers
    kubectl logs deployment/singapore-api -n atlas --all-containers
    kubectl logs deployment/frankfurt-api -n atlas --all-containers

Check readiness, liveness, Vault Agent injection, image availability,
resource limits and database connectivity.

## 6. Rollback

ATLAS uses Argo CD GitOps. Prefer reverting the Git commit that introduced
the problematic manifest or image change:

1. Identify the last known-good manifest and immutable image reference.
2. Revert the deployment change in Git.
3. Review the resulting manifest diff.
4. Push the revert and allow Argo CD to reconcile the desired state.
5. Verify deployment rollout status and regional API health.

For emergency break-glass recovery only, an authorized operator may use:

    kubectl rollout history deployment/mumbai-api -n atlas
    kubectl rollout undo deployment/mumbai-api -n atlas

A manual rollback may be overwritten by Argo CD reconciliation. Reconcile
the Git desired state immediately after emergency intervention.

Verify rollout status and API health after rollback.

## Safety
- Confirm cluster context before every deployment operation.
- Review manifest diffs before applying.
- Do not delete namespaces or persistent data as a troubleshooting shortcut.
- A successful rollout does not prove independent regional availability.
