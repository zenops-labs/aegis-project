# Project Aegis — decision log

**Status:** living document. Last reconciled 2026-11-24 (G0).
**Statuses:** `Confirmed` (user stated it) · `Provisional` (recommended, awaiting validation or an ADR) · `Open` (missing input or prerequisite).
**Rule:** do not reopen `D-001`–`D-008`. A discovered contradiction is filed as a change request, not silently resolved.

---

## Part A — Confirmed user decisions

Provenance for all eight: the user's final discovery answers, 2026-11-24, recorded in master brief v1.1 §0.1.

### D-001 — Five-repository polyrepo — **Confirmed**
`aegis-project`, `aegis-api`, `aegis-shipment`, `aegis-infrastructure`, `aegis-gitops`.
A sixth repository requires a new approved ADR. Shared IaC modules stay inside `aegis-infrastructure` until they have independent consumers and a release need.
**Remaining:** exact remote paths and creation at G1.

### D-002 — Dedicated GitHub organization — **Confirmed**
Ownership by a dedicated organization rather than a personal account. Candidate must be verified for slug, ownership, plan and policies before creation; no fallback to personal ownership without approval.
**Resolved in G0:** the org already exists as **`zenops-labs`**, GitHub **Free** plan, membership `admin` for `WarunaUdara`. Verified by `gh api orgs/zenops-labs`.

### D-003 — Private first, public after review — **Confirmed**
Private creation only at G1. Visibility changes are a G5 action, per repository, after licence, secret, history and claim review.

### D-004 — Four-day first milestone, then later labs — **Confirmed**
The four days are a milestone, not the project. Later labs have no confirmed duration and no automatic implementation authority.

### D-005 — Official AWS Emulator — **Confirmed**
`aws/aws-emulator`, not LocalStack. LocalStack is a documented contingency only, and switching product requires a change approval.
**Verified in G0:** released 2026-11-11; repository `aws/aws-emulator`, CC0-1.0, current release `v1.0.603` (2026-11-24); in-memory state; HTTP 501 for unimplemented operations; no prebuilt container image; macOS/Windows run it via Docker; telemetry on by default; official docs state it is not for production workloads or for testing security.

### D-006 — Spend ceiling deferred — **Confirmed**
No number is requested or assumed before a verified itemised estimate. The $25–40 figure in an earlier note is a planning target only. Credits are not a hard cap and eligibility is unverified.

### D-007 — Apache-2.0 — **Confirmed**
Licence choice settled. Not publication approval. Project code is Apache-2.0 with attribution in `NOTICE`; third-party redistribution is reviewed as dependencies are introduced.

### D-008 — Human approval per major task — **Confirmed**
A gate approval does not approve every task inside it. Each major task carries its own approval record in `coordination/APPROVALS.md` and its own entry in `coordination/tasks.yaml`.

**Deviation recorded 2026-11-25.** The owner approved the whole remaining G1/G2 batch in one instruction ("alright approved, all, go and implement"). Six tasks were therefore approved at once rather than one at a time. This is a deliberate owner override of the cadence in this decision, not a weakening of it. The scope limits of that batch are written in `coordination/APPROVALS.md` under "Limits of this batch approval", and they exclude cloud resources, spend, pushing, visibility changes, collaborator invites and global tool installation. D-008 itself is not amended; the override is recorded so a later reader does not conclude the cadence was abandoned.

---

## Part B — Provisional engineering decisions

These are recommendations with reasons. None is a user requirement. Each becomes binding only through an approved ADR, and each names what would overturn it.

### D-101 — Three-layer environment model — **Confirmed via ADR-0002 (2026-11-25)**
Layer 1 local Kubernetes, Layer 2 AWS Emulator, Layer 3 real AWS. The layers are not interchangeable; success in Layer 2 proves nothing about Layer 3.
**Adopted:** ADR-0002 moved from Proposed to Accepted on 2026-11-25 under the owner's batch approval. That adoption did not include a separate review round; the limitation is recorded inside the ADR.
**Overturned if:** the emulator gains faithful EKS/VPC/node capability (re-verify each release; it ships almost daily).

### D-102 — Emulator is an API-acceptance layer, not a cluster — **Confirmed via ADR-0002 (2026-11-25), evidence-backed**
Verified by direct call on 2026-11-24 (emulator `v1.0.603`): `CreateVpc`, `CreateSubnet`, `CreateSecurityGroup`, `EKS CreateCluster`, `EKS CreateNodegroup` and `RDS CreateDBInstance` all return 200. The emulated RDS endpoint serves a **real PostgreSQL wire protocol** server.
Not established: that nodes run, that pods schedule, that the emulated cluster's Kubernetes API is complete, that IAM authorises, or that the RDS auth path works.
Consequence: `aegis-infrastructure` splits into `modules/` (cloud, applied against the emulator for API acceptance, against AWS only at G3) and `local/` (the same network and cluster modules applied locally). Layer 2 may prove "our infrastructure code talks to the AWS API correctly". It may not prove a working cluster, a security control, or network behaviour. Real workloads stay in Layer 1; a native PostgreSQL container stays the application database.
**Correction record:** an earlier draft of this decision claimed `CreateSubnet` was unimplemented, based on an open issue file. Direct testing disproved it. The lesson is recorded in `docs/research/EMULATOR_COVERAGE.md` §2.
**Evidence:** `coordination/reports/AEGIS-020/aws-emulator-smoke-test.md`.

### D-103 — k3d as the primary local Kubernetes — **Provisional**
k3d v5.9.0 is installed and runs k3s in Docker. Chosen over kind for lower memory cost on 16 GB laptops and a built-in local registry that makes image promotion a real exercise. kind stays the documented alternative and the CI option.
**Rejected for now:** k3s installed directly on the host — no clean uninstall story on three machines, and Docker is already present.
**Constraint:** create the cluster with the bundled Traefik and ServiceLB disabled so the ingress decision stays explicit.
**Overturned if:** Docker Desktop/colima performance on the Windows machines makes k3s-in-Docker impractical, or if a lab needs upstream-faithful behaviour that k3s changes.

### D-104 — Port-forward baseline before ingress — **Provisional**
Day 1 and 2 expose services with `kubectl port-forward` and in-cluster DNS. One ingress/gateway solution is selected later, after Gateway API, EKS/ELB, TLS and cost research. Baseline private access is acceptable; no public authenticated plaintext endpoint, ever.
**Overturned by:** ADR-0006.

### D-105 — Signed JWT validation, no identity provider — **Provisional**
Short-lived tokens, signature/issuer/audience/expiry checks, a local token fixture generator, no real users and no public token-minting endpoint. A heavyweight IdP is not required to demonstrate the platform controls.
**Overturned by:** a lab that genuinely needs delegated authorisation flows.

### D-106 — One primary tool per responsibility — **Confirmed as a principle** (restated from R-020), tool selection **Provisional**
Candidates and the pending comparison live in `docs/research/TOOL_MATRIX.md`. Nothing is installed by this decision.

### D-107 — Deferred tooling — **Provisional**
Cilium, Hubble, service mesh, Falco/Tetragon, KEDA, Karpenter, Argo Rollouts, profiling, OpenCost and chaos frameworks are **not** in the four-day milestone. Each needs its own value case, cost and approval. Argo Rollouts and signed-image admission are the strongest first candidates after the milestone.

### D-108 — Single cluster, three namespaces — **Confirmed for the lab (R-011)**, implementation **Provisional**
`dev`, `staging`, `prod-sim` namespaces with per-namespace RBAC, quotas, default-deny network policy, separate DB roles, NATS subjects/credentials and cache namespaces. Documented as soft isolation. The enterprise comparison (accounts, clusters, SCPs) is written, not built.

### D-109 — Repository tooling is Go; services are Rust; operators are CNCF — **Confirmed** (owner instruction, 2026-11-24)
Owner instruction: "I prefer Go, Rust, or CNCF projects, latest, and most optimal."

The split it implies:

| Layer | Language | Why |
| --- | --- | --- |
| Application services | Rust | Chosen in ADR-0004 for the request path: no GC pause, memory safety, one static binary |
| Repository and build tooling | Go | Compiles to one binary with no interpreter to drift, is the language most CNCF tooling is written in, and the toolchain is already on every participant machine |
| Anything an operator runs | A CNCF project | Do not hand-write what a maintained project already does |

Why the earlier Ruby validator was wrong, recorded because it was a real mistake: macOS ships Ruby 2.6.10, end-of-life since April 2021 and unpatched. A check that gates commits touching security controls must not run on an abandoned interpreter, and Ruby appeared nowhere else in the project. It also carried a live bug: `%w[Ready "In progress"]` yields `["Ready", "\"In progress\""]`, so the "major task cannot start unapproved" gate never fired for `In progress`.

Consequence: `tools/validate` is a Go module with one vendored dependency (`go.yaml.in/yaml/v3`, Apache-2.0/MIT), so validation needs no network and cannot drift. Interpreters are not added to the toolchain for scripting.

**Overturned by:** a measured build-time or ergonomics problem that justifies a different tooling language, recorded as a new decision.

---

### D-110 — In-cluster PostgreSQL for the validation window, RDS deferred — **Confirmed** (owner decision 1A, 2026-12-01)

PostgreSQL 16 runs as a workload in `aegis-data`. No `modules/data`, no RDS.

| Considered | Rejected because |
| --- | --- |
| RDS via `modules/data` | Adds a managed instance to every plan, slows apply and destroy, and cannot be torn down and rebuilt as fast as a pod. The validation window is about proving the platform, not the database vendor |
| In-cluster PostgreSQL (**chosen**) | Zero database spend, one `apply` and `destroy`, and the same image contract the services already use |

**Cost of the choice, stated rather than glossed:** `emptyDir` means the database does not survive a pod restart, and `scripts/reseed-dev.sh` exists because that is true. This is acceptable for a validation window and unacceptable for anything holding real data. Revisiting it is a new decision, not a configuration change.

The image is 16 (owner's choice) while the earlier ad-hoc pod ran 17. The divergence is recorded in `aegis-gitops/platform/data/postgres.yaml` rather than silently reconciled.

**Overturned by:** a requirement that data survive a restart, or a decision to measure RDS behaviour as part of the exercise.

---

### D-111 — Graviton node types are enforced in IaC, not in documentation — **Confirmed** (owner decision 3A, 2026-12-01)

`node_instance_types` carries an OpenTofu `validation` that rejects any type outside `t4g|m6g|m7g|c6g|c7g|r6g|r7g`. The container images are `linux/arm64` only, so an x86 node would fail at runtime with `exec format error` — a failure whose error message names nothing an operator can act on.

A comment saying "keep this arm64" is not a control: it is read by the person who wrote it and by nobody else. A `validation` block fails the plan, before anything is created, and names the reason.

**Overturned by:** building multi-arch images, at which point the guard moves from the node type to the image pipeline.

---

### D-112 — A USD 15.00 spend ceiling for a 2–3 day window — **Confirmed** (owner decision 4B, 2026-12-01)

An `aws_budgets_budget` at USD 15.00 with notifications at 50% (USD 7.50) and 80% (USD 12.00). The itemised estimate is `docs/finops/VALIDATION_WINDOW_COST.md`.

**What must not be misread:** an AWS budget is a detector. It emails; it does not cap. Reaching USD 15.00 does not stop a running cluster — destroying it does. The ceiling answers "what will I accept being charged", not "what will prevent it".

The estimate puts a tidy 3-day window at USD 14.11, which is 94% of the ceiling. Spot-to-on-demand alone breaches it. The recorded recommendation is **2 days**.

`tofu apply` against real AWS remains **not approved**. The ceiling is a precondition for asking, not the permission itself.

**Overturned by:** a revised estimate with headroom, or a larger ceiling approved in `coordination/APPROVALS.md`.

---

### D-113 — NetworkPolicy enforcement is a dataplane property, owned in IaC — **Confirmed** (owner instruction, 2026-12-03)

A `NetworkPolicy` object is an instruction to a dataplane. Without an enforcing agent it is a document. On this cluster the policies were applied for weeks while `aegis-dev -> aegis-staging:50051` stayed reachable, because the VPC CNI ran with `--enable-network-policy=false` and no policy agent existed.

The decision is that enforcement is set on the `vpc-cni` add-on in `aegis-infrastructure`, not by a `kubectl` step and not by a DaemonSet argument edited by hand. Two consequences are part of the decision, not afterthoughts:

- The add-on is **adopted** with `resolve_conflicts_on_create = OVERWRITE`. `PRESERVE` would leave the self-managed pod spec in place while reporting the add-on active: healthy and enforcing nothing.
- The CNI version is **pinned to the build already running**. Adoption is already sensitive; changing the config and the version in one step makes a failure unattributable.

The claim this enables is testable and is the only one accepted: a packet from one environment to another times out while the shared data plane still answers. The test is `tools/verify-network-policy.sh`, and it distinguishes a timeout (drop) from a reset (no listener).

**Overturned by:** a CNI that enforces policies without the add-on, or a cluster whose nodes cannot run the add-on for a documented reason. Either way the packet test stays.

---

## Part C — Open items

| ID | Question | Blocks | Needed at |
| --- | --- | --- | --- |
| Q-01 | GitHub organisation plan: stay on Free and accept no branch protection on private repos, or pay for Team (~$4/user/month). **Verified:** Free refuses both rulesets and branch protection on private repos (403) | Protected branches, required reviews, enforced CODEOWNERS | **Now** — decision needed |
| Q-02 | Windows laptop preflight results (architecture, WSL2, Docker, disk) | Whether the four-day plan runs on all three machines | Before day 1 |
| Q-03 | AWS account, MFA, region, quota and credit eligibility | Any Layer 3 work | G3 |
| Q-04 | Maximum out-of-pocket spend and total lab cost cap | Real apply | G3, after the estimate |
| Q-05 | Second and third participant GitHub accounts for org membership | Collaboration, review rotation | G1 follow-up |
| Q-06 | Ingress/gateway choice (AWS load balancer vs Gateway API implementation) | Cloud exposure path | ADR-0006, G2 |
| Q-07 | GitOps controller (Argo CD vs Flux) | Delivery design | ADR-0005, G2 |
| Q-08 | Backup/restore mechanism against RDS for RPO/RTO evidence | SRE evidence | G4 |
| Q-09 | Authorship and public contribution workflow | Publication | G5 |
| Q-10 | Contract publication: independent `aegis-contracts` repo vs versioned files in `aegis-project` | Cross-repo versioning | ADR-0003, G2 |
