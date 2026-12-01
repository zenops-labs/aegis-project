# Current state

**As of:** 2026-11-25. **Phase:** G0 complete; G1 complete; G2 in progress (two
services have code and CI workflows; none of it has run in CI).
**Derived from:** `coordination/tasks.yaml`. If they disagree, the registry wins and this file is stale.

## One-paragraph summary

The control documentation is written and reconciled against the user's eight confirmed decisions. The five private repositories exist under `zenops-labs`. The official AWS Emulator was built, run and called locally, which corrected a wrong conclusion about its capabilities and produced the most important architectural finding of the phase. Both Rust services now exist with tests, and both consume the canonical contracts under a mechanically verified pin. Both have a CI workflow, but **no workflow has ever executed**: there is no runner, so the pipelines are written and unproven, and that is the single most important open fact. No image is signed, no AWS account exists, no cloud resource has been created, and nothing is public.

## Done

| Item | Evidence |
| --- | --- |
| Workspace audit, toolchain and hardware verification | `docs/research/COMPATIBILITY.md` §1, `docs/PROJECT_BRIEF.md` §6 |
| GitHub identity and organisation verified (`zenops-labs`, Free plan, admin) | `gh api orgs/zenops-labs`, recorded in `docs/PROJECT_BRIEF.md` §6 |
| Requirements R-001–R-020 recorded | `docs/REQUIREMENTS.md` |
| D-001–D-008 recorded as confirmed, not reopened | `docs/DECISIONS.md` |
| Open questions reconciled; only Q-01, Q-02, Q-05 block work | `docs/OPEN_QUESTIONS.md` |
| Architecture HLD plus five LLD drafts | `docs/ARCHITECTURE.md`, `docs/architecture/` |
| Eight ADRs (one accepted, seven proposed) | `docs/adr/` |
| Threat model and control matrix | `docs/security/` |
| SLO specification and experiment plan | `docs/sre/` |
| Cost model structure and teardown plan | `docs/finops/` |
| Curriculum and lab template | `docs/learning/` |
| AWS Emulator smoke test (built, ran, 10 operations called) | `coordination/reports/AEGIS-020/aws-emulator-smoke-test.md` |
| Emulator coverage matrix with observed results | `docs/research/EMULATOR_COVERAGE.md` |
| Skill audit, including the lockfile hash mismatch finding | `docs/research/SKILL_AUDIT.md` |
| Agent protocol, approvals register, task registry, schema | `coordination/` |
| Five private repositories created with initial scaffolds | `coordination/reports/AEGIS-100/repository-creation.md`, `gh repo list zenops-labs` |
| GitHub plan limitation verified by test, not inference (rulesets and branch protection both 403) | `docs/research/SOURCES.md` S-12b, `docs/security/CONTROL_MATRIX.md` PROC-01/02 |
| Validation workflow green on both pushed commits | `gh run list --repo zenops-labs/aegis-project` |
| `make validate` passes locally; Gitleaks found no leaks in the working tree | run output recorded in the commit message trail |
| Both services consume the canonical contracts under a verified pin (AEGIS-062) | `contracts/PINNED_CONTRACT` + `scripts/verify-contract-pin.sh` in `aegis-api` and `aegis-shipment`; verified exit 0 matching and exit 1 with one line appended |
| CI and supply-chain workflows written for both services (AEGIS-062) | `.github/workflows/ci.yml` in each; every action SHA-pinned, every job with its own `permissions:` |
| Supply-chain labels recorded per R-012 (AEGIS-062) | `docs/security/SUPPLY_CHAIN.md`, `CONTROL_MATRIX.md` section 3 |
| trivy dependency gate, gitleaks history scan, SBOM generation verified locally, in both directions | commands and exit statuses in `docs/security/SUPPLY_CHAIN.md` |
| Ruby validator replaced by a Go tool (`tools/validate`), with its own tests and a vendored dependency | `tools/validate/`, `docs/DECISIONS.md` D-109, AEGIS-004 |

## Not done, deliberately

- No application code: needs G2.
- No CI/GitOps implementation: needs G2.
- **No workflow in any repository has ever executed.** There is no runner, so every
  CI file is `Implemented` and not `Tested`. Recorded as the lead finding of AEGIS-062.
- **No image is signed and no image exists.** `cosign` is not installed, neither
  service has a Dockerfile, and `AEGIS-056` is `Awaiting approval`. Signing is
  `Deferred` and stated as not implemented, which is stronger than "audit-only".
- **`aegis-project` is unpushed with `contracts/`.** The pinned commit
  `8333673` is fetchable only from the local clone, so the CI route of the pin
  script cannot succeed yet and `tested_combination` remains `null`.
- **`tools/validate` does not validate `tasks.yaml` against `task-schema.json`.**
  `checkTasks` decodes into a struct and ignores unknown keys, so an undocumented
  task field is silently accepted. Follow-up, not fixed in AEGIS-062.
- No AWS account work, no provisioning, no spend: needs G3. `tofu apply` is **not
  approved** even though the USD 15.00 ceiling is recorded (AEGIS-070).
- **`modules/data` (RDS) is deliberately not built.** The owner chose in-cluster
  PostgreSQL 16 for the validation window (decision 1A, AEGIS-068). The database
  is `emptyDir`, so data does not survive a pod restart. This is recorded, not
  hidden; `scripts/reseed-dev.sh` rebuilds it.
- **The ALB controller cannot run on the local cluster.** It exits at startup
  because there is no EC2 metadata service to read a region from. It is
  deployed and left in `CrashLoopBackOff` deliberately, so nobody reads its
  presence as proof that ingress works. Verified behaviour, first real
  reconcile is deferred to the first AWS deployment.
- **NATS is unmanaged** in `aegis-data`. It is an ad-hoc Deployment from an
  earlier phase with no manifest in `aegis-gitops`. The namespace's default-deny
  policy selected it and made it unreachable until `allow-ingress-nats` was
  added. Bringing it under management is a follow-up.
- No load or failure experiment executed: needs G2/G4.
- No visibility change: needs G5.
- No collaborator invited: needs approval and usernames.
| Windows preflight not run: nobody has executed the script on those machines. |
| Local k3d cluster with Cilium 1.20.5, Hubble enabled, measured at 1.76 GiB node container | `coordination/reports/AEGIS-061/cluster-and-cilium.md`, `aegis-gitops` commits `bf13ad8`, `7443cbe`, `e29ec93` |

## Key findings a next agent must not lose

1. **The emulator is more capable than its issue tracker suggests.** `CreateVpc`, `CreateSubnet`, `CreateSecurityGroup`, EKS `CreateCluster`, `CreateNodegroup` and RDS `CreateDBInstance` all return 200 today; the emulated RDS endpoint is a real PostgreSQL wire server. An earlier document in this repository claimed otherwise and was corrected. **Test before designing.**
2. **It still does not run a node, schedule a pod, authorise IAM or route a packet.** Accepted API calls are not a working cluster.
3. **GitHub Free cannot enforce review on private repositories.** This is recorded as an unenforced control, not hidden, and is Q-01.
4. **`skills-lock.json` does not verify** against the installed skill files. Provenance is unresolved (AEGIS-021).
5. **Docker is colima**, verified working; a port-53 forwarding warning was observed and not investigated.
6. **Tooling language is Go, services are Rust (D-109).** The previous Ruby validator ran on macOS system Ruby 2.6.10, end-of-life since 2021, and hid a YAML bug: two `acceptance` criteria in `tasks.yaml` were mappings, not strings, because `- If Free: …` is valid YAML for a mapping. The Go tool decodes strictly and caught it.
7. **`make validate` needs no network.** The only dependency is vendored, so a fresh clone validates offline.

## Next concrete action

1. **Re-authenticate AWS** (`aws login --region ap-southeast-2 --profile aegis`).
   The session expired, so the authoritative `tofu plan` resource count could not
   be produced. A plan needs credentials to render.
2. **Run `tofu plan` and read `docs/finops/VALIDATION_WINDOW_COST.md`.** A 3-day
   window lands at ~USD 14.11 against the USD 15.00 ceiling — 94% of it, with
   USD 0.89 of margin. Falling back from Spot to on-demand alone breaches it.
   Plan for **2 days**, not 3.
3. **Only then decide whether to apply.** Applying is not authorised by the
   ceiling; it needs its own explicit go-ahead.

Deferred and awaiting the owner, not blocking:

- Q-01 — GitHub plan: stay Free with advisory controls, or pay for Team.
- AEGIS-110 — accept or amend ADR-0002 and ADR-0004.
- AEGIS-020b — approve extending the emulator matrix.

See `coordination/HANDOFF.md` for the exact prompts.
