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

`AEGIS-100` is the one approval a reviewer should scrutinise most. It is derived from a direct user instruction, not from a phase gate. If the user intended only local work, the repositories are empty of implementation and can be deleted without loss. **Rollback:** `gh repo delete zenops-labs/<name> --yes` for each of the five. Evidence: `coordination/reports/AEGIS-100/repository-creation.md`.

## Awaiting approval

| Task | Scope | Side effects | Cost | Status | Needs |
| --- | --- | --- | --- | --- | --- |
| `AEGIS-110` | Adopt ADR-0002 (three layers) and ADR-0004 (application topology) as the architecture baseline | written architecture decision; commits in `aegis-project` | $0 | **Awaiting approval** | explicit approval of the two ADRs |
| `AEGIS-111` | Decide Q-01: stay on GitHub Free (no enforced review on private repos) or pay for GitHub Team | plan change would be billed per user | **paid** if upgraded | **Awaiting approval** | user decision; no upgrade will be attempted without it |
| `AEGIS-020b` | Extend the emulator operation matrix (`CreateInternetGateway`, `CreateRouteTable`, `AssociateRouteTable`, `DescribeVpcs`, `sts`, `s3`, `iam`) and attempt `tofu apply` of the network module against it | local container and local files only | $0 | **Awaiting approval** | approval; it is the main input to the infrastructure design |
| `AEGIS-030`…`AEGIS-036` | Research package: EKS versions, Pod Identity vs IRSA, Gateway API, Argo CD vs Flux, Kyverno vs Gatekeeper, chart versions, OpenTofu provider and module versions | read-only research and doc drafts | $0 | **Awaiting approval** | approval of the research package |
| `AEGIS-050` | Build the four-day milestone backlog with dependencies and acceptance tests | doc writes | $0 | **Awaiting approval** | G1 milestone-scope approval |
| `AEGIS-120` | Invite the other two team members to `zenops-labs` | org membership change | $0 | **Awaiting approval** | usernames and explicit approval (Q-05) |

## Not requested

Everything that needs G2 or later: application implementation, CI/GitOps bootstrap, security integration, cloud provisioning (G3), load and failure experiments against cloud (G4), publication (G5).

## Standing prohibitions

These are never approved by implication:

- provisioning real AWS resources or incurring spend;
- changing repository visibility;
- inviting collaborators;
- publishing artefacts;
- installing global tools or community skills;
- deleting or rewriting shared Git history;
- recording account identifiers, credentials or credentials material in any file.
