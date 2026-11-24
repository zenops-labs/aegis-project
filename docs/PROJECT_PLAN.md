# Project plan

**Status:** `Proposed`. Awaiting G1 milestone-scope approval.
**Constraint:** four intensive days for three people (D-004). AI parallelism does not create human learning hours, and does not appear in this plan as capacity.

## 1. Critical path

```mermaid
flowchart LR
  A[Contracts + ADRs] --> B[Local cluster up]
  B --> C[Dependencies: PG, NATS, Valkey]
  C --> D[Services running + trace]
  D --> E[Telemetry baseline]
  E --> F[GitOps reconciliation]
  F --> G[CI: build, scan, sign, promote]
  G --> H[Policy + hardening]
  H --> I[Load baseline]
  I --> J[Failure experiments]
  J --> K[Cost model + teardown rehearsal]
  K --> L[Case study + evidence index]
```

Anything not on this chain is optional by definition. The chain has one purpose: produce evidence for each day's gate.

## 2. Day plan with gates

| Day | Theme | Gate (binary, observable) |
| --- | --- | --- |
| 1 | Local foundations, contracts, runnable slice | a request flows `curl → api → shipment → Postgres` and its trace id is retrievable; three induced failures are explained |
| 2 | IaC + GitOps + CI | an image reaches a pod via Git alone; a revert restores the previous digest in < 2 min; no manual `kubectl apply` in the delivery path |
| 3 | Security and supply chain | three attacks denied with recorded output (privileged pod, unsigned image, cross-namespace read) |
| 4 | SRE + FinOps + honesty | one load baseline, one one-variable comparison, three failure experiments, a cost model with no empty cells, and a teardown someone else can follow |

A gate that fails is reported as failed. It is not redefined.

## 3. What is deliberately not scheduled

Real AWS provisioning (needs G3), the second and third dashboards, Tempo/Loki tuning, the separate worker deployment, Karpenter, Cilium, a service mesh, KEDA, Falco/Tetragon, OpenCost, Argo Rollouts, profiling, a developer portal, a frontend.

Reason: a four-day milestone with twelve tools produces twelve shallow demos and one weak argument. The cut list is the plan.

## 4. Capacity reality

Three people × four days = 12 person-days, of which realistically 8 are productive after setup, troubleshooting and the inevitable Docker problem on the second laptop.

| Area | Person-days |
| --- | --- |
| Cluster, dependencies, services running | 2.0 |
| Telemetry | 1.0 |
| GitOps + CI + supply chain | 2.0 |
| Security policies + evidence | 1.5 |
| SRE experiments + analysis | 1.5 |
| Cost model + teardown | 0.5 |
| Documentation, case study, interviews | 1.5 |
| Buffer for the thing that always breaks | 2.0 |

If the buffer is consumed by day 2, the cut list is applied immediately rather than at the end.

## 5. Dependencies and blockers

| Blocker | Affects | Mitigation |
| --- | --- | --- |
| Docker running | — | resolved in G0: colima verified working (4 CPU, 7.7 GiB, arm64) |
| Windows preflight unrun (Q-02) | 2 of 3 participants | lite profile; pairing; preflight as homework tonight |
| Only one organisation member (Q-05) | independent review, PR rotation | invite at least one friend; otherwise the breaker role becomes the reviewer |
| Branch protection unenforceable (Q-01) | the "reviewed change" claim | documented convention + recorded reviewer; do not claim enforcement |
| Emulator has no faithful EKS/VPC | the "we tested our infrastructure locally" claim | Layer 2 is app-tier only; say so in the case study |
| No AWS account | all Layer 3 work | out of scope for the milestone; G3 is later |

## 6. Milestone acceptance (summary)

Full list in `docs/SCOPE_AND_ACCEPTANCE.md`. The headline: **a stranger can reproduce the environment, and every claim in the case study names the experiment behind it.**

## 7. After the milestone

Unapproved backlog with prerequisites in `docs/learning/CURRICULUM.md` §5. Each item needs its own approval packet and its own value argument. No item inherits authority from this plan.

## 8. Schedule risk statement

The most likely failure is not technical: it is spending day 1 installing tools and reaching day 4 with no evidence. The plan defends against this by making day 1 end with a working traced request, not a configured cluster.
