# Runbook — consumer lag high

**Status:** `Draft`. Never rehearsed. Do not present as tested.
**Severity:** SEV2
**Alert:** `ConsumerLagHigh` — durable consumer pending messages above 1000 for 10 minutes.
**SLO:** SLO-3, 99% of messages whose `recorded_at − occurred_at` is under 5s.

## What it means

Events are being produced faster than the consumer processes them, or the consumer is stuck. Lag alone is not a failure; unbounded lag is.

## First five minutes

```bash
# JetStream consumer state
kubectl exec -n aegis-data deploy/nats-box -- \
  nats consumer info AEGIS aegis-shipment-worker

# Is the consumer running at all?
kubectl get pods -n aegis-prod-sim -l app=aegis-worker
kubectl logs -n aegis-prod-sim deploy/aegis-worker --tail=100

# Is the downstream slow?
# PromQL
histogram_quantile(0.95, sum(rate(db_client_query_duration_seconds_bucket[5m])) by (le))
```

## Triage

| Observation | Likely cause | Action |
| --- | --- | --- |
| No consumer pod | crashed or scaled to zero | check logs, restart, investigate crash |
| Consumer running, `pending` growing, `ack_pending` high | slow handler or blocked downstream | check DB latency and any lock waits |
| Redeliveries climbing | handler failing repeatedly | read the error, fix, expect redelivery |
| Producer rate spiked | a load test or a retry storm | check whether retries are unbounded — they should not be |
| Consumer stopped after an error | poison message | let it reach the dead-letter subject, inspect, do not skip silently |

## Do not do this

- Do not purge the stream to make the alert stop. That destroys the evidence and the data.
- Do not raise `max_deliver` to hide a failing handler.
- Do not scale the consumer past what the database can serve; lag will turn into pool exhaustion.

## Verify recovery

`pending` below threshold and trending down, `ack_pending` near zero, no new redeliveries, and the freshness SLI (SLO-3) back under 5 s.

## Follow-up

If the backlog was caused by a burst, decide whether the answer is more consumer concurrency (bounded), a faster handler, or an admission control on the producer. Write the decision down; "we scaled it" is not a design.
