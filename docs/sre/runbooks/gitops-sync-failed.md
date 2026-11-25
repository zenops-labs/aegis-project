# Runbook — GitOps sync failing

**Status:** `Draft`. Never rehearsed. Do not present as tested.
**Severity:** SEV1
**Alert:** `GitOpsSyncFailed` — the desired state for an application has not converged for 10 minutes.

## What the alert means

Git no longer describes the cluster. Either the controller cannot apply the
manifests, or it cannot reach the cluster, or a manifest is invalid and is being
rejected.

This is critical even when every service is healthy right now, for one reason:
every other alert may now be describing a state that no commit explains. Until
the sync is restored, "what changed" has no answer.

## Confirm it, do not trust it

```bash
# 1. The controller's own view of the application. The condition and the message
#    are the finding; do not summarise them from memory.
kubectl get application -n aegis-platform -o wide

# 2. The controller's log for the failing revision, with the admission or API
#    error verbatim.
kubectl logs -n aegis-platform deploy/argocd-application-controller --tail=200 \
  | grep -i -A5 'sync.*fail\|error'

# 3. Diff the cluster against Git before changing anything. This separates "the
#    controller is broken" from "the manifests are invalid".
kubectl diff -k aegis-gitops/overlays/prod-sim
```

Record the difference between the commit the controller has and the commit HEAD
points at. A controller stuck on an old revision is a different fault from one
failing on the current revision.

## Diagnose

| Observation | Likely cause | Then |
| --- | --- | --- |
| `ComparisonError`, cannot reach cluster | controller permissions or API outage | check the controller's service account and the API server |
| `SyncFailed` with an admission error | a policy denied the manifest | read the denial; fix the manifest, never disable the policy |
| `SyncFailed` with an invalid-manifest error | YAML or schema error in the change | fix in Git; the render should have caught it |
| Pod stuck in `ImagePullBackOff` after sync | a digest that does not exist or is not published | see `pod-crash-looping.md`; the sync itself is working |
| Sync succeeded, resources not healthy | the sync is fine, the workload is not | this alert should not have fired; check the health assessment |
| Controller pod crash-looping | controller itself is down | treat as its own incident; sync is paused for every application |

## Mitigate

1. **Revert the offending commit in Git.** The controller then converges on the
   previous state, which is the same path a normal promotion takes.
2. **Do not `kubectl apply` the manifests by hand** to unblock a sync. It makes
   the cluster match Git temporarily and leaves the controller's failure
   unexplained, which the next sync discovers at a worse moment.
3. **Do not delete the Application resource.** It is the record of what the
   controller believes and it is the evidence for this runbook.

Note that active silences live in Alertmanager's `emptyDir` and do not survive its
restart. If you silence this alert through a long incident, expect to re-create
the silence if the pod moves.

## Verify recovery

The application reports `Synced` and `Healthy`, and `kubectl diff -k` for the
overlay returns no differences. "Sync succeeded" alone is not evidence that the
cluster converged.

## Follow-up

- Why did an invalid manifest reach `main`? The render and validation step
  (`tools/verify-observability.sh`, `make validate`) should have caught it; if it
  could, that is the bug.
