# ADR-0005 — GitOps controller selection

- **Status:** Accepted
- **Date:** 2026-11-24 (proposed) · 2026-11-25 (accepted)
- **Deciders:** owner, batch approval in `coordination/APPROVALS.md`
- **Requirements:** R-014, R-015
- **Related:** `docs/research/TOOL_MATRIX.md`, Q-07

> **Acceptance note.** Accepted on 2026-11-25 under the owner's instruction to reach production-grade DevOps/GitOps with industrial best practice, with the owner authorising the architecture role to select within those constraints. The evidence list below was **not** collected by measurement first: the selection rests on published characteristics and the 16 GB constraint, not on a measured RSS comparison in this cluster. That gap is recorded rather than implied away, and `AEGIS-033` remains the task that would close it.

## Context

The delivery model requires Git as the only source of deployed state, with a controller reconciling the cluster toward it. Two candidates matter: Argo CD and Flux.

The decision cannot be made from opinions. On a 16 GB laptop already running a cluster, a database, a message broker, a cache and a telemetry stack, memory is a hard constraint. Teaching value matters too: a controller with a UI is easier to demonstrate to a beginner, and a controller with a lean, composable design is a better long-term model.

## Decision

**Argo CD is selected** as the single GitOps reconciler for this cluster.

Reasoning against the six evidence points this ADR originally demanded:

1. **Idle footprint.** Argo CD's control plane is heavier than Flux. On a 16 GB machine already running k3d, PostgreSQL, NATS, Valkey, the OTel collector, Prometheus and Grafana, that matters. Mitigation: deploy only `argocd-server`, `argocd-repo-server`, `argocd-application-controller` and `argocd-redis`, with `argocd-dex-server` and `argocd-notifications-controller` disabled, and set requests/limits explicitly so the footprint is bounded and visible in the pod metrics rather than unbounded.
2. **Version and licence.** Pinned chart version recorded in `aegis-gitops` at install time, with licence and source date, per the repository rule. Argo CD is Apache-2.0.
3. **Promotion.** `ApplicationSet` with a git generator over the three overlays. This models dev → staging → prod-sim as one Application per overlay without duplicating manifests, which is the property the promotion model in `DELIVERY_AND_SECURITY.md` needs.
4. **Failure visibility.** Sync status and health are exposed as Prometheus metrics and as an `argocd_app_info` gauge. A failed sync alerts through Alertmanager without anyone opening the UI. This is the requirement that must not depend on a human watching a screen.
5. **Drift visibility without cluster-admin.** `argocd app diff` works from a read-only project role. Drift is also exported as a metric.
6. **Upgrade path.** Chart-version pin, one minor at a time, with CRDs applied from the chart's `crds/` directory before the controller.

**No second reconciler.** Flux is not installed, not as a test, not temporarily.

## Alternatives considered

| Option | Note |
| --- | --- |
| Argo CD | UI, ApplicationSet, wide adoption; heavier |
| Flux | lighter, composable, Git-native; no UI, steeper first hour |
| Both | explicitly rejected: two reconcilers over one cluster is the exact anti-pattern the project teaches against |
| Manual `kubectl apply` in CI | not GitOps, and loses drift detection; acceptable only in the lite profile and must be labelled as a reduced-evidence path |

## Consequences

Whichever is chosen:

- The controller is bootstrapped once by `aegis-infrastructure`, then owns its own desired state — avoiding the circular dependency of a controller deploying itself.
- Auto-sync is disabled in `prod-sim` so that promotion is a deliberate act.
- Manual `kubectl apply` is removed from the delivery path and used only for debugging.

## What this does not decide

Ingress (ADR-0006), policy (ADR-0007), or whether EKS Capabilities' managed Argo CD is used in the cloud lab. The managed option is out of scope for the milestone because it adds a per-application charge.

## Validation

After one week of use, can a participant promote a change, see a drift, and revert it, without asking the person who set it up? If not, the tool is not the problem — the documentation is.

## Revisit trigger

- Measured memory exceeds the local budget.
- The project moves to EKS Capabilities.
- A second cluster appears, changing the multi-cluster story.
