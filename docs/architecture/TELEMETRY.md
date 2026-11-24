# Telemetry design

**Status:** Draft LLD, `Proposed`.

## 1. One route per signal

| Signal | Producer | Transport | Store | Query surface |
| --- | --- | --- | --- | --- |
| Metrics | app `/metrics`, node exporter, kube-state-metrics | scrape | Prometheus (short retention) | Grafana, PromQL |
| Traces | OTel SDK in both services | OTLP gRPC | Tempo (short retention) | Grafana, trace search |
| Logs | structured JSON stdout | container runtime → Fluent Bit → OTLP | Loki | Grafana, LogQL |
| Events | Kubernetes events | kube-state-metrics / event exporter | Prometheus or Loki | Grafana |
| Cost (later) | OpenCost, if approved | scrape | Prometheus | Grafana |

No duplicate pipeline. If a component writes logs to an agent *and* ships them from the pod, one of them is wrong.

## 2. Correlation

Every request gets a `trace_id` at the edge. That id is:

- in the W3C `traceparent` header propagated over REST and gRPC,
- in the event payload headers so a consumer continues the same trace,
- in every log line as `trace_id`,
- in error responses as a short opaque `request_id` (never a stack trace).

A learner must be able to take a `trace_id` from a Grafana log line and open the trace, and vice versa. That is the acceptance test for this design.

## 3. Cardinality and volume control

| Risk | Control |
| --- | --- |
| User IDs as label values | never; use exemplars or trace attributes instead |
| Full URLs as labels | route templates only (`/v1/shipments/{id}`) |
| Unbounded histogram buckets | default buckets, documented |
| Trace volume | head sampling at 100% for the lab (small), tail sampling only if volume demands |
| Log volume | no debug logging in the deployed environment; request bodies never logged |
| Retention | Prometheus 6 h, Tempo 24 h, Loki 24 h in the lab; disk caps enforced |
| Resource cost | requests and limits on every telemetry pod |

Every collector and store has explicit memory limits. A telemetry stack that can OOM the node is a reliability bug, not an observability feature.

## 4. Redaction

- Authorization headers, cookies, tokens and the `Idempotency-Key` value are never logged.
- Data classification for this project: synthetic only. No real personal data may enter the system, which is why redaction rules still exist — the habit is the lesson.
- Redaction is implemented in the collector, so one misconfigured service cannot leak.

## 5. Golden signals mapping

| Signal | Metric |
| --- | --- |
| Latency | `http_server_request_duration_seconds` histogram, p50/p95/p99 by route and status class |
| Traffic | `http_server_requests_total` |
| Errors | `http_server_requests_total{status=~"5.."}`, plus gRPC status codes |
| Saturation | CPU/memory per pod, DB pool in-use, consumer lag, queue depth |
| Dependency health | cache hit ratio, DB acquire time, NATS publish latency |

SLOs are defined in `docs/sre/SLO_SPEC.md`. They are computed from these metrics, not from a separate bespoke exporter.

## 6. Dashboards to build (not to buy)

1. Service overview: RED per service, one row per environment.
2. Dependency view: DB pool, cache hit ratio, NATS lag, upstream error rate.
3. Platform view: node saturation, pod restarts, quota usage, admission denials.
4. Cost view (later): CPU/memory per namespace, idle cost.

A dashboard that nobody uses is deleted. Each dashboard names the question it answers.

## 7. Alerts

Two alerts only at the milestone, both actionable and tested by firing them deliberately:

| Alert | Condition | Runbook |
| --- | --- | --- |
| `ServiceErrorBudgetBurn` | 5xx rate over 5 min above threshold against the design SLO | `docs/sre/runbooks/error-budget-burn.md` |
| `ConsumerLagHigh` | durable consumer pending messages above threshold for 10 min | `docs/sre/runbooks/consumer-lag.md` |

Page-style alerting is out of scope; there is no on-call. Alerts are proven to fire, which is the exercise.

## 8. Local vs cloud parity

The same collector config and the same dashboards must be used in both layers. Differences are only in storage endpoints and retention. Diverging configs destroy the point of practising locally.

## 9. Not included

Profilers (later, if justified), managed observability (cost), long-term retention, cross-cluster federation, and any vendor agent.
