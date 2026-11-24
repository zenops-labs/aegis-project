# ADR-0007 — Policy engine and supply-chain enforcement

- **Status:** Proposed
- **Date:** 2026-11-24
- **Deciders:** architecture role; owner approves
- **Requirements:** R-012
- **Related:** `docs/architecture/DELIVERY_AND_SECURITY.md`, `docs/security/CONTROL_MATRIX.md`
- **Does not decide:** the GitOps controller (ADR-0005) or the ingress (ADR-0006)

## Context

The security requirement (R-012) asks for zero-trust principles and supply-chain controls with no unsupported compliance claims. The verifiable part of that promise is small and concrete: an unsigned image, a privileged pod and a limit-free deployment must each be **refused**, with the refusal recorded.

Policy engines available: Kyverno, Gatekeeper, and validation embedded in the pipeline. Each has a different cost in a four-day lab.

A second constraint: the pipeline itself is a trust boundary. Signing without verifying at admission is theatre.

## Decision

1. **One policy engine in the cluster**, applied to the four core rules first: no privileged pods, no missing resource limits, no digest-less images, signed images from approved identities only.
2. **Rollout order is fixed**: install, run in audit mode, publish what would have been denied, fix the workloads, enforce per rule, demonstrate a denial.
3. **Signing is keyless** via the CI workflow identity; admission verifies the identity and the issuer, not a bare key.
4. **Exceptions expire.** An exception is a policy resource with an expiry date and a named owner; it is reviewed in the PR that adds it.
5. **No policy may be weakened to make a build pass.** If a workload cannot meet a rule, the exception is documented.

Kyverno is the provisional choice because it uses Kubernetes resources for policy (one less language to learn in four days) and provides `verifyImages` in the same engine. Gatekeeper with Rego remains the documented alternative and the better long-term investment.

## Alternatives considered

| Option | Why not now |
| --- | --- |
| Gatekeeper / OPA | stronger transferable skills, but Rego plus a constraint framework is a large first-day cost |
| Both engines | two controllers reconciling the same admission decision, the anti-pattern the project forbids |
| Pipeline-only validation | no runtime protection; a direct `kubectl apply` bypasses it entirely |
| No policy engine, documentation only | the security lesson becomes a slide, and the control matrix becomes a fiction |

## Consequences

**Positive**

- The Deny rule becomes a demonstrated artefact rather than a claim.
- One engine for image verification and workload hardening.

**Negative**

- Kyverno's controllers add a measurable memory cost to a 16 GB laptop; it may be excluded from the lite profile, which reduces evidence quality — stated explicitly in `docs/architecture/LOCAL_STACK.md`.
- Kyverno-specific policy YAML is not portable to Gatekeeper.

## Validation

Three denials with recorded output (privileged pod, unsigned image, deployment without limits), and one audit-mode report showing the pre-enforcement state. If a rule cannot deny, it is documentation.

## Revisit trigger

- The project grows beyond one cluster and needs policy inheritance.
- A compliance requirement arrives that OPA's ecosystem satisfies better.
- Kyverno's footprint breaks the local budget.
