# SLO specification

**Status:** `Proposed`. These are **design targets**, not observed performance. No measurement exists yet.
**Warning:** a four-day lab cannot validate a 30-day SLO. Every number here is a hypothesis with a designed experiment attached.

## 1. Definitions

| Term | Meaning here |
| --- | --- |
| SLI | A measured ratio of good events to valid events |
| SLO | A target for an SLI over a window |
| Error budget | `1 − SLO`, expressed in events and in minutes |
| Valid event | in scope of the SLI, per the exclusions below |
| Window | a rolling window; for the lab, a short window with an explicit "insufficient data" caveat |

## 2. Service-level indicators

### SLO-1 — API availability

| Property | Value |
| --- | --- |
| SLI | `1 − (5xx responses + connection failures) / valid requests` over `GET /v1/shipments/{id}`, `POST /v1/shipments` |
| Target | **99.9%** over 30 days (design target) |
| Valid events | requests reaching the API process |
| Exclusions | synthetically injected failures during an approved experiment, client 4xx, requests rejected by authentication |
| Data source | `http_server_requests_total` from the API's `/metrics`, scraped by Prometheus |
| Lab proxy | 99.9% over a 10-minute steady-state run cannot prove the 30-day figure; it can only prove the instrument works |
| Owner | reliability lead for the day |

### SLO-2 — Read latency

| Property | Value |
| --- | --- |
| SLI | proportion of `GET /v1/shipments/{id}` served under 200 ms at the server |
| Target | **95%** under 200 ms at 50 rps |
| Exclusions | cold start, cache-warm ramp-up (reported separately, not hidden) |
| Data source | request duration histogram, p95 |
| Note | measured at the server, not the client. Client-observed latency includes the port-forward and the laptop, which is not the platform's fault but must be stated |

### SLO-3 — Event processing freshness

| Property | Value |
| --- | --- |
| SLI | proportion of durable-consumer messages whose `recorded_at − occurred_at` is under 5 s |
| Target | **99%** under 5 s |
| Exclusions | deliberate backlog experiments |
| Data source | consumer lag metric plus the event timestamps in the database |
| This is the SLI most teams forget | it is the one that shows whether the asynchronous path actually works |

### SLO-4 — Recovery

| Property | Value |
| --- | --- |
| SLI | time from pod deletion to readiness, and time from bad rollout to a healthy revision |
| Target (design) | pod recovery **< 60 s**, rollback **< 2 min** |
| Measurement | real timestamps from an experiment, not a stopwatch guess |

### SLO-5 — Data durability (design only)

| Property | Value |
| --- | --- |
| Target (design) | RPO **< 15 min**, RTO **< 30 min** |
| Status | **Cannot be demonstrated locally.** Local Postgres has no snapshot/restore path equivalent to RDS. Demonstration requires Layer 3 and is a G4 task |

## 3. Resource targets

| Target | Value | How measured | Status |
| --- | --- | --- | --- |
| Idle RSS per service | < 64 MiB | container memory working set after 10 min idle | Not measured |
| CPU at 50 rps per service | < 0.5 vCPU | k6 + Prometheus rate | Not measured |
| Local stack total memory | fits in 8 GiB | `docker stats` + node metrics | Not measured |
| Cost per 1,000 successful requests (cloud, estimated) | derived in `docs/finops/COST_MODEL.md` | arithmetic from a measured hourly cost | Not measured |

## 4. Error budget policy

For the lab, the policy is deliberately simple and honest:

1. If the budget would be exhausted within the experiment window, stop and investigate before adding load.
2. A failure experiment that consumes budget is expected and must be labelled as such, not excluded silently.
3. "Excluded traffic" is only legitimate for traffic the SLO was never about. It is never used to make a number look better.

## 5. What would make these SLOs real

- 30 days of continuous measurement with no gap.
- A traffic model that reflects a real user mix, not a single endpoint.
- Alerting that fired during a genuine incident, with a human response.
- A postmortem that changed a design decision.

None of these exist in a four-day lab. The case study must say so.

## 6. Reporting format

Every SLO report includes: window, request count, error count, budget consumed, the query used, the dashboard link, and the caveat list. A number without its query is not evidence.
