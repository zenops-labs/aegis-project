# Scope and acceptance

**Status:** `Proposed`. Awaiting G1 approval.
**Rule:** acceptance tests are binary and observable. "Looks good" is not a test.

## 1. In scope — four-day milestone

Two Rust services, local Kubernetes, Postgres, NATS JetStream, Valkey, OpenTelemetry, Argo CD, GitHub Actions, Trivy/Syft/Gitleaks, Kyverno, three namespaces, k6, three failure experiments, cost model, teardown rehearsal, curriculum and case study.

## 2. Out of scope — milestone

Real AWS resources, service mesh, Cilium, Karpenter, KEDA, Falco/Tetragon, OpenCost, chaos frameworks, Argo Rollouts, profiling, developer portal, custom domain, frontend, real PII, payments, a third independently deployed service.

## 3. Acceptance tests

### A. Reproducibility

| ID | Test | Pass condition |
| --- | --- | --- |
| A-1 | A person who did not build it follows the README on a clean machine | environment reaches a running traced request with no undocumented step |
| A-2 | Every command in the README was executed and its output matches | no command fails on a fresh run |
| A-3 | `make validate` passes | exit 0 |
| A-4 | Cluster recreates from scratch | `k3d cluster delete && make up` reaches the same state |

### B. The vertical slice

| ID | Test | Pass condition |
| --- | --- | --- |
| B-1 | `POST /v1/shipments` with a valid token | 201, persisted row, event published |
| B-2 | Same request with the same `Idempotency-Key` twice | second returns the same resource, no duplicate row |
| B-3 | `GET /v1/shipments/{id}` | 200, cache-miss then cache-hit observable in metrics |
| B-4 | Request without a token | 401, no internal detail in the body |
| B-5 | Request with an expired token | 401, distinct reason in logs only |
| B-6 | Trace id from a response is findable in Tempo and in Loki | same id, three services in one trace |
| B-7 | `PATCH` status with an illegal transition | 409 with a specific message |

### C. Delivery

| ID | Test | Pass condition |
| --- | --- | --- |
| C-1 | Merge to `main` in a service repo | new digest published, SBOM produced, scan passed |
| C-2 | GitOps PR merges | cluster converges to the new digest without a manual command |
| C-3 | Revert the digest commit | previous digest running within 2 minutes, measured |
| C-4 | Deploy a non-existent digest | rollout stalls, old replicas keep serving, alert fires |
| C-5 | `kubectl get deploy -o yaml` | every image is a digest, none is `:latest` |
| C-6 | Fork PR simulation | no secrets present, job fails safely or runs read-only |

### D. Security

| ID | Test | Pass condition |
| --- | --- | --- |
| D-1 | Apply a privileged pod | denied by admission, message recorded |
| D-2 | Apply an unsigned image | denied by signature verification |
| D-3 | Apply a deployment with no limits | denied |
| D-4 | Read a secret in another namespace as the app service account | forbidden |
| D-5 | `kubectl auth can-i --list` for the app SA | no cluster-scoped write |
| D-6 | Gitleaks over full history | no findings, or findings resolved and recorded |
| D-7 | Security scan of the published image | no unfixed HIGH/CRITICAL, or an expiring documented exception |

### E. Reliability and performance

| ID | Test | Pass condition |
| --- | --- | --- |
| E-1 | k6 baseline at 50 rps for 10 min | error rate < 1%, p95 recorded (target < 200 ms, failure is reported not hidden) |
| E-2 | Same with cache disabled | delta measured and explained |
| E-3 | Duplicate event delivery ×3 | exactly one row, lag returns to 0 |
| E-4 | Delete the API pod under load | readiness fails fast, recovery time measured, no crash loop |
| E-5 | Stop Postgres for 60 s | readiness fails, liveness does not restart the pod, requests fail within the deadline |
| E-6 | Memory footprint of idle services | measured RSS recorded, compared against the 64 MiB target |
| E-7 | Local stack total memory | measured, compared against the 8 GiB budget |

### F. Cost and lifecycle

| ID | Test | Pass condition |
| --- | --- | --- |
| F-1 | Cost model | every line has a cited price or is marked not-quoted; no fabricated total |
| F-2 | Cost per 1,000 successful requests | computed from measured numbers, with the formula shown |
| F-3 | Pessimistic scenario | includes a forgotten cluster left for 24 h |
| F-4 | Local teardown rehearsal | a different person can destroy and rebuild from the docs |
| F-5 | Cloud teardown walkthrough | reviewed on paper, marked `Not executed` |

### G. Documentation and learning

| ID | Test | Pass condition |
| --- | --- | --- |
| G-1 | Every claim in the case study names its artefact | no unsupported claim |
| G-2 | Each participant explains a failure they induced | observed by the group, recorded |
| G-3 | At least three labs executable by a beginner | reviewed by a participant who did not write them |
| G-4 | The "not proven" section exists | lists at least five things this lab did not prove |
| G-5 | Interview questions answered from artefacts | twelve answers, each with a link |

## 4. Definition of done for any task

A task is `Done` only when all of the following are true:

1. Acceptance criteria are unchanged from the approved version.
2. The change is on a branch and reviewed by someone other than the author (or the review gap is recorded).
3. Tests run and pass, with the command and exit status recorded.
4. Independent evaluation was performed by a different role.
5. Documentation is updated, including the failure modes discovered.
6. No secret, credential, state file or account identifier was committed.
7. `coordination/CURRENT_STATE.md` and the task registry reflect reality.

If any of these is missing, the status is `In review`, not `Done`.

## 5. What "done" does not mean

It does not mean production-ready, compliant, secure in general, or scalable. Those words require evidence this project will not have.
