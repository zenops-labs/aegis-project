# Project Aegis

A local-first, open-source-first, CNCF-oriented engineering reference platform: a small Rust logistics service operated on local Kubernetes and then on Amazon EKS under real DevSecOps, SRE and FinOps discipline.

Project Aegis is a **learning and portfolio project for three engineers**, not a product. The platform is the deliverable; the business application exists only to generate realistic workloads, failures and telemetry. Everything here aims at tested evidence, not installed tools.

## Status

**Phase: G0 — initialization and research. Complete for the initial authorized scope.**

| Fact | State |
| --- | --- |
| Control repository | Local Git repository, initialized in G0 |
| GitHub organization | `zenops-labs` (verified via `gh`, GitHub Free plan, admin membership) |
| Remote repositories | Five private repositories created and pushed — see [repository map](docs/REPOSITORY_MAP.md) |
| Branch protection | **Not available.** Verified: Free plan refuses rulesets and branch protection on private repos (403) |
| Application code | Not started |
| AWS account / spend | None. No AWS resources, no billing, no credentials |
| Tool research | Emulator verified by direct test; see [emulator coverage](docs/research/EMULATOR_COVERAGE.md) |

## Read this first

| Document | Why |
| --- | --- |
| [docs/PROJECT_BRIEF.md](docs/PROJECT_BRIEF.md) | Goals, team, constraints, and the correction log |
| [docs/REQUIREMENTS.md](docs/REQUIREMENTS.md) | `R-001`–`R-020`, the normative requirements |
| [docs/DECISIONS.md](docs/DECISIONS.md) | `D-001`–`D-008` confirmed, plus provisional and open items |
| [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) | High-level design and the three-layer environment model |
| [docs/PROJECT_PLAN.md](docs/PROJECT_PLAN.md) | Four-day milestone on a critical path |
| [coordination/CURRENT_STATE.md](coordination/CURRENT_STATE.md) | Where the work actually stands |
| [AGENTS.md](AGENTS.md) | Rules for any agent working here |

## The three execution layers

```
Layer 1  Local Kubernetes (k3d)      real scheduler, real pods, real networking
         Postgres, NATS JetStream, Valkey, Rust services, OTel, Argo CD

Layer 2  AWS Emulator (aws/aws-emulator)  AWS API surface, in-memory, no account
         S3, DynamoDB, SQS/SNS, Secrets Manager, KMS, STS, IAM
         NOT a faithful EKS/VPC/RDS control plane, and not for security testing

Layer 3  Real AWS (EKS, VPC, RDS, ECR, ELB)   real IAM, real networking, real bill
         Requires G3 approval and a verified cost estimate
```

Layer 2 creates AWS control-plane objects for real (VPC, subnets, security groups, EKS cluster and node-group records, RDS instance records) and serves a real PostgreSQL wire server for its "RDS". What it does not do is run a node, schedule a pod, authorise IAM, or route a packet. That distinction is the most important research result of G0 and drives the split inside `aegis-infrastructure`.

## Non-negotiables

- No production, compliance or certification claims from a short-lived lab.
- No credentials, account IDs, state files or generated secrets in Git history.
- No real AWS spend without an approved ceiling and a teardown plan.
- No public visibility change without a security and publication review.
- One primary tool per responsibility. Competing tools are documented comparisons or later labs.
- Every claim is traceable to a requirement, a decision or a cited source.

## Licence

Apache-2.0. See [LICENSE](LICENSE) and [NOTICE](NOTICE).
