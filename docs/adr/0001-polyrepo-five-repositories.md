# ADR-0001 — Five repositories under a dedicated organisation, private-first

- **Status:** Accepted (user decision D-001, D-002, D-003, D-007)
- **Date:** 2026-11-24
- **Deciders:** project owner
- **Requirements:** R-015, R-016
- **Supersedes:** the earlier open question about repository split and visibility

## Context

Three engineers need to demonstrate enterprise-style ownership boundaries without paying a coordination tax that a three-person team cannot afford. The alternatives were a monorepo, a repository per microservice, and a hybrid.

Two facts constrain the outcome:

- A single Git repository makes infrastructure changes and application changes share one commit stream and one review queue. For a project whose subject is the separation of those concerns, that hides the lesson.
- The GitHub organisation `zenops-labs` already exists on the **Free** plan. On Free, private repositories do not get branch protection, required reviewers or enforced CODEOWNERS (verified 2026-11-24). Repository count does not create security; access control and workflow do.

## Decision

Five repositories, each with one owner and one release lifecycle:

| Repository | Lifecycle |
| --- | --- |
| `aegis-project` | slow, gated, controls everything |
| `aegis-api` | per-feature |
| `aegis-shipment` | per-feature |
| `aegis-infrastructure` | rare and dangerous |
| `aegis-gitops` | frequent and reversible |

All five start **private** under `zenops-labs`, licensed **Apache-2.0**. A sixth repository requires a new ADR. Shared IaC modules stay inside `aegis-infrastructure` until they have an independent consumer and a release need.

## Alternatives considered

| Option | Why not chosen |
| --- | --- |
| Monorepo | simpler, but removes the coordination exercise and couples infrastructure state changes to application commits |
| One repository per service, including a worker | the worker shares the domain model and schema with `aegis-shipment`; splitting it would create a distributed monolith with two release processes |
| Personal account instead of an organisation | loses team-level access control and the ownership boundary the project is meant to teach |
| Public from day one | contradicts the private-first review gate; secrets and claims get published before review |

## Consequences

**Positive**

- Independent rollback: reverting a GitOps change cannot break a Terraform state file.
- Infrastructure review can require a different reviewer than application review.
- The five `AGENTS.md` files demonstrate scoped agent context, which is itself a learning objective.

**Negative**

- Five CI configurations, five sets of conventions, five places for a contract to drift.
- A cross-cutting change needs coordinated PRs in a defined order.
- With three people, five repositories means review latency; PRs will queue.

**Accepted costs**

- Branch protection is unavailable on Free private repositories. Recorded as a real gap in `docs/security/CONTROL_MATRIX.md` (PROC-01, PROC-02) and asked as Q-01. The project will not claim enforced review.

## What this does not decide

- The GitOps controller (ADR-0005), ingress (ADR-0006), policy engine (ADR-0007) or environment isolation (ADR-0008).
- Whether contracts eventually get their own repository (Q-10, ADR-0003).
- Organisation membership and roles beyond the owner (Q-05).

## Validation

After the milestone, the team can answer: did the five-repository split cost more than four hours of coordination time per person? If yes, and the lesson was still learned, keep it. If it cost more and taught nothing new, collapse `aegis-api` and `aegis-shipment` into one repository through a new ADR.

## Revisit trigger

- A cross-repository change takes longer to coordinate than to implement twice.
- The organisation moves to a paid plan, making protection enforceable.
- A repository has had no commits for a full milestone.
