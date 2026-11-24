# Runbook — readiness flapping

**Status:** `Draft`. Never rehearsed. Do not present as tested.
**Severity:** SEV2
**Alert:** `PodReadinessFlapping` — more than four readiness transitions in 15 minutes, currently not ready.

## What the alert means

The pod is up but keeps leaving and rejoining the `Service` endpoints. It is not
crashing, so no crash-loop alert fires, and it is not fully down, so health checks
at a coarse interval can miss it entirely.

The effect is traffic served by an unpredictable subset of replicas, which looks
like intermittent errors from the client's side and like a perfectly healthy pod
from `kubectl get pods` taken at the wrong moment.

## Confirm it, do not trust it

```bash
# 1. Watch the readiness transitions rather than sampling once.
kubectl get pod -n aegis-prod-sim -l app.kubernetes.io/name=aegis-api \
  -o jsonpath='{range .items[*]}{.metadata.name}{"\t"}{.status.conditions[?(@.type=="Ready")].status}{"\n"}{end}' \
  --watch

# 2. What the readiness probe actually returns, and how long it takes. A probe
#    whose latency sits at its own timeout flaps on its own.
kubectl exec -n aegis-prod-sim deploy/aegis-api -- \
  curl -s -o /dev/null -w '%{http_code} %{time_total}\n' http://localhost:8080/readyz

# 3. Which dependency the readiness check is failing on.
kubectl logs -n aegis-prod-sim deploy/aegis-api --tail=200 | grep -i 'ready\|health'
```

## Diagnose

| Observation | Likely cause | Then |
| --- | --- | --- |
| `/readyz` latency close to `timeoutSeconds` | the readiness handler does real I/O and races its own timeout | this is a design bug in the probe, fix the handler or the timeout |
| `503` alternating with `200` | a dependency intermittently refusing connections (pool exhaustion, DNS, NATS reconnect) | check that dependency, not the API |
| Flapping only during a load test | pool exhaustion under load | see `api-high-latency.md`; the pool is the shared cause |
| Flapping began with a deploy | the new revision's readiness is stricter or broken | revert the digest |
| One pod only, with `restartCount 0` | that pod's network path is broken | delete the pod and confirm it is a one-off, do not adopt it as a habit |

## The distinction that matters

**Readiness may check dependencies. Liveness must not.** If the liveness probe
were also checking Postgres, a database outage would restart every pod and turn a
recoverable degradation into an outage that outlives the database's own recovery.
If you find a liveness probe reaching a dependency, that is the bug causing this
alert: fix it in Git.

## Mitigate

1. **Stabilise the dependency** if it is intermittently available.
2. **Revert the deploy** if the flap is revision-specific.
3. **Raise the readiness `failureThreshold`** only if the dependency's own
   recovery is genuinely slower than the current budget, and record why. Raising
   it to hide flapping keeps the pod in endpoints while it cannot serve, which is
   worse than removing it.

## Verify recovery

Ready transitions stop for two alert windows, endpoint count matches replica
count, and the client-visible error rate is back to baseline.

## Follow-up

- Should readiness check this dependency at all? A pod that cannot serve reads
  because the cache is down is still able to serve writes, and readiness is a
  single boolean for both.
