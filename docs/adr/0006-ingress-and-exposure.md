# ADR-0006 — Ingress and service exposure

- **Status:** Proposed — **decision deliberately not yet made**
- **Date:** 2026-11-24
- **Deciders:** architecture role; owner approves
- **Requirements:** R-018, R-009
- **Related:** Q-06, `docs/architecture/CLOUD_EKS.md` §5

## Context

R-018 removes a custom domain and rules out claiming that public TLS on an AWS-owned hostname is free. The lab still needs a way to reach the API, and one of the exercises is to compare exposure models.

Two facts shape this:

- Port forwarding through an authenticated path is sufficient for every experiment in the four-day milestone.
- Adding an ingress controller early creates a default that is hard to remove and a second controller later means two reconcilers for one concern.

## Decision (pending)

The milestone uses **port forwarding and in-cluster DNS only**. No ingress controller, no gateway, no load balancer.

The production-like decision is deferred until the following is known for each candidate:

| Candidate | What must be verified |
| --- | --- |
| AWS Load Balancer Controller (Ingress) | current chart version, IRSA/Pod Identity requirements, per-LB and per-LCU cost, security-group behaviour, how it handles a private-only endpoint |
| Gateway API with an AWS-backed implementation | whether the implementation is at a usable maturity, CRD versions, cost model, and ControllerConfig support |
| Self-managed Gateway API data plane (e.g. a proxy) | memory cost, whether it needs a public IP, TLS story without a domain |
| Plain `NodePort` / port-forward | not production-like; documented as the lab baseline only |

Required evidence before acceptance: current versions, licences, per-AZ behaviour, cost per hour and per LCU, and a working example of TLS terminated with a certificate that does not require owning a domain (self-signed with a documented trust step, or a private CA).

## Alternatives considered

| Option | Why not now |
| --- | --- |
| Install nginx-ingress immediately | it would become the de facto default for every later decision, and would add a component to debug on day 1 |
| Install both a gateway and an ingress controller | two controllers writing the same exposure field — the anti-pattern this project forbids |
| Expose through a service mesh gateway | a mesh is deferred (D-107) and would conflate two labs |

## Consequences

- No public endpoint exists, so no public exposure risk exists in the milestone. That also means the "secure ingress" lesson is delivered as a design review, not a running system. This must be stated honestly in the case study.
- The ingress decision arrives later, when the cluster is stable and the budget is measured.

## What this does not decide

TLS certificate management, DNS (there is no domain), WebSocket support, or rate limiting at the edge.

## Validation

When the decision is finally made, exactly one load balancer or gateway instance exists after a full apply, and a `tofu destroy` plus a GitOps prune removes it with no orphan.

## Revisit trigger

- A lab genuinely needs an externally reachable endpoint.
- The cloud lab requires a TLS demonstration.
- A candidate's cost model changes materially.
