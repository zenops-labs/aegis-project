# AWS Emulator — coverage and fidelity findings

**Status:** Verified for the operations in §4 on 2026-11-24. Everything else is `Unknown`.
**Product:** `aws/aws-emulator` (official AWS Emulator). Confirmed choice by D-005. LocalStack is not the product in use.
**Evidence:** `coordination/reports/AEGIS-020/aws-emulator-smoke-test.md`

## 1. What the product is

| Fact | Value | Source |
| --- | --- | --- |
| Announcement | 11 November 2026 | AWS What's New |
| Repository | `github.com/aws/aws-emulator` | GitHub API |
| Licence | CC0-1.0 (`vendor/` is Apache-2.0) | repository README |
| Version tested | `v1.0.603`, published 2026-11-24 | `gh release list` |
| Release cadence | several per day | release list |
| State | in memory only, lost on stop | userguide, confirmed by behaviour |
| Endpoint | HTTPS `127.0.0.1:9297`, self-signed CA at `~/.aws/emulator/9297/ca.pem` | startup log |
| Health check | `GET /__admin/health` → `200 ok` | observed |
| Request authentication | enforced on the main API surface (`403 MissingAuthenticationToken` when unsigned) | observed |
| Resource endpoints | separate ports, **check no request signature** | vendor warning in the startup log |
| Prebuilt container image | none; built from the documented Dockerfile + RPM | userguide |
| Apple Silicon | `aws-emulator-aarch64.rpm`; ran natively on arm64 | observed |
| Telemetry | **on by default**; disabled with `EMULATOR_TELEMETRY=off` | observed |
| Official use statement | "for building and testing. Don't use it for production workloads **or to test security**." | repository README |

## 2. The important correction

An earlier draft of this document concluded, from the open issue `20261022T193451Z-ec2-createsubnet-stub.md`, that a VPC topology could not be created locally and that the emulator was unusable for infrastructure work.

**That was wrong.** A direct call against the running product returned `200` for `CreateVpc`, `CreateSubnet`, `CreateSecurityGroup`, `EKS CreateCluster`, `EKS CreateNodegroup` and `RDS CreateDBInstance`.

The issue file is a snapshot taken against an older commit. The product ships multiple releases per day. **Rule adopted: an issue tracker entry, a changelog or a blog post is a lead. Only a call against the running product is evidence.**

## 3. What the emulator does and does not establish

| Question | Answer | Confidence |
| --- | --- | --- |
| Does OpenTofu's AWS provider schema work against it? | Very likely — control-plane create calls succeed | inferred from observed API acceptance |
| Does an emulated EKS cluster run real nodes and kubelets? | **No evidence that it does.** `CreateCluster`/`CreateNodegroup` return object state `CREATING`; nothing was observed joining a cluster or running a pod | unknown, assume no |
| Is the emulated cluster's Kubernetes API complete enough for `kubectl apply`? | A known-open issue reports no OpenAPI discovery document, so validation fails. Not re-tested | unknown |
| Does IAM authorise correctly? | **No.** Request authentication is not authorisation. A policy denied in AWS may be accepted | no |
| Is the emulated RDS endpoint a real database? | **Yes, it speaks the PostgreSQL wire protocol.** It rejected the test connection with a genuine `pg_hba.conf` error | observed |
| Can I connect to the emulated RDS endpoint? | Not in this test — auth path rejected the client host | not established |
| Does it prove anything about security? | **No.** The vendor says not to use it for that, and a fake IAM decision is worse than none | no |
| Does it prove performance? | No. In-memory, single process, no network | no |

Conclusion for the architecture: the emulator is a **fast API-acceptance test for infrastructure code and application AWS integration**. It is not a cluster, not a network, not an authorisation engine.

## 4. Operation matrix

Legend: `Verified` (called successfully) · `Verified-refused` (called, refused, behaviour recorded) · `Documented` (exists per vendor docs, not called) · `Unknown` · `Not supported`.

| Operation | Result | Evidence |
| --- | --- | --- |
| `ec2:CreateVpc` | **Verified 200** | returns VPC with CIDR, `dhcpOptionsId` |
| `ec2:CreateSubnet` | **Verified 200** | returns subnet ARN, AZ id |
| `ec2:CreateSubnet` (bad VPC) | **Verified-refused 400** `InvalidVpcID.NotFound` | validation runs before creation |
| `ec2:CreateSecurityGroup` | **Verified 200** | returns group id + ARN |
| `ec2:CreateInternetGateway` / `CreateRouteTable` / `AssociateRouteTable` | Documented, not called | needed for a complete network; must be tested before the module depends on them |
| `ec2:CreateNatGateway`, `AllocateAddress` | Unknown | cost/schema only; no real packet forwarding expected |
| `eks:CreateCluster` | **Verified 200** | `version 1.36`, `platformVersion eks.4`, `status CREATING`, `certificateAuthority {}` |
| `eks:CreateNodegroup` | **Verified 200** | `status CREATING`; **`amiType` returned `AL2023_x86_64_STANDARD` despite `t4g.small` (arm64) being requested** — fidelity gap |
| `eks:DescribeCluster` | Documented | needed for OpenTofu data sources |
| emulated cluster Kubernetes API | **Known gap** (open issue: no OpenAPI discovery) | not re-tested |
| `rds:CreateDBInstance` | **Verified 200** | endpoint `0.0.0.0:<listener port>` |
| connection to emulated RDS endpoint | **Verified-refused** — real Postgres, `FATAL 28000 no pg_hba.conf entry` | protocol confirmed, auth path not |
| PostgreSQL wire protocol served | **Verified** | startup packet answered by a real Postgres |
| `iam:*` (create role/policy, attach) | Documented, not called | shape yes, enforcement no |
| `sts:GetCallerIdentity` (unsigned) | **Verified-refused 403** `MissingAuthenticationToken` | authentication enforced |
| `s3:*` | Documented, not called | |
| `secretsmanager:*`, `kms:*` | Documented, not called | |
| `sqs`/`sns` | Documented, not called | not chosen (R-009) |
| `ecr` | Unknown | a real registry (k3d) is the better local tool |
| signed request with emulator credentials | **Verified** | SigV4 with the emulator's own throwaway keys works |

## 5. Consequences for the architecture

Recorded as D-102 (revised):

```
aegis-infrastructure/
  modules/     cloud modules (network, EKS, RDS, IAM, ECR)
               offline: tofu fmt + validate; emulator: apply for API acceptance
               real AWS: plan + apply, only at G3

  local/       the same network and cluster modules applied against the emulator,
               to catch provider-schema and dependency errors before any cloud spend
```

What `local/` **must not** be used to claim:

- that a working cluster exists,
- that workloads run,
- that IAM or networking behaves like AWS,
- that any security control works.

For real workloads, **Layer 1 (k3d) remains the only environment**, and a native PostgreSQL container remains the database for application work: it does not depend on an emulator's lifecycle, and it is not limited by an unsigned resource-endpoint port.

## 6. Rules for using the emulator

1. Install only from the official RPM; record the exact version and URL.
2. Run in Docker on macOS with the `aarch64` RPM; pin to a local image tag.
3. `--memory=2g --memory-swap=2g`; exceeding it kills the container and loses all state.
4. Publish only loopback ports: `-p 127.0.0.1:9297:9297`. If resource endpoints are needed, bound their range to loopback too, and remember they are **not signature-checked**.
5. `-e EMULATOR_TELEMETRY=off`.
6. Do not bind-mount a host directory that uid 1000 cannot write; the container fails with a permission error. Either omit the mount or create the directory with correct ownership.
7. Dummy credentials only; a fail-closed guard refuses to run when a real AWS profile is set.
8. Never use it for security demonstrations.
9. Treat every "works locally" statement as Layer 2 evidence.
10. Re-test operations after each version bump — this document's own history is the proof that assumptions rot fast.

## 7. Contingency

If an operation is unsupported: substitute a documented local equivalent for the local lab, defer real validation to Layer 3, and only then raise a change request. LocalStack remains a documented alternative but switching requires approval (D-005) and its licensing has not been reviewed.

## 8. Next steps

- `AEGIS-020b` — extend the matrix to `CreateInternetGateway`, `CreateRouteTable`, `AssociateRouteTable`, `DescribeVpcs`, `sts:GetCallerIdentity`, `s3` bucket CRUD, and `iam` role/policy create/attach.
- `AEGIS-020c` — attempt `tofu apply` of the real network module against the emulator and record every provider error.
- Re-verify after any version bump.
