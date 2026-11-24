# Experiment plan

**Status:** `Proposed`. Nothing has been executed.
**Rules:** one variable at a time; state the hypothesis before running; record the command, the raw output path and the abort condition; stop on a safety condition, not on an inconvenient result.

## E-0 — Baseline footprint (prerequisite for everything)

| Property | Value |
| --- | --- |
| Hypothesis | the always-on local stack fits in 8 GiB of container memory without swap thrash |
| Method | create k3d cluster, install components one at a time, record `docker stats --no-stream` and node `kubectl top` after each step; 5 minutes of stability before each reading |
| Abort | laptop becomes unresponsive, or swap usage exceeds 2 GiB |
| Evidence | table of component → RSS, plus the derived profile split (full/lite) |
| Learning | where the memory actually goes; how quickly a "small" platform stack becomes 6 GiB |

## E-1 — Load baseline (k6)

| Property | Value |
| --- | --- |
| Hypothesis | the API sustains 50 rps of `GET /v1/shipments/{id}` at p95 < 200 ms with cache enabled, on the lite profile |
| Method | seeded data set (10k shipments), ramp 0→50 rps over 60 s, steady 10 min, then 50→0; three repetitions |
| Metrics | p50/p95/p99, error rate, CPU and memory per pod, DB pool saturation, cache hit ratio |
| Abort | error rate > 5% for 60 s, or a node above 90% memory |
| Evidence | k6 summary JSON, Grafana snapshot, the exact k6 script |
| Learning | the difference between server latency and client latency; why p99 and p50 tell different stories |

## E-2 — Cache disabled (one variable)

As E-1 with the cache bypassed.

| Property | Value |
| --- | --- |
| Hypothesis | latency rises measurably and the service still returns 200 for every request; the DB pool becomes the bottleneck |
| Abort | pool exhaustion persisting for more than 60 s |
| Learning | cache value expressed in numbers; where the fallback path is fragile |

## E-3 — Duplicate event delivery

| Property | Value |
| --- | --- |
| Method | publish the same event three times with the same idempotency key; also replay a consumer from the beginning |
| Hypothesis | exactly one `shipment_event` row per key; consumer does not crash; lag returns to zero |
| Learning | at-least-once delivery is the normal case, not an edge case |

## E-4 — Pod failure

| Property | Value |
| --- | --- |
| Method | delete the API pod during a 20 rps steady load |
| Hypothesis | readiness fails within 5 s, requests during the gap fail rather than hang, new pod ready in < 60 s, no crash loop |
| Evidence | request error timeline vs pod events, real recovery duration |
| Learning | why a readiness probe matters more than a liveness probe during startup |

## E-5 — Bad rollout and rollback

| Property | Value |
| --- | --- |
| Method | deploy an image with an intentionally broken readiness endpoint, then revert the GitOps commit |
| Hypothesis | the rollout does not become ready, old replicas keep serving, revert restores the previous digest in < 2 min |
| Learning | the difference between a rollout strategy and a rollback plan |

## E-6 — Database interruption

| Property | Value |
| --- | --- |
| Method | scale Postgres to zero for 60 s during load, then restore |
| Hypothesis | readiness fails, liveness stays healthy (no restart loop), requests fail fast within the deadline, recovery is automatic and bounded |
| Learning | the self-inflicted outage caused by a liveness probe that checks the database |

## E-7 — Policy denial (security, not load)

| Property | Value |
| --- | --- |
| Method | attempt to apply (a) a privileged pod, (b) an unsigned image, (c) a deployment without limits |
| Hypothesis | all three are rejected with a clear message |
| Evidence | the exact denial text, plus the audit-mode report showing what would have been allowed before enforcement |
| Learning | policy as code is only real when it denies something |

## E-8 — Node loss (cloud only, G4)

Requires Layer 3. Local approximation: `docker stop` on a k3d agent, with the caveat that k3s-in-Docker redistributes differently from real EC2 + EKS.

## E-9 — Backup and restore (cloud only, G4)

Requires RDS. Defines the real RTO/RPO evidence. Cannot be faked locally; do not try.

## Execution hygiene

| Requirement | Detail |
| --- | --- |
| Isolation | experiments run on the owned lab only. Never against a third-party service, never against production |
| Data | synthetic, seeded, resettable |
| Timebox | each experiment ≤ 45 minutes including cleanup |
| Records | `coordination/reports/<task-id>/` with commands, raw output, a short interpretation |
| Honesty | a failed experiment is a result; it is recorded with the same care as a successful one |
| Cleanup | each experiment states how to return the system to baseline, and does it before the next experiment |
