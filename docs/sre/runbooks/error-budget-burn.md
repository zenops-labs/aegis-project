# Runbook — error budget burn

**Status:** `Draft`. Never rehearsed. Do not present as tested.
**Severity:** SEV1
**Alert:** `ServiceErrorBudgetBurn` — the 5m and 30m 5xx ratios both exceed 1.44% (14.4x the 99.9% target), sustained 2 minutes. `ServiceErrorBudgetBurnSlow` shares this runbook at 6x on the 30m window.
**SLO:** SLO-1, 99.9% availability over 30 days.

## What the alert means

The API is returning server errors faster than the design SLO allows. This is about *rate*, not a single failure: one failed request is not an incident.

## First five minutes

```bash
# Which endpoint and which status class?
# PromQL
sum(rate(http_server_requests_total{status=~"5.."}[5m])) by (route, status)

# Did something deploy recently?
argocd app history aegis-api        # or: kubectl rollout history deploy/aegis-api -n aegis-prod-sim

# Are pods restarting?
kubectl get pods -n aegis-prod-sim
kubectl get events -n aegis-prod-sim --sort-by=.lastTimestamp | tail -20
```

## Triage table

| Observation | Likely cause | Action |
| --- | --- | --- |
| Errors started at the same minute as a deploy | bad release | revert the digest commit |
| `5xx` concentrated on one route | that handler or its dependency | check the dependency below |
| All routes failing | dependency outage (DB, cache, NATS) or admission/network | check readiness and the dependency |
| Pods `CrashLoopBackOff` | config, missing secret, failed startup check | read `kubectl logs --previous` |
| Errors only on writes | database (pool, locks, disk) | check DB metrics and logs |
| Errors only on reads with cache enabled | cache misconfiguration (a cache failure should degrade, not 5xx) | treat as a bug: the fallback path is broken |

## The bug this runbook exists to catch

If a cache failure produces 5xx, the design is wrong (`docs/architecture/DATA_AND_MESSAGING.md` §5 says a cache error must be a miss). Fix the code; do not add a retry.

## Verify recovery

```bash
sum(rate(http_server_requests_total{status=~"5.."}[5m]))
# expected: trending to 0, and the error budget stops being consumed
```

## Record

- Time to detect, time to mitigate, time to recover.
- Which SLO was affected and how much budget was consumed.
- Whether the alert fired before or after a user would have noticed.

A runbook that is followed during a rehearsal and produces a different result is a runbook that needs fixing, not a rehearsal that needs repeating.
