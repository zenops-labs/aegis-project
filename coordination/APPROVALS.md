# Approvals register

**Status:** living record.
**Rule:** a task may not start until its row says `Approved`, with a date and the source of the decision. A phase gate approves a phase's *intent*, not the tasks inside it (D-008).

Status values: `Not requested` · `Awaiting approval` · `Approved` · `Rejected` · `Revoked` · `Superseded`.

## Recorded approvals

| Task | Scope | Side effects | Cost | Status | Date | Source |
| --- | --- | --- | --- | --- | --- | --- |
| `AEGIS-001` | G0 workspace audit: read all planning files, `git status`, detect toolchain and hardware, verify GitHub identity, org and repository state | none (read-only) | $0 | **Approved** | 2026-11-24 | master brief §0/§2: initial G0 audit and reconciliation authorised |
| `AEGIS-002` | Reconcile and write the control documentation: requirements, decisions, architecture, research, security, SRE, FinOps, learning, coordination, ADR drafts, issue templates | writes files in the local working tree only; no remote action | $0 | **Approved** | 2026-11-24 | master brief §0 and §5 |
| `AEGIS-003` | Initialize a local Git history for the control repository, preserving existing files; single initial commit | local commits on `main`; no push | $0 | **Approved** | 2026-11-24 | master brief §0 ("create an isolated local planning Git history only after checking the workspace") |
| `AEGIS-020` | Research the official AWS Emulator: build, run, and call the API locally | local container only; no AWS account, no cloud resource; telemetry disabled | $0 | **Approved** | 2026-11-24 | D-005 plus the user's instruction to initialize well; read-only with respect to AWS |
| `AEGIS-100` | Create the five private repositories under `zenops-labs` and push the initial scaffolds | new private repositories; no visibility change, no collaborator invite, no billing change | $0 | **Approved** | 2026-11-24 | user: "this is the dedicated gh org i've created for this project, use gh cli to do the things, initialize the project well" |
| `AEGIS-004` | Replace the Ruby validation script with a Go tool and record the tooling-language decision (D-109) | local files only; one vendored dependency added to the repository; CI workflow updated | $0 | **Approved** | 2026-11-24 | user: "why there is ruby code, i prefer go, rust, or cncf projects, latest, and most optimal" |
| `AEGIS-130` | Read-only production-readiness gap review across the control repository and four implementation repositories; write local report and handoff notes | local documentation only; no implementation, hosted changes, cloud resources, or spend | $0 | **Approved** | 2026-11-25 | user in Codex conversation: "you have approvals for all" |
| `AEGIS-131` | Review deployment readiness and write a local implementation handoff with scope, dependencies, outcomes and acceptance criteria | local documentation and coordination updates only | $0 | **Approved** | 2026-11-25 | user directly requested a Markdown deployment readiness handoff for another agent |
| `AEGIS-132` | Establish v1 contracts and integrate the local release and its handoff | five local working trees, local Git commits where permitted, owned local lab only | $0 | **Approved** | 2026-11-25 | owner directed execution of the local deployment readiness plan |
| `AEGIS-133` | Build the local Rust shipment service against the v1 contract with PostgreSQL, messaging and cache | shipment repository, owned local lab and local Git | $0 | **Approved** | 2026-11-25 | same owner instruction, local service work in Packet 2 |
| `AEGIS-134` | Build the local Rust REST edge with JWT and gRPC | API repository, owned local lab and local Git | $0 | **Approved** | 2026-11-25 | same owner instruction, local service work in Packet 2 |
| `AEGIS-135` | Build local Kubernetes desired state and Argo CD reconciliation | GitOps repository, owned local lab and local Git | $0 | **Approved** | 2026-11-25 | same owner instruction, local platform and delivery in Packets 1 and 4 |
| `AEGIS-136` | Build local cluster, release build and smoke automation | infrastructure repository, owned local lab and local Git | $0 | **Approved** | 2026-11-25 | same owner instruction, local platform in Packet 1 |

`AEGIS-100` is the one approval a reviewer should scrutinise most. It is derived from a direct user instruction, not from a phase gate. If the user intended only local work, the repositories are empty of implementation and can be deleted without loss. **Rollback:** `gh repo delete zenops-labs/<name> --yes` for each of the five. Evidence: `coordination/reports/AEGIS-100/repository-creation.md`.

## G1/G2 batch approval — 2026-11-25 (owner instruction)

The owner approved the whole remaining G1 and G2 batch in a single instruction rather than task by task. This is recorded as an **owner override of the D-008 per-task approval cadence**, made deliberately and not by implication. The override is recorded here because a batch approval that skips the backlog step would otherwise make `AEGIS-052` and `AEGIS-054` start without an approved definition, and the ADRs would be adopted without a separate review round.

Owner instruction: "alright approved, all, go and implement, notify is something is crtical and need my approval, start working".

| Task | Scope | Side effects | Cost | Status | Date | Source |
| --- | --- | --- | --- | --- | --- | --- |
| `AEGIS-110` | Adopt ADR-0002 (three layers) and ADR-0004 (application topology) as the architecture baseline | ADR status Proposed to Accepted with date and decider | $0 | **Approved** | 2026-11-25 | owner batch approval; ADRs adopted without a separate review round |
| `AEGIS-020b` | Extend the emulator operation matrix and attempt a real `tofu apply` of the network module against the emulator | local container and local files only; **no AWS account, no cloud resource** | $0 | **Approved** | 2026-11-25 | owner batch approval |
| `AEGIS-050` | Four-day milestone backlog with dependencies and acceptance tests | doc writes in `aegis-project` | $0 | **Approved** | 2026-11-25 | owner batch approval |
| `AEGIS-052` | Implement the `aegis-shipment` domain service | local code in `aegis-shipment`; no deployment | $0 | **Approved** | 2026-11-25 | owner batch approval; starts before `AEGIS-050` completes |
| `AEGIS-054` | Implement the `aegis-api` edge service | local code in `aegis-api`; no deployment | $0 | **Approved** | 2026-11-25 | owner batch approval; starts before `AEGIS-050` completes |
| `AEGIS-058` | Three-namespace platform with quota, RBAC and default-deny policy | manifests in `aegis-gitops`; no cluster created | $0 | **Approved** | 2026-11-25 | owner batch approval |

### Limits of this batch approval

It does **not** approve, and does not imply:

- creating an AWS account, credentials or any cloud resource (G3);
- real cloud spend of any amount (G3);
- pushing to or merging in any remote;
- changing repository visibility, inviting collaborators, or publishing (G5);
- installing the AWS CLI or any global tool. The AWS CLI is absent on this machine and the `aws agent-toolkit add-skill aws-emulator` route is **not** taken. The emulator is driven through the existing `Makefile` target and the documented Docker procedure, which needs no new global tool. If the owner wants the AWS CLI, that is a separate approval.
- installing a GitOps controller in a cluster. ADR-0005 is still unaccepted; `aegis-gitops` writes manifests only.

### Compensating action

Because the ADRs are adopted without a separate review round, each accepted ADR records that fact in its own decision record, and `docs/DECISIONS.md` labels the affected entries accordingly. If the owner later asks for changes to ADR-0002 or ADR-0004, the follow-up is a new change request, not a silent edit.

## Owner decisions — 2026-12-01: AWS validation window

The owner approved a **$15.00 USD spend ceiling** for a **2–3 day** validation window. This
is the first spend ceiling the project has had; D-006 deferred it until a verified estimate
existed, and the estimate now exists (see the cost table in the handoff report).

| Decision | Value | Consequence |
| --- | --- | --- |
| Spend ceiling | **$15.00 USD** | An `aws_budgets_budget` is created at this amount with alerts at 50% ($7.50) and 80% ($12.00). Budgets alert; they do not stop spend — the ceiling is only real if the teardown runs |
| Window | **2–3 days** | The cluster is destroyed inside the window. A fourth day exceeds the ceiling on control plane alone |
| Database | **In-cluster PostgreSQL 16**, not RDS | Zero database spend. `modules/data` (RDS) is deferred until after validation |
| Ingress | **AWS Load Balancer Controller** with Pod Identity | ~$0.55/day, about 11% of the ceiling |
| Nodes | **Graviton (`t4g`) only**, enforced by validation | The images are arm64-only; a validation block now fails the plan rather than failing at runtime |

### What this still does not authorise

- **`tofu apply` without a separate sign-off.** The ceiling approves the budget, not the
  apply. The owner reviews the plan resource summary and cost table first.
- Any spend outside the window, or any component not in the cost table.
- Amazon RDS, which the owner explicitly deferred.

### The honest risk

A monthly budget of $15 does not stop spend at $15. It emails. If the cluster survives the
window, the control plane alone is ~$2.40/day and the budget is breached within about a
week. **The teardown is the control.**

## Owner instruction — 2026-12-03: pre-screenshot hardening

The owner read an audit of the live cluster and instructed four changes before taking showcase
screenshots. Quoted, because the scope comes from the instruction and not from a phase gate:

> "Before I take my final showcase screenshots, fix the three architectural findings from your
> audit and verify each one live on `lab-aegis` (do **NOT** run `tofu destroy` yet)"

| Task | Scope | Side effects | Cost | Status | Date |
| --- | --- | --- | --- | --- | --- |
| `AEGIS-072` | Enable real VPC CNI NetworkPolicy enforcement through the EKS add-on, in OpenTofu | cluster-wide CNI adoption and rolling `aws-node` update; policies begin dropping traffic | ~$0 (no new resource; transient) | **Approved** | 2026-12-03 |
| `AEGIS-073` | Codify IMDSv2 (`http_tokens=required`, hop limit 1) in an `aws_launch_template` | node group replacement (rolling, create-before-destroy), transient extra nodes | a few cents for the overlap | **Approved** | 2026-12-03 |
| `AEGIS-074` | Identify the `kubectl` actor deleting `prod-sim` workloads, reconcile and seed the environment | namespace-scoped writes, no AWS resource change | $0 | **Approved** | 2026-12-03 |
| `AEGIS-075` | Update the showcase and deployment docs to the verified state, push to `aegis-gitops` | repository writes only | $0 | **Approved** | 2026-12-03 |

Explicitly **not** authorised by this instruction: `tofu destroy`, any change to the spend
ceiling, any change to repository visibility, and any claim of network isolation that is not
backed by a packet test.

## Owner instruction — 2026-12-03: publication

This section supersedes the visibility limit of `AEGIS-100` (which approved private
repositories with "no visibility change"). It does not change anything else `AEGIS-100`
approved. The owner gave this approval in a written message on 2026-12-03 that listed each
decision below. The words are the owner's; this file records the decisions, not a quote.

Recorded decisions, made by the owner and not by the agent:

- Git history is **accepted as it is**, with two exceptions the owner approved for rewrite:
  the workstation IP `112.134.158.234` is redacted from `aegis-project` history, and the
  `Co-Authored-By` trailers are removed from the six `aegis-gitops` PR #1 commits.
- The operator commit email is accepted as public metadata.
- The VPC and security group IDs that appear in history are accepted as public metadata.
  They identify a lab VPC and cluster security group that have been destroyed. They are not
  account identifiers. The AWS account ID is not recorded anywhere in this file.

| Task | Scope | Side effects | Cost | Status | Date | Source |
| --- | --- | --- | --- | --- | --- | --- |
| `AEGIS-101` | Change the visibility of all five `zenops-labs` repositories from PRIVATE to PUBLIC: `aegis-project`, `aegis-api`, `aegis-shipment`, `aegis-infrastructure`, `aegis-gitops` | repository visibility on GitHub; source code and history become readable by anyone; no collaborator invite, no publishing outside GitHub | $0 | **Approved** | 2026-12-03 | owner's written approval message, 2026-12-03, listing this decision |

Accepted identifiers, recorded so a later reader knows they were seen and allowed:

- Operator commit email: `warunaudarasam2003@gmail.com` (author metadata on every commit on `origin/main`).
- VPC: `vpc-077337fc53d932c8a` (in `aegis-gitops` history at `698a44d` and `729154e`).
- Cluster security group: `sg-03837fa5a3c939e81` (in `aegis-gitops` history, and in the
  `aegis-project` tree at `coordination/tasks.yaml`).

Rollback: `gh repo edit zenops-labs/<name> --visibility private --accept-visibility-change-consequences`.
Making a repository private again does not remove copies that were cloned or indexed while it
was public. This is the reason the approval exists.

## Awaiting approval

| Task | Scope | Side effects | Cost | Status | Needs |
| --- | --- | --- | --- | --- | --- |
| `AEGIS-111` | Decide Q-01: stay on GitHub Free (no enforced review on private repos) or pay for GitHub Team | plan change would be billed per user | **paid** if upgraded | **Awaiting approval** | user decision; no upgrade will be attempted without it |
| `AEGIS-030`…`AEGIS-036` | Research package: EKS versions, Pod Identity vs IRSA, Gateway API, Argo CD vs Flux, Kyverno vs Gatekeeper, chart versions, OpenTofu provider and module versions | read-only research and doc drafts | $0 | **Awaiting approval** | approval of the research package |
| `AEGIS-120` | Invite the other two team members to `zenops-labs` | org membership change | $0 | **Awaiting approval** | usernames and explicit approval (Q-05) |
| `AEGIS-061` | Local k3d cluster with Cilium CNI and Hubble | local Docker containers only; no cloud resource | $0 | **Approved** | 2026-11-25 | owner instruction: production-grade networking, Cilium and eBPF |
| `AEGIS-062` | CI pipelines, trivy/gitleaks scanning, SBOM, canonical contract pinning | workflow files and local code; no push, no PR | $0 | **Approved** | 2026-11-25 | owner instruction: automated DevOps, industrial best practice |
| `AEGIS-063` | Observability stack, dashboards as code, alerts and runbooks | manifests and local files | $0 | **Approved** | 2026-11-25 | owner instruction: monitoring and observability must be there |
| `AEGIS-064` | Argo CD GitOps, ApplicationSet promotion, EKS best-practices guide | manifests and documentation; controller installed locally | $0 | **Approved** | 2026-11-25 | owner instruction: automated GitOps; ADR-0005 accepted |
| `AEGIS-056` | Supply-chain pipeline with SBOM, scanning, signing and admission verification | CI workflow changes in three repositories; signing identity needed | $0 locally | **Awaiting approval** | `cosign` is not installed and installing global tools needs explicit approval; ADR-0007 accepted but rule 4 is audit-only |
| `AEGIS-065` | Load baseline and failure experiments (k6) | local containers only | $0 | **Awaiting approval** | needs a working cluster first (AEGIS-061) |
| `AEGIS-066` | EKS, RDS, IAM, ECR and state-bootstrap modules plus the AWS readiness assessment | local files and emulator only; no AWS account, no credentials, no apply | $0 | **Approved** | 2026-11-25 | owner instruction: "bring the whole project cloud deployment ready" |
| `AEGIS-067` | Container images, digests and the build pipeline | local Docker and local k3d only; no registry push | $0 | **Approved** | 2026-11-25 | owner instruction: complete the things on local |
| `AEGIS-068` | In-cluster PostgreSQL 16 (arm64) in `aegis-data`, replacing the ad-hoc pod; `modules/data` and RDS deferred | manifests and documentation only; no RDS, no `modules/data` | $0 — no managed database, so no DB spend | **Approved** | 2026-12-01 | owner decision 1A: lowest-cost in-cluster database for testing |
| `AEGIS-069` | AWS Load Balancer Controller with EKS Pod Identity, plus the Ingress in the environment overlays | local manifests and one Helm chart version; the controller is installed locally only | $0 until an ALB is created by a real cluster. See the ceiling below | **Approved** | 2026-12-01 | owner decision 2B: implement production ingress |
| `AEGIS-071` | Graviton guardrail on `node_instance_types`; `aws_budgets_budget` at USD 15.00 with 50% and 80% alerts | local OpenTofu only; the budget is created by `tofu apply`, which is **not** approved | $0 now; USD 15.00 ceiling when applied | **Approved (ceiling recorded)** | 2026-12-01 | owner decision 3A and 4B |

### `AEGIS-069` and `AEGIS-071` — the spend ceiling, and what it authorises

The owner approved a **USD 15.00 ceiling for a 2–3 day validation window**.
That is a ceiling, not an authorisation to apply. `tofu apply` against real AWS
remains **not approved** and still requires the owner's explicit go-ahead after
reading the plan and the cost table in `docs/finops/VALIDATION_WINDOW_COST.md`.

The distinction matters because a budget is a *detector*, not a *control*: AWS
Budgets notifies, it does not cap. A run that reaches the threshold keeps
spending until it is destroyed, and the budget's own cost is USD 0 only because
the first two budget actions per account are free.

What the ceiling does authorise: building and validating everything up to the
apply boundary locally, which is what `AEGIS-068`, `AEGIS-069` and `AEGIS-071`
describe.

**Destroy remains mandatory and is not delegable to memory.** Every resource
carries `expiry`; the teardown order is in `docs/finops/TEARDOWN_PLAN.md`.

### `AEGIS-062` — what was and was not done, 2026-11-25

Done: both services pin the canonical contracts with a verified checksum; both have
a CI workflow with SHA-pinned actions and per-job permissions; the scanners were run
locally in both directions; `docs/security/SUPPLY_CHAIN.md` records the labels.

Not done, and not implied by this approval: no workflow has executed, because there
is no runner. No image is signed. `cosign` was not installed. Nothing was pushed.
`coordination/repositories.yaml` `tested_combination` is still `null` for that reason.

Incidental finding worth passing on: `tools/validate` parses `coordination/task-schema.json`
as JSON but does **not** validate `tasks.yaml` against it; `checkTasks` decodes into a
struct and ignores unknown keys. An undocumented field added to a task is silently
accepted. Raised as a follow-up, not fixed in `AEGIS-062`.

## Not requested

Cloud provisioning (G3), load and failure experiments against cloud (G4), publication (G5), and the AWS CLI installation raised on 2026-11-25.

## Standing prohibitions

These are never approved by implication:

- provisioning real AWS resources or incurring spend;
- changing repository visibility;
- inviting collaborators;
- publishing artefacts;
- installing global tools or community skills;
- deleting or rewriting shared Git history;
- recording account identifiers, credentials or credentials material in any file.
