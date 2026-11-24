# ADR-0010 — Observability stack and what it must let someone prove

- **Status:** Accepted
- **Date:** 2026-11-25
- **Deciders:** owner instruction, 2026-11-25 ("monitoring must be there, observerbility")
- **Requirements:** R-013, R-017
- **Related:** ADR-0009 (Hubble flows), `docs/sre/SLO.md`

## Context

The milestone requires correlated logs, metrics and traces. The failure mode this ADR exists to prevent is a telemetry stack that is all dashboards and no answer: it renders graphs the moment things work and goes blind at the moment someone needs it.

The memory constraint is the same as ADR-0009. A full Prometheus + Loki + Tempo + Grafana + Alertmanager stack does not fit alongside Cilium on a 7.9 GiB guest unless retention and resource use are bounded deliberately.

## Decision

1. **Three signals, one correlation key.** Metrics by Prometheus, logs by Loki, traces by Tempo. Grafana is the single query surface. The correlation key is the trace id, and it must be findable in all three from one request.
2. **Bounded retention, stated numerically.** Prometheus 6h, Loki 24h, Tempo 24h, with explicit volume caps. A retention window that is not written down is a rollout risk, not a setting.
3. **Alerts are symptom-based and few.** Alert on SLO burn and on the specific failures this project can actually induce: elevated 5xx, p99 latency, pod crash-looping, readiness flapping, outbox lag growth, and a failed GitOps sync. No alert on CPU percentage.
4. **Every alert names its runbook.** An alert without a runbook is an interruption with no next step.
5. **OpenTelemetry Collector as the single ingress for application telemetry**, so the services do not each talk to three backends.
6. **Dashboard-as-code.** Grafana dashboards are JSON committed to `aegis-gitops`, not clicked into existence. A dashboard that exists only in a UI cannot be reviewed or restored.

## Consequences

**Positive**

- One trace id tying a slow request to its log lines and its metrics is the concrete proof that the stack works.
- Symptom-based alerting avoids the alert-fatigue failure that teaches nothing.

**Negative**

- Short retention means an incident investigated the next day has no data. This is an accepted laboratory trade-off and is stated in the case study.
- Four new components plus Cilium on one laptop is genuinely tight; the staging order matters more than the component list.

## Validation

A single request must produce: a trace findable in Tempo, log lines in Loki carrying the same trace id, and a metric series that moved. Then one induced failure must fire its alert and route to the named runbook. Both are binary checks.

## What this does not decide

Long-term remote storage, multi-cluster observability, or OpenCost (still deferred by D-107).
