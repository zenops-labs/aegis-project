# AWS deployment readiness — the reminder

**Status:** `Draft`, actively updated. Written 2026-11-25 at the owner's request: *"remind me when this is aws deployment ready"*.
**Purpose:** one place that answers "are we ready?" without reading five repositories. If this file says NOT READY, the project is not ready, whatever else claims otherwise.

---

## Cloud blockers found and fixed locally, 2026-11-26

Each of these was harmless on a single-node lab cluster and would have failed
silently on EKS. All are now fixed and **tested**, with the tests falsified to
show they catch the regression.

| Blocker | Why it is silent | Fix | Test |
| --- | --- | --- | --- |
| NetworkPolicy `ipBlock`s hardcoded to k3d's `10.43.x.x` | A policy matching nothing is still a valid policy; it applies cleanly and denies everything | Service range is now the whole `/16`; the check fails when a block matches no live ClusterIP | `tools/verify-network-cidr.sh` |
| No PodDisruptionBudgets | A node drain evicts every replica at once; nothing reports it | PDB per workload, `maxUnavailable: 1` | `tools/verify-cloud-readiness.sh` |
| Default 30s grace vs a documented 20s drain | The process is SIGKILLed mid-drain; it looks like a slow client | `terminationGracePeriodSeconds: 35` | same |
| Plaintext database connection | `sslmode=prefer` falls back to plaintext, so RDS connects unencrypted and looks healthy | The service refuses to start without a usable `sslmode`; `AEGIS_ALLOW_PLAINTEXT_DB=1` is the explicit lab override | 7 unit tests in `shipment-store`, falsified |

Two of my own fixes were wrong on the first attempt and are recorded because the
pattern matters: a `preStop: sleep 5` hook that cannot run on a distroless image,
and a quota check that summed limits instead of requests. Both were caught before
committing, the second by running the check against a known-good config.

### Still unfixable locally

- **IRSA / Pod Identity.** The token audience and trust policy only exist on a real cluster.
- **VPC CNI pod addressing.** The masquerade rules and pod IP allocation differ from flannel.
- **Node instance type and capacity.** Single-AZ `t3.small` × 2 is an untested guess.
- **ELB provisioning.** No ingress is defined (ADR-0006 unaccepted), so nothing can be exposed.
- **Image digests.** The local cluster has no registry, so images carry tags. ECR produces the digest that replaces them.
- **RDS failover behaviour.** The pool has no reconnect test against a real failover.

## Owner decisions — 2026-11-26

The owner answered all five blocking questions. Recorded here because each changes what the code must do, and none should be re-litigated by a later agent.

| # | Decision | Consequence |
| --- | --- | --- |
| 1 | **AWS account created later.** MFA on root at creation. A **project-specific IAM user** exists, never root keys | Modules stay validate-only until the account exists. No credential is ever committed. IAM must be least-privilege and project-scoped only |
| 2 | **Region: lowest-cost default. One availability zone** | Region chosen at apply time, not hardcoded. Single-AZ is a documented availability trade-off, and the network module's two-AZ default becomes a variable |
| 3 | **`cosign` approved. Keyless OIDC signing** | Keyless needs an OIDC identity provider and therefore a CI runner. Locally there is none, so the demo uses a local key pair and keyless stays the production path. That split must be stated wherever a signature is claimed |
| 4 | **EKS: accepted as review-only** | `modules/cluster` stays validate-only. `EMULATOR_COVERAGE.md` keeps the CONFLICTING marker. No hunting for an emulator build that accepts `CreateCluster` |
| 5 | **Branch protection: GitHub Team** | Review becomes enforceable, but is recorded as enforced only after `gh api` confirms the plan, never before |

### Still not authorised

- Any `tofu apply` against real AWS. An account must exist **and** a spend ceiling must be set; neither has happened.
- Installing `cosign` is approved, but install it only when the signing task starts, and record version and licence in `docs/research/SOURCES.md`.
- No repository visibility change. Team plan does not imply publication.

### The spend ceiling is still open

The owner gave a region and an account but no number. Account plus region without a ceiling is not enough to authorise an apply: the realistic AWS failure is a forgotten resource billing for a month. **G3 stays blocked until a number exists.**

---

## Current answer: NOT READY

**As of 2026-11-25.** Two categories of gap. The first can be closed by engineering. The second cannot be closed without the owner.

### Engineering gaps still open

| # | Gap | Task |
| --- | --- | --- |
| 1 | No container images exist. Every workload shows `InvalidImageName` from a placeholder digest | AEGIS-067 |
| 2 | EKS, RDS, IAM, ECR and state-bootstrap modules do not exist | AEGIS-066 |
| 3 | No Pod Identity vs IRSA decision | AEGIS-066 |
| 4 | Argo CD has not reconciled `aegis-gitops` from Git; delivery is unproven | AEGIS-064 |
| 5 | Loki, Tempo, Grafana, Alertmanager not all running; OTel collector and kube-state-metrics crash-looping | AEGIS-063 |
| 6 | No end-to-end request has ever succeeded through both services | AEGIS-067 then AEGIS-065 |
| 7 | No load baseline or failure experiment | AEGIS-065 |

### Owner decisions blocking deployment

| # | Decision | Blocks | Reference |
| --- | --- | --- | --- |
| A | **AWS account, MFA and region** | everything cloud | Q-03 |
| B | **Spend ceiling** | any real apply | Q-04, D-006 |
| C | **`cosign` install approval** | image signing; ADR-0007 rule 4 stays unimplemented | AEGIS-056 |
| D | **EKS at Layer 2** — pin an older emulator build or accept review-only | confidence in the EKS module | AEGIS-020b finding |
| E | **Branch protection** (GitHub Free refuses on private repos) | enforced review; currently advisory only | Q-01, AEGIS-111 |

## The three things that must all be true before a first deployment attempt

1. An image exists, is signed-ish or explicitly unsigned, and is pushed to a real registry with an immutable tag. Without a registry there is nothing for EKS to pull.
2. `tofu plan` has been read by a human for every state root, against a real account, with a budget alarm already in place.
3. A teardown has been rehearsed, so the resources can be destroyed under time pressure. `docs/finops/TEARDOWN_PLAN.md` is the order.

## Honest limits of any AWS deployment from this project

These do not block a deployment; they bound what it would prove.

- The platform has only ever run on one laptop, single-node, with soft namespace isolation. A real EKS deployment would be the first time it ran distributed.
- No load has ever been applied. Performance on EKS is unknown.
- No failure has been induced. Recovery behaviour is unknown.
- Signing is unimplemented, so "signed images only" is not a control this project can claim.
- EKS itself has never been validated even against the emulator, which returns 403 on `CreateCluster`.

A deployment that succeeds would demonstrate that the Terraform, the manifests and the pipeline are broadly correct. It would **not** demonstrate that the system is production-ready, and the case study must say so.

## When this file becomes READY

It changes to `READY` only when every row in the two tables above is either closed or explicitly accepted by the owner in writing. The person updating it must state the date, the evidence, and anything deliberately left open.
