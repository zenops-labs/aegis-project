# Project Aegis — project brief

**Status:** Confirmed scope, reconciled 2026-11-24 against the master brief v1.1 and the user's eight discovery decisions.
**Owner:** the three-person team (user + two friends).
**Next action:** approve the G1 packet in `coordination/APPROVALS.md`.

## 1. Purpose

Build and operate a small cloud-native platform that demonstrates a complete, tested engineering lifecycle: design, provision, deliver, secure, observe, break, recover, measure, tear down, and explain. The team starts at beginner/junior level and targets senior/architect-level reasoning.

The business application is deliberately trivial (logistics shipments). The platform — AWS, Kubernetes, IaC, GitOps, CI/supply chain, security, SRE, FinOps — is the subject.

## 2. Team and constraints

| Item | Value | Evidence |
| --- | --- | --- |
| Participants | 3: the user plus two friends | R-001 |
| Current skill | Linux and Docker comfortable; Kubernetes and AWS concentrated with the user; IaC new to everyone | R-002 |
| Rotation | Everyone learns every discipline; roles rotate daily; peer teach-back | R-002 |
| First milestone | 4 intensive days | D-004 |
| Later labs | Staged, unscheduled, individually approved | D-004 |
| Hardware | 1 × macOS arm64 16 GB (verified: Apple M4, 10 cores, 106 GiB free); 2 × Windows 16 GB, preflight not yet run | R-007, evidence in `docs/research/COMPATIBILITY.md` |
| Cloud | AWS EKS as the real target; no account exists yet | R-004 |
| Budget | Cost efficiency is a design goal. Spend ceiling deliberately deferred to G3 | D-006, R-005 |

## 3. Non-negotiable goals

1. **Production-oriented understanding, not production claims.** A single temporary lab cluster is not production. Say so in every artefact.
2. **Local-first.** Everything that can be learned locally must be learnable without an AWS account or a bill.
3. **Evidence over assertion.** SLOs, performance, recovery and cost figures are measured, with the command and the raw output recorded.
4. **One primary tool per responsibility.** Comparisons are documented; dual controllers are not installed.
5. **Cost as an engineering constraint.** Costs counted per successful request, not just per month.
6. **Teachable.** Every lab has prerequisites, expected output, verification, failure modes and cleanup.
7. **Open source.** Apache-2.0, private-first, published after review.

## 4. What changed from the earlier planning notes

This section exists so that a later agent does not "restore" something the user deliberately rejected.

| Earlier claim | Correction | Reason |
| --- | --- | --- |
| Go is the primary application language | **Rust** | R-008, D-005-era discovery answer. Go appears only in a superseded note's comparison table |
| Three Rust services are required | **Two** independently deployable services; a third worker is optional and needs an ADR | R-010, master brief §1.5 |
| $100 of AWS credit is available | **Unverified.** No account exists. Credits are not funds | R-005, D-006 |
| $25–40 is the cloud budget | A **planning target**, not an approved cost or ceiling | R-005, D-006 |
| The local AWS emulator is probably LocalStack | **Official AWS Emulator** (`aws/aws-emulator`) | D-005. Verified: released 2026-11-11, CC0-1.0, in-memory, current release v1.0.603 |
| The workspace is an empty, uninitialized Git location | It is now an initialized local Git repository with a documented history | G0 evidence in `coordination/reports/` |
| No GitHub organization exists | `zenops-labs` exists, GitHub **Free** plan, verified admin membership | §6 |
| Separate repositories are inherently more secure | **False.** Security comes from access control, workflow isolation, credential scope and review, not repository count | R-015 |
| Namespace isolation is strong isolation | **Soft isolation.** Shared control plane, shared nodes, shared blast radius | R-011 |
| Four days completes the whole project | Four days is the **first milestone** only | D-004 |

## 5. Scope boundaries

**In scope for the first milestone:** two Rust services, Postgres, NATS JetStream, Valkey, OTel telemetry, k3d local cluster, OpenTofu modules, Argo CD, GitHub Actions CI, Trivy/Syft/Gitleaks, Kyverno, namespace-isolated environments, k6 load test, 3–4 failure experiments, SLO definitions, cost model, teardown rehearsal.

**Explicitly out of scope for the first milestone:** real AWS deployment, service mesh, Cilium/Hubble, Karpenter, KEDA, Falco/Tetragon, OpenCost, chaos frameworks, progressive delivery, profiling, developer portal, custom domain, real PII, payments, frontend application.

**Never in scope:** production certification claims, handling real personal data, public token minting, credentials in Git.

## 6. Verified environment state (2026-11-24)

| Fact | Value | How verified |
| --- | --- | --- |
| GitHub CLI | 2.96.0 | `gh --version` |
| GitHub identity | `WarunaUdara` | `gh api user --jq .login` |
| Token scopes | `gist`, `read:org`, `repo`, `workflow` | `gh auth status` |
| Organization | `zenops-labs`, type Organization, GitHub **Free** | `gh api orgs/zenops-labs` |
| Organization role | `admin`, membership `active` | `gh api user/memberships/orgs/zenops-labs` |
| Repositories in org at audit time | 0 | `gh repo list zenops-labs` |

Organisation plan consequences are recorded in `docs/REPOSITORY_MAP.md` §5: on GitHub Free, private repositories do not get protected branches, required reviewers or enforced CODEOWNERS. That is a real gap in the DevSecOps story and is handled as an open decision, not hidden.

## 7. Success evidence

The first milestone is successful when, for the same commit set:

- a stranger can reproduce the local environment from the README on a clean machine;
- both services run in k3d, are reachable, and emit correlated logs, metrics and traces;
- Argo CD reconciles the cluster from Git with no manual `kubectl apply` in the delivery path;
- CI builds, scans, signs and publishes immutable image digests and an SBOM;
- a denied policy violation is demonstrated, not asserted;
- a baseline load test and three failure experiments produce recorded evidence;
- the cost model produces a per-hour and per-request estimate from cited prices;
- the teardown plan has been rehearsed locally and its cloud ordering is reviewed but **not** executed;
- every participant can explain the failure modes they triggered.

The full acceptance list is in `docs/SCOPE_AND_ACCEPTANCE.md`.
