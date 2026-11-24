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

---

## Part B — Provisional engineering decisions

These are recommendations with reasons. None is a user requirement. Each becomes binding only through an approved ADR, and each names what would overturn it.

### D-101 — Three-layer environment model — **Provisional**
Layer 1 local Kubernetes, Layer 2 AWS Emulator, Layer 3 real AWS. The layers are not interchangeable; success in Layer 2 proves nothing about Layer 3.
**Overturned if:** the emulator gains faithful EKS/VPC/node capability (re-verify each release; it ships almost daily).

### D-102 — Emulator is an API-acceptance layer, not a cluster — **Provisional, evidence-backed**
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
