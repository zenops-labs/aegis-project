# ADR-0002 — Three execution layers, and why the emulator stops at the application tier

- **Status:** Accepted
- **Date:** 2026-11-24 (proposed) · 2026-11-25 (accepted)
- **Deciders:** owner, batch approval recorded in `coordination/APPROVALS.md`
- **Requirements:** R-004, R-006, R-019
- **Related:** D-005, D-101, D-102, `docs/research/EMULATOR_COVERAGE.md`

> **Acceptance note.** Accepted under the owner's 2026-11-25 batch approval, which authorised the whole G1/G2 batch in one instruction. This ADR did **not** receive a separate review round. If a change is wanted, file it as a new change request rather than editing this document silently.

## Context

The project must teach cloud-native engineering without spending money and without an AWS account, and then validate the same design on real EKS. The confirmed emulator is the official `aws/aws-emulator` (D-005).

G0 research established, by direct call against `v1.0.603`:

- `CreateVpc`, `CreateSubnet`, `CreateSecurityGroup`, `EKS CreateCluster`, `EKS CreateNodegroup` and `RDS CreateDBInstance` all return 200. The emulated RDS endpoint is a real PostgreSQL wire-protocol server.
- The vendor states it is for building and testing, and explicitly **not** for testing security.
- State is in memory; stopping the emulator destroys every resource.
- An earlier conclusion drawn from an open issue file (`CreateSubnet` unimplemented) proved wrong on test. Issue files and changelogs are leads, not evidence.

What remains unproven: that a node group runs kubelets, that pods schedule, that the emulated cluster's Kubernetes API is complete, that IAM authorises, and that the RDS auth path works.

A design that assumes "provision EKS locally and run the workloads there" is unsupported by the evidence. A design that assumes "the emulator cannot accept any infrastructure API call" is also wrong.

## Decision

Three execution layers with disjoint purposes:

| Layer | What it is | What it may prove | What it may not prove |
| --- | --- | --- | --- |
| **1 — Local Kubernetes** (k3d) | real scheduler, real pods, real services, Postgres, NATS, Valkey, OTel, Argo CD | scheduling, probes, rollouts, policy admission, network policy, pod and node failure, telemetry correlation | anything about EKS, IAM or managed services |
| **2 — AWS Emulator** | AWS API surface on loopback, in-memory, plus a real PostgreSQL wire server for its "RDS" | that infrastructure code and AWS SDK calls are shaped correctly: provider schema, dependency order, policy document structure, API acceptance | that a node runs, a pod schedules, IAM authorises, the network routes, or any security control works |
| **3 — Real AWS** | EKS, VPC, RDS, ECR, ELB | real authorisation, real routing, real managed-database behaviour, real teardown, real cost | — |

And in `aegis-infrastructure`:

- `modules/` — cloud modules. Validated offline (`tofu fmt`, `tofu validate`), applied against the emulator for API acceptance, and planned/applied against real AWS only at G3.
- `local/` — the same network and cluster modules applied against the emulator, to catch provider-schema and dependency errors before any cloud spend.

**Prohibited:** presenting a Layer 2 result as evidence about Layer 3, presenting an accepted API call as a working cluster, or using the emulator to demonstrate a security control.

## Alternatives considered

| Option | Why not chosen |
| --- | --- |
| Assume accepted API calls mean a working cluster | object creation returns `CREATING`, not a running kubelet; nothing was observed scheduling |
| Switch to LocalStack | D-005 settled the product; switching needs an explicit change approval, and LocalStack brings unreviewed licensing and account requirements |
| Run EKS in a local VM (e.g. kind + a fake provider) | does not exercise any AWS API at all, so the AWS learning is lost |
| Skip the emulator and use mocks | mocks only test the mock; the emulator at least enforces the real API shape |

## Consequences

**Positive**

- No claim rests on an emulated cluster pretending to be a real one.
- The emulator still earns its place for the highest-frequency AWS work: SDK calls, policy documents, and offline CI.
- Local development needs no AWS account, which satisfies R-004.

**Negative**

- The network, IAM and EKS modules cannot be exercised locally at all; they are validated by review and static analysis until G3.
- Two infra layouts to maintain.
- A participant may leave without ever having provisioned a cluster if G3 is not approved — an accepted risk that the case study must disclose.

## What this does not decide

Cloud topology (ADR pending in `docs/architecture/CLOUD_EKS.md`), the region, or whether the emulator is ever used in CI.

## Validation

Run the intended operation set against the emulator and record pass/refusal per operation. Then attempt `tofu apply` of the real network and cluster modules against it and record every provider error. If the modules cannot be applied, `local/` is reduced to the operation subset that works, and that reduction is documented.

## Revisit trigger

- A node group is observed running a kubelet, or the emulated cluster's Kubernetes API reaches usable parity. Then Layer 2 could host real workloads and this ADR must be rewritten. Re-check monthly; releases ship several times a day.
- A change approval moves the project to a different emulator.
