# Architecture Decision Records

**Status:** index. ADRs 0002–0008 are `Proposed` — they need approval before implementation.

An ADR records **one** decision that was actually made, the context that forced it, the alternatives, and the consequences the team accepts. It is written in the past tense about the decision and the present tense about the consequences.

## Rules

1. ADRs are numbered and immutable once `Accepted`. To change a decision, write a new ADR that supersedes the old one and mark the old one `Superseded by ADR-NNNN`.
2. An ADR that is `Proposed` authorises nothing. Implementation needs the approval record in `coordination/APPROVALS.md`.
3. Every ADR states what it does **not** decide.
4. An ADR states its reviewer and date. An unreviewed ADR is a proposal, not a decision.

| ADR | Title | Status | Requirement |
| --- | --- | --- | --- |
| [0001](0001-polyrepo-five-repositories.md) | Five repositories under a dedicated organisation, private-first | Accepted | R-015, R-016 |
| [0002](0002-three-layer-environments.md) | Three execution layers; emulator limited to application-tier APIs | Proposed | R-004, R-006 |
| [0003](0003-contract-ownership.md) | Contract ownership, versioning and cross-repo pinning | Proposed | R-009, R-015 |
| [0004](0004-application-runtime-topology.md) | Application runtime topology and stack | Proposed | R-008, R-009, R-010 |
| [0005](0005-gitops-controller.md) | GitOps controller selection | Proposed (decision pending research) | R-014, R-015 |
| [0006](0006-ingress-and-exposure.md) | Ingress and service exposure | Proposed (decision pending research) | R-018 |
| [0007](0007-policy-and-supply-chain.md) | Policy engine and supply-chain enforcement | Proposed | R-012 |
| [0008](0008-environment-isolation.md) | Environment isolation model for the lab | Proposed | R-011 |

## Template

Copy `template.md`.
