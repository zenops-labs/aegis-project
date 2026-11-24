# ADR-0005 — GitOps controller selection

- **Status:** Proposed — **decision deliberately not yet made**
- **Date:** 2026-11-24
- **Deciders:** architecture role; owner approves
- **Requirements:** R-014, R-015
- **Related:** `docs/research/TOOL_MATRIX.md`, Q-07

## Context

The delivery model requires Git as the only source of deployed state, with a controller reconciling the cluster toward it. Two candidates matter: Argo CD and Flux.

The decision cannot be made from opinions. On a 16 GB laptop already running a cluster, a database, a message broker, a cache and a telemetry stack, memory is a hard constraint. Teaching value matters too: a controller with a UI is easier to demonstrate to a beginner, and a controller with a lean, composable design is a better long-term model.

## Decision (pending)

No controller is selected by this ADR. The selection requires the evidence below, collected in task `AEGIS-033`, before it is accepted.

**Required evidence before this ADR can be accepted:**

1. Measured idle RSS of each controller in the same cluster, same profile, same measurement method.
2. Current release version, licence, and whether the Helm chart's CRDs are compatible with the pinned Kubernetes version.
3. How each expresses environment promotion (ApplicationSet vs Kustomize overlays + HelmRelease).
4. What happens on a failed sync — is the failure visible without a UI?
5. Diff/drift visibility for an operator without cluster-admin.
6. Upgrade path from the installed version to the next minor.

**Provisional lean:** Argo CD, for the UI's teaching value and ApplicationSet's environment modelling, *if* its measured footprint fits the budget. Flux is the better engineering answer if memory is tight, and a legitimate final choice.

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
