# Runbook — outbox lag growing

**Status:** `Draft`. Never rehearsed. Do not present as tested.
**Severity:** SEV1
**Alert:** `OutboxLagGrowing` — the age of the oldest unpublished outbox row grew by more than 60s in 15 minutes and is above 5 minutes.
**SLO:** SLO-3, 99% of messages whose `recorded_at − occurred_at` is under 5s.

## What the alert means

The transactional outbox has rows written but not yet published. Two different
situations look similar on a graph and need different responses:

- **Large but flat** lag: the relay is slow. It is keeping up at a lower rate, or
  a burst happened and is draining.
- **Growing** lag: the relay has stopped. The backlog is not draining at all.

Only the second is this alert, and the rule is written to detect it by comparing
the current lag against its own value 15 minutes ago. This is the failure that
produces no user-visible error and simply makes every downstream consumer stale.

## Confirm it, do not trust it

```bash
# 1. Is the lag actually growing, or is the alert looking at one series that
#    reset? Compare now with 15 minutes ago directly.
kubectl exec -n aegis-platform deploy/prometheus -- \
  promtool query instant http://localhost:9090 'aegis_outbox_lag_seconds'

# 2. Is the relay running? The most common cause is that nothing is publishing.
kubectl get pods -n aegis-prod-sim -l app.kubernetes.io/component=worker
kubectl logs -n aegis-prod-sim deploy/aegis-worker --tail=100

# 3. Ground truth from the database: rows pending and the oldest one's age.
kubectl exec -n aegis-data deploy/postgresql -- psql -U aegis -d aegis -c \
  "select count(*), now() - min(created_at) as oldest_age from outbox where published_at is null;"
```

## Diagnose

| Observation | Likely cause | Then |
| --- | --- | --- |
| No worker pod, or it is crash-looping | the relay died | see `pod-crash-looping.md`; do not purge the outbox |
| Worker running, `pending` growing, no publish errors | publisher is blocked on NATS | check NATS reachability and the connection state |
| Worker running, publish errors in the log | broker rejecting, or auth/permission failure | read the error verbatim; a permission change is a config change |
| Rows growing fast, publish rate normal | producers outran the publishing rate | a burst, not a failure; confirm it is draining |
| Lag grew exactly when a deploy happened | new revision stopped the relay or changed the payload | revert the digest |
| `oldest_age` large but stable | a poison message blocking the queue head | inspect that row; do not skip it silently |

## What not to do

- **Do not delete or purge outbox rows** to make the alert stop. They are
  unpublished events, which means data loss that the downstream consumers never
  see as an error.
- **Do not publish the backlog by hand** with an ad-hoc script. If the relay is
  broken, the manual path will diverge from it in ordering and idempotency, and
  that divergence is discovered later, by the service that receives duplicates.
- **Do not scale the worker past what the database can serve.** The publisher and
  the outbox read share one pool with the API.

## Mitigate

1. **Restart or revert the relay** if it is down or revision-specific.
2. **Restore broker connectivity** if NATS is unreachable.
3. If the backlog is large but draining, let it drain and say so; do not intervene
   on a system that is recovering.

## Verify recovery

`aegis_outbox_lag_seconds` is falling and under 5s, the pending count is
decreasing over consecutive samples, and the freshness SLI (SLO-3) is back above
99%. The alert resolving is not the same as the backlog being cleared: confirm the
pending count reached zero.

## Follow-up

- How long were consumers stale, and did anything downstream act on stale data?
- Was the relay's own failure visible before the lag alert? If not, add the
  missing signal rather than shortening the alert window.
