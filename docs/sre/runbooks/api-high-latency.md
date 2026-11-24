# Runbook — API p99 latency above the SLO

**Status:** `Draft`. Never rehearsed. Do not present as tested.
**Severity:** SEV2
**Alert:** `AegisApiHighLatency` — p99 server-side latency above 1s for 10 minutes on shipment reads.
**SLO:** SLO-2, 95% of `GET /v1/shipments/{id}` under 200ms at 50 rps.

## What the alert means

The slowest 1% of shipment reads have taken longer than one second for ten
minutes. This is the tail, not the average: a p99 alert means at least one user
in a hundred waited a second, while most were fast.

It is a warning, not a page. Nothing is broken yet; the SLO is at risk if it
continues.

## Confirm it, do not trust it

```bash
# 1. The alert's own query, per route. If this is flat and low, the alert is
#    wrong and that is the finding.
kubectl exec -n aegis-platform deploy/prometheus -- \
  promtool query instant http://localhost:9090 \
  'histogram_quantile(0.99, sum by (le, route) (rate(http_server_request_duration_seconds_bucket[5m])))'

# 2. Is the cause inside the service or past it? Compare its own handler time
#    with its dependency wait.
kubectl exec -n aegis-platform deploy/prometheus -- \
  promtool query instant http://localhost:9090 \
  'sum by (app) (rate(db_client_query_duration_seconds_sum[5m])) / sum by (app) (rate(db_client_query_duration_seconds_count[5m]))'

# 3. Is the cache doing its job? A hit ratio that fell as latency rose names the
#    cause rather than the symptom.
kubectl exec -n aegis-platform deploy/prometheus -- \
  promtool query instant http://localhost:9090 \
  'sum by (app) (rate(cache_hits_total[5m])) / clamp_min(sum by (app) (rate(cache_lookups_total[5m])), 0.001)'
```

## Diagnose

| Observation | Likely cause | Confirm with | Then |
| --- | --- | --- | --- |
| One route slow, others flat | that handler; a missing index or an N+1 | per-route p99 from command 1 | read the trace for that route (`request-latency` dashboard) |
| All routes slow, DB query time up | pool saturation or a slow query | command 2, plus DB `pg_stat_activity` | see `docs/architecture/DATA_AND_MESSAGING.md` §5; do not raise the pool blindly |
| Cache hit ratio collapsed | cache down, evicting, or a key-scheme change | command 3 | a cache failure must degrade to a miss, not to latency |
| Latency climbed with request rate only | saturation | `service-overview` request rate | this is the load test, not an incident; note it in the experiment record |
| Flat latency, alert firing | the alert or its window is wrong | command 1 | fix the rule; an alert nobody trusts trains people to ignore the next one |

## Mitigate

1. **Revert the last change** if latency moved within minutes of a deploy. The
   digest revert in Git is the first tool, not the last.
2. **Shed load** if this is an experiment running past its plan: stop k6.
3. **Restart a pod** only if one replica is far worse than the others, and say so
   in the incident record; a restart that fixes it hides a cause you still do not
   know.

Do not add a cache in front of the query during an incident. That is a design
change being made at the worst moment.

## Verify recovery

The same query from command 1, with p99 back under the alert threshold and
falling. Confirm that the SLO-2 ratio — proportion of reads under 200ms — is
back above 95%, because p99 can be normal while p50 is degrading.

## Follow-up

- Which route, and was it always slow or did it regress?
- If p99 is high at low load, the problem is a query shape, not capacity.
- Record the trace id of one slow request as the evidence.

## Cost note

No mitigation here costs money. Scaling replicas locally is capped by the
namespace quota and does not change billing.
