# Runbook — pod crash-looping

**Status:** `Draft`. Never rehearsed. Do not present as tested.
**Severity:** SEV1
**Alert:** `PodCrashLooping` — more than two container restarts in 10 minutes, sustained 5 minutes.

## What the alert means

A container cannot stay running. Restart counts are cumulative, so the rule uses
`increase()`: two restarts in ten minutes is a loop, while a single restart after
a node event is not.

This is a page because the pod is not serving and the replica count is silently
lower than the manifest says.

## Confirm it, do not trust it

```bash
# 1. Ground truth: restart counts and reasons from the API, not from metrics.
kubectl get pods -n aegis-prod-sim -o wide
kubectl get pods -n aegis-prod-sim \
  -o custom-columns='POD:.metadata.name,RESTARTS:.status.containerStatuses[*].restartCount,REASON:.status.containerStatuses[*].lastState.terminated.reason,EXIT:.status.containerStatuses[*].lastState.terminated.exitCode'

# 2. The previous container's log. `--previous` is the whole point: the current
#    one has just started and has nothing to say about the crash.
kubectl logs -n aegis-prod-sim deploy/aegis-api --previous --tail=100

# 3. Why the kubelet killed it: OOMKilled, Error, Completed, or a probe.
kubectl get events -n aegis-prod-sim --sort-by=.lastTimestamp \
  --field-selector reason=BackOff | tail -20
```

## Diagnose

| Exit code / reason | Likely cause | Then |
| --- | --- | --- |
| `OOMKilled` (137) | limit too low, or a leak | compare usage against the limit; the fix is the leak, not a larger limit |
| `Error` (1) | config, missing env, failed migration | read `--previous`; the first fatal line is the cause |
| `Completed` (0) repeatedly | a process that should not exit, or a wrong command | check the entrypoint override |
| `CrashLoopBackOff` with no log output | the binary never started; missing library or wrong architecture | `kubectl describe pod`, check the image digest and platform |
| Readiness/liveness probe failures | the probe is wrong, not the app | see `readiness-flapping.md`; a liveness probe that calls a dependency causes exactly this |
| Started at the same minute as a deploy | bad release | revert the digest commit |

## Mitigate

1. **Revert the digest** if the loop began with a rollout. This is the reliable
   action and it is measured against SLO-4's two-minute rollback target.
2. **Fix the configuration** if the cause is a missing env var or secret
   reference. Correct it in Git, not with `kubectl set env` — a manual fix is
   drift that the next sync reverts, usually during the same incident.
3. **Do not raise the memory limit to stop an OOM loop** without identifying the
   growth. It converts a crash into a slower crash and moves the failure to the
   node, where it takes healthy neighbours with it.

## Verify recovery

Restart count stops increasing over two alert windows, pods are `Running` with
`READY 1/1`, and `Service` endpoints list a pod again.

## Follow-up

- Was the crash visible to a user? Check whether readiness removed the pod
  before it started failing requests.
- If the process could not start at all, the pipeline that built it should have
  caught it; record why it did not.
- Postmortem required for any SEV1, within 48 hours.
