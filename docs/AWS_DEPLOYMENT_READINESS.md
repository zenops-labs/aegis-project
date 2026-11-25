# AWS deployment readiness — the reminder

**Status:** `Draft`, actively updated. Written 2026-11-25 at the owner's request: *"remind me when this is aws deployment ready"*.
**Purpose:** one place that answers "are we ready?" without reading five repositories. If this file says NOT READY, the project is not ready, whatever else claims otherwise.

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
