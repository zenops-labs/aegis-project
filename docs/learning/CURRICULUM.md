# Curriculum

**Status:** `Proposed`. No lab has been executed. Every lab carries `Draft` until someone runs it and records the result.
**Audience:** three engineers; Linux and Docker comfortable, IaC new, Kubernetes and AWS unevenly distributed (R-002).

## 1. How learning is structured

Each of the four days has the same rhythm:

| Phase | Duration | What happens |
| --- | --- | --- |
| Concept | 20 min | one person teaches the mechanism, not the command. Whiteboard or diagrams first |
| Build | 60–90 min | everyone types the commands, nobody watches |
| Break | 15 min | deliberate |
| Break and fix | 45 min | inject a fault, find it, explain it |
| Teach-back | 20 min | someone who did not lead the build explains it to the group |
| Record | 15 min | evidence into `coordination/reports/`, gaps into `coordination/tasks.yaml` |

**Roles rotate daily.** There are four rotating roles and three people, so one role is shared each day:

| Role | Owns |
| --- | --- |
| Navigator | decides the order of work, keeps the plan, owns the task board |
| Builder | types, commits, opens PRs |
| Breaker | designs the failure injection and the verification |
| Scribe | writes the lab notes and the evidence, and is the one who must be able to reproduce it alone tomorrow |

Rule: **the person who built it does not evaluate it.** With three people this means the breaker's verification is what counts.

## 2. Four-day milestone

### Day 1 — Foundations and a running vertical slice

| Slot | Content | Output |
| --- | --- | --- |
| 1 | Why this platform exists; the three-layer model; what the emulator can and cannot do | everyone can explain why the emulator cannot replace EKS |
| 2 | Linux/network refresh: namespaces, cgroups, veth, DNS, TCP, TLS handshake — observed with real commands in the cluster | a packet path traced by hand |
| 3 | Containers vs VMs; images, layers, digests; why a digest is not a tag | building and inspecting an image |
| 4 | Kubernetes control plane vs data plane; what a scheduler decision is made of; requests, limits, QoS | a pod scheduled and explained, including why it went where it went |
| 5 | k3d cluster creation with Traefik and ServiceLB disabled | a cluster, with a reason for every flag |
| 6 | Postgres, NATS, Valkey deployed; connect from inside | three working dependencies and their connection strings |
| 7 | Run `aegis-api` and `aegis-shipment`; port-forward; create and read a shipment | an end-to-end request with a trace id |
| 8 | Break: delete a pod mid-request, break readiness, point the API at a dead dependency | three failures explained from telemetry |

**Day 1 gate:** a request flows from `curl` through the API to the domain service to Postgres and back, and its trace can be found in Tempo by id.

### Day 2 — IaC, GitOps, CI

| Slot | Content | Output |
| --- | --- | --- |
| 1 | Declarative vs imperative; state; drift; why `plan` is a review artefact | a `tofu plan` read line by line |
| 2 | OpenTofu module layout for the cloud resources (no apply) | `tofu validate` clean on every module |
| 3 | The emulator: install in Docker, aarch64 package, telemetry off, bind to loopback; run a real SDK call | one working emulated API call, and one 501 that proves a limit |
| 4 | GitOps: desired state, reconciliation, why manual `kubectl apply` is not delivery | Argo CD syncing a namespace from Git |
| 5 | GitHub Actions: permissions, OIDC, fork-PR isolation, pinned actions | a pipeline that builds, scans and publishes a digest |
| 6 | Promotion by digest: PR to the GitOps repo | an environment that changes only through Git |
| 7 | Break: revert a digest and time the rollback; deploy a broken image and watch the rollout stall | measured rollback time |

**Day 2 gate:** an image goes from a merge to a running pod with no manual cluster command, and a revert restores the previous digest in under two minutes.

### Day 3 — Security and supply chain

| Slot | Content | Output |
| --- | --- | --- |
| 1 | Threat modelling: trust boundaries, STRIDE, what the lab can and cannot defend | a threat statement for one boundary |
| 2 | Identity: service accounts, projected tokens, least privilege; why a shared role ruins the exercise | a per-service role and a denied call |
| 3 | Pod hardening: PSS restricted, non-root, read-only root filesystem, dropped capabilities | a denied privileged pod |
| 4 | Network policy: default-deny, then the minimum allows | a blocked connection and the policy that allowed the working one |
| 5 | Supply chain: SBOM, scanning, keyless signing, admission verification | a rejected unsigned image |
| 6 | Secrets: store, reference, rotate; why a SealedSecret is not a secret store | a pod reading a secret it never had in Git |
| 7 | Break: attempt lateral movement between namespaces; attempt to read another environment's secret; attempt a privileged pod | three denials with exact output |

**Day 3 gate:** three attacks are denied and the denial messages are recorded. A control that was never tested is described as planned, not implemented.

### Day 4 — SRE, FinOps, and the honest summary

| Slot | Content | Output |
| --- | --- | --- |
| 1 | SLI vs SLO vs SLA; why a four-day lab cannot validate a 30-day SLO | a written SLO with its query |
| 2 | Load baseline with k6; read p50/p95/p99 and correlate with CPU | a baseline table |
| 3 | One-variable comparison: cache on vs off | a delta with a stated cause |
| 4 | Failure experiments: bad rollout, dependency outage, duplicate delivery | three recorded experiments |
| 5 | Cost: build the estimate from cited prices; cost per successful request; the pessimistic scenario | a cost model with no empty cells |
| 6 | Teardown rehearsal, locally; walk the cloud order without executing it | a teardown someone else could follow |
| 7 | Case study: what was proven, what was not, what a production version needs | the case study outline |
| 8 | Interview drill: 12 questions, each answered with an artefact from this project | recorded answers |

**Day 4 gate:** the case study states, per claim, the experiment that supports it, and lists the things that were not proven.

## 3. Cut lines

If a day runs long, cut in this order (never negotiate the gates upward):

1. Second and third observability dashboards.
2. Tempo/Loki retention tuning.
3. The optional worker deployment (keep the in-process consumer).
4. Kyverno rules beyond the core four.
5. The fourth failure experiment.

Never cut: the deny demonstration, the rollback measurement, the cost model, the teardown rehearsal, or the honesty section of the case study. These are the actual lesson.

## 4. Discipline coverage map

| Discipline | Days | Depth |
| --- | --- | --- |
| Linux, namespaces, cgroups, networking, DNS, TLS | 1 | observed, not assumed |
| Containers, images, digests | 1, 2 | build, inspect, pin |
| Kubernetes control and data plane | 1, 2 | scheduling, probes, rollouts |
| AWS IAM, VPC, EKS | 2, 3, G3 | design now, provision later |
| IaC and state | 2 | modules, validate, plan |
| GitOps | 2 | reconciliation, promotion, revert |
| CI and supply chain | 2, 3 | permissions, SBOM, scan, sign, verify |
| Distributed systems | 1, 4 | deadlines, retries, idempotency, backpressure |
| Telemetry | 1, 4 | one trace id end to end |
| SRE | 4 | SLIs, load, failure, recovery |
| FinOps | 4 | estimate, per-request cost, teardown |
| Developer workflow | all | golden path without a portal |

## 5. Interview practice

Twelve questions, each answerable from an artefact in this repository:

1. Why a polyrepo here, and what did it cost you in coordination?
2. Where is your state, and what happens if two people apply at once?
3. What exactly does `namespace` isolation not protect you from?
4. How do you know your image is the one you tested?
5. What did you deny at admission, and how did you prove the denial?
6. Which probe would you remove first, and why is that dangerous?
7. Your cache is down. What does a request do, step by step?
8. Show me a trace that crosses three components.
9. What is your error budget, and what did you do when it burned?
10. What does one successful request cost, and how did you measure it?
11. What happens if you delete the cluster right now — what survives and what bills you?
12. Which claim in your README is the weakest, and why?

Question 12 is the important one. A candidate who cannot name their own weakest claim is not yet thinking like an engineer.

## 6. After the milestone

Unapproved backlog, ordered by value per hour, each requiring its own task approval:

1. Signed-image enforcement extended to base images and a policy exception process, with expiry.
2. Argo Rollouts with an automated canary and a measured rollback.
3. Karpenter or cluster autoscaler, with a node-cost comparison against static capacity.
4. Cilium with Hubble, comparing NetworkPolicy support against the VPC CNI.
5. KEDA, to autoscale the consumer on lag instead of CPU.
6. OpenCost, to test the estimate against reality.
7. Runtime detection with Tetragon or Falco, on a workload that misbehaves deliberately.
8. Profiling, only once a latency problem exists to profile.
9. Gateway API migration, if the ingress decision lands there.
10. OpenChoreo, purely as a comparison of developer-portal ergonomics, with no dependency.
