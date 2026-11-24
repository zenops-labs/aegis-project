# Repository map

**Status:** Confirmed structure (D-001). Remotes created in G1 as five private repositories under `zenops-labs`.
**Rule:** a sixth repository needs a new approved ADR.

## 1. The five repositories

| Repository | Owns | Does not own |
| --- | --- | --- |
| [`aegis-project`](https://github.com/zenops-labs/aegis-project) | requirements, architecture, ADRs, research, task registry, agent protocol, approvals, contracts, curriculum, runbooks, evidence index | any runnable code, any cloud resource |
| [`aegis-api`](https://github.com/zenops-labs/aegis-api) | Rust REST edge service: JWT validation, gRPC client, API contract tests, image build, service CI | domain rules, data ownership |
| [`aegis-shipment`](https://github.com/zenops-labs/aegis-shipment) | Rust shipment domain: gRPC server, SQL migrations, event publication/consumption, optional worker binary, service CI | external API shape |
| [`aegis-infrastructure`](https://github.com/zenops-labs/aegis-infrastructure) | OpenTofu modules and roots, bootstrap, state, IAM, network, EKS, RDS, ECR, cost and teardown scripts, infra CI, local emulator composition | Kubernetes desired state |
| [`aegis-gitops`](https://github.com/zenops-labs/aegis-gitops) | Kubernetes manifests, Helm values, overlays, platform add-ons, policies, monitoring, promotion, GitOps CI | cloud resources, image builds |

## 2. Why these boundaries

The split follows **release lifecycle**, not service count. Each repository can be released, reverted and reviewed independently:

- `aegis-api` and `aegis-shipment` change when their code changes.
- `aegis-infrastructure` changes rarely and dangerously; a bad merge can destroy a database.
- `aegis-gitops` changes often and safely; a bad merge rolls back in one revert.
- `aegis-project` gates everything and owns the numbers.

A monorepo would be simpler for three people. It is rejected because the project's purpose is to demonstrate the coordination costs of independent ownership, and because infrastructure state changes should not be able to land in the same diff as an application dependency bump.

**Honest cost:** five repositories means five CI configurations, five sets of branch conventions and five places for a contract to drift. D-001 accepted that.

## 3. Dependency direction

```mermaid
flowchart LR
  P[aegis-project<br/>requirements, contracts, ADRs]
  I[aegis-infrastructure<br/>cloud resources]
  G[aegis-gitops<br/>desired state]
  A[aegis-api<br/>edge]
  S[aegis-shipment<br/>domain]

  P -->|contracts + decisions| A
  P -->|contracts + decisions| S
  P -->|modules spec| I
  P -->|environment spec| G
  A -->|gRPC contract| S
  I -->|cluster, registry, DB endpoint| G
  A -->|image digest| G
  S -->|image digest| G
```

There is **no runtime dependency on another repository's working tree**. A consumer pins a version.

## 4. Contract management

| Contract | Canonical location | Consumers | Versioning |
| --- | --- | --- | --- |
| OpenAPI | `aegis-project/contracts/openapi/` | `aegis-api` tests, docs | semantic, break = major |
| Protobuf | `aegis-project/contracts/proto/` | `aegis-api`, `aegis-shipment` | package-versioned (`aegis.shipment.v1`) |
| Event schemas | `aegis-project/contracts/events/` | producer, worker | subject suffix `.v1`, additive only |
| Image digests | `aegis-gitops` values | cluster | immutable |
| Tested cross-repo combination | `coordination/repositories.yaml` | agents, CI | commit SHA set |

**Provisional** — Q-10 asks whether contracts should live in their own repository. Until that is decided, they live in `aegis-project` and are referenced by tag or SHA.

Compatibility rule: a consumer built against revision N must work against N+1. Fields are added, never repurposed. A breaking change means a new major version and a parallel-run window.

## 5. Platform-plan constraints that shape the workflow

Verified 2026-11-24: `zenops-labs` is on **GitHub Free**.

| Capability | Free private repo | Consequence |
| --- | --- | --- |
| Unlimited private repos | yes | fine |
| Branch protection | **no** (paid feature) | direct pushes to `main` cannot be blocked |
| Required PR reviewers | **no** | review is a convention |
| Enforced CODEOWNERS | **no** | CODEOWNERS is documentation |
| Rulesets | **blocked** — verified 403 "Upgrade to GitHub Pro or make this repository public" | tested, not assumed |
| Classic branch protection | **blocked** — same 403 | tested |
| GitHub Actions | included minutes with a monthly cap | keep workflows lean; long matrix builds cost money |
| Secret scanning | paid on private repos | Gitleaks in CI is the substitute |

This is recorded, not hidden. `docs/security/CONTROL_MATRIX.md` marks the corresponding controls as *planned, not enforceable*, and `docs/OPEN_QUESTIONS.md` Q-01 asks for a decision.

## 6. Alternative considered

**Monorepo** with path-filtered CI. Simpler coordination, one source of truth, atomic cross-cutting changes. Rejected because it hides the coordination problem this project exists to teach, and because infrastructure changes would share a commit stream with application changes — exactly the coupling a real platform team separates.

**One repository per microservice including the worker.** Rejected: the worker shares the domain model and the database schema with `aegis-shipment`; splitting it would create a distributed monolith with two release processes. It becomes its own repository only if independent scaling and release cadence are demonstrated (new ADR required).

## 7. Repository standards

Every repository has:

- `README.md` — what it is, how to build, how to test, what it does not do.
- `AGENTS.md` — role, verified commands, safe-edit boundaries, canonical context pointer.
- `LICENSE` (Apache-2.0) and a `NOTICE` where third-party attribution requires it.
- `.gitignore` — no secrets, no state, no build output.
- `.github/` — issue templates and a PR template where applicable.

Every repository's `AGENTS.md` points back to `aegis-project` for requirements and decisions. That pointer is the single source of truth; everything else is derived.
