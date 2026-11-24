# ADR-0008 — Environment isolation model for the lab

- **Status:** Proposed
- **Date:** 2026-11-24
- **Deciders:** architecture role; owner approves
- **Requirements:** R-011
- **Related:** `docs/architecture/CLOUD_EKS.md`, `docs/security/THREAT_MODEL.md`

## Context

R-011 requires dev, staging and production-like environments, and accepts a single temporary EKS cluster with namespace isolation as the cost-constrained lab model, provided the limits and the enterprise alternative are documented.

The honest problem: namespace isolation is **soft**. Namespaces share a control plane, a container runtime, a kernel on each node, a CNI, a DNS resolver and a set of node identities. A hostile or badly-behaved tenant is not contained by RBAC and NetworkPolicy alone.

## Decision

1. One cluster, four namespaces: `aegis-dev`, `aegis-staging`, `aegis-prod-sim`, plus `aegis-platform` and `aegis-data` for platform and shared data components (five namespaces total).
2. Per namespace: RBAC, ResourceQuota, LimitRange, default-deny NetworkPolicy with explicit allows, Pod Security Standards `restricted`, and dedicated service accounts.
3. Shared but logically separated data: separate database roles and credentials per environment, separate NATS subjects and credentials, separate cache key prefixes and, where supported, separate logical databases.
4. Promotion is a manifest change in a different overlay, not a copy of a cluster.
5. The documentation states, in every environment-facing document, that this is **soft isolation** and names the residual risks.

## What the enterprise alternative looks like (documented, not built)

| Concern | Lab | Enterprise |
| --- | --- | --- |
| Account boundary | one account | one account per environment, SCPs, consolidated billing |
| Cluster | one shared cluster | one cluster per environment, or per team |
| Node isolation | shared node group | dedicated node pools, taints/tolerations, or separate clusters |
| Network | shared VPC, namespace policy | per-environment VPCs, no shared routing |
| Identity | one account's roles | separate role sets per account, cross-account trust |
| Failure | shared control plane failure takes everything | failures contained per account/cluster |
| Cost | low | materially higher, and the reason the lab does not do it |

## Alternatives considered

| Option | Why not now |
| --- | --- |
| Three clusters | 3× control-plane cost and 3× teardown risk; exceeds the deferred budget |
| Three accounts | correct, but needs AWS Organizations and a billing decision that has not been approved |
| One namespace with prefixes | weaker RBAC and quota demonstration; loses the isolation exercise |
| Namespace isolation presented as sufficient | dishonest, and directly contradicts R-011's own caveat |

## Consequences

**Positive**

- The isolation lesson is demonstrable: a cross-namespace read fails, a quota is exhausted, a default-deny policy blocks traffic.
- The enterprise comparison is written down while the design decisions are still visible.

**Negative**

- Negative tests must be scoped to the owned lab; a shared cluster with a real tenant would make some of them unsafe.
- A node-level failure removes the production-like story for every environment at once, which is the opposite of the lesson, and must be stated.
- Shared node capacity means one environment's scaling can starve another; quotas reduce but do not remove this.

## Validation

A cross-namespace read is denied; a quota exhaustion is demonstrated; a default-deny is proven by a blocked connection; a scale test in `dev` is shown not to take the `prod-sim` SLO below its target, or the interference is measured and reported.

## Revisit trigger

- A workload legitimately needs stronger isolation, for example a multi-tenant demo.
- The project acquires an AWS account with enough budget to separate clusters.
- A shared-component failure invalidates an experiment.
