# ADR-0003 — Contract ownership, versioning and cross-repository pinning

- **Status:** Accepted
- **Date:** 2026-11-24
- **Deciders:** architecture role, pending owner approval
- **Requirements:** R-009, R-015
- **Related:** `docs/REPOSITORY_MAP.md` §4, Q-10

## Context

Three contracts cross repository boundaries: the external REST API, the internal gRPC API, and the event schema. `aegis-api` calls `aegis-shipment`; the worker consumes events; GitOps references image digests.

A polyrepo makes it easy for producer and consumer to disagree silently. A relative path across repositories does not work at build time in CI, and git submodules have a well-earned reputation for confusing everyone.

## Decision

1. **Canonical contracts live in `aegis-project/contracts/`** — `openapi/`, `proto/`, `events/`. One source of truth; no copy is authoritative.
2. Consumers pin a **tag or commit SHA**, never a branch and never a relative path.
3. Contract changes are **additive within a major version**. Fields are added, never repurposed or removed. A field is deprecated for one release before removal.
4. Each contract file names its producer, consumers and compatibility rule at the top.
5. `coordination/repositories.yaml` records the tested combination of commits across the five repositories. A release is that tuple, not a single commit.
6. PR order for a contract change: contract → producer → consumer → GitOps. Rollback in reverse, made safe by the one-release additive rule.
7. No git submodules.

## Alternatives considered

| Option | Why not chosen |
| --- | --- |
| Separate `aegis-contracts` repository | the most "correct" answer at scale; premature for three people with five repositories, and adds a sixth repository against D-001. Q-10 keeps it open |
| Contracts inside `aegis-shipment` (the producer) | the API is arguably an equal owner, and GitOps needs neither; producer ownership creates asymmetric influence |
| Copy contracts into each consumer | guaranteed drift, and no way to state a tested combination |
| Git submodules | confusing history, requires discipline this team has not built yet |
| A package registry | a genuine cost and a new trust boundary, for three people |

## Consequences

**Positive**

- One authoritative contract, reviewable with the ADR that changed it.
- The tested tuple makes "we tested this combination" a checkable statement rather than a memory.

**Negative**

- A contract change requires coordinated PRs and a short window where `main` and consumers disagree.
- Consumers must bump a pin manually; nothing forces it.
- `aegis-project` becomes a build dependency of two other repositories, which is awkward for its identity as a governance repository.

## What this does not decide

Whether contracts move to their own repository (Q-10), whether code generation is checked in or generated in CI, or the protobuf lint tooling.

## Validation

Introduce a deliberately incompatible proto change on a branch and confirm CI rejects it. If it does not, the compatibility rule is documentation, not a control.

## Revisit trigger

- A third consumer appears.
- Contract changes happen more than once per week.
- A consumer drifts silently because its pin was never bumped.
