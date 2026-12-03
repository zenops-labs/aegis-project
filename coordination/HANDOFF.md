# Handoff

**For:** the next agent or the next human picking this up.
**Read first:** `coordination/CURRENT_STATE.md`, then `coordination/APPROVALS.md`, then `coordination/tasks.yaml`.

## Publication and local cleanup, 2026-12-03 (read this first)

- All five repositories are PUBLIC (AEGIS-101). The approval is in `APPROVALS.md`.
- `aegis-project` `main` is at `fa8f67d` or later. It holds AEGIS-130 to AEGIS-136 and the
  AEGIS-101 registry entry. `tasks.yaml` has no live security group IDs.
- **Not published, deliberately.** The local `contracts/` tree and `DEPLOYMENT_READINESS_PLAN.md`
  in the e2e folder differ from the canonical `shipment.proto` on `main`. A contract change needs
  its own decision under ADR-0003 rule 1. They are kept in the local archive.
- **Unpushed local line.** Each repository has a second clone at `.delta/clones/h6b5a2kkp0w5/`
  with commits that are not on `origin/main`: aegis-project 14, aegis-api 7, aegis-shipment 13,
  aegis-infrastructure 7, aegis-gitops 9, plus uncommitted files in two of them. Nothing in this
  work was pushed. Do not delete those clones without an owner decision.
- Local folders were **not** deleted in this pass, for the reason above. The archive holds a
  copy of each folder, including `.delta/`.

## Verification pass, 2026-12-03 (resume here)

**Status:** not stuck. The AWS login was renewed during the pass. Nothing in AWS was
changed by this pass, and `tofu destroy` was not run and is not approved. The
`aegis-infrastructure` commit `47ef733` has since been pushed, so the "not pushed"
items below are closed.

### What was checked live, and what it showed

| Item | Result | Evidence |
| --- | --- | --- |
| NetworkPolicy enforcement is on | Yes. The enforcer is the `aws-eks-nodeagent` container, image `aws-network-policy-agent:v1.4.0-eksbuild.4`, `--enable-network-policy=true` | `kubectl -n kube-system get ds aws-node`; `aws eks describe-addon` ACTIVE, `enableNetworkPolicy: "true"` |
| Packet test | Passes, exit 0. Cross-namespace denied with RST, not a silent drop. Data plane and DNS open | `aegis-gitops/tools/verify-network-policy.sh` |
| IMDSv2 codified | Yes, in `aegis-infrastructure` commit `47ef733`, local only. `tofu plan` reads no changes. All three instances `HttpTokens=required`, hop limit 1 | `tofu plan -detailed-exitcode` in `envs/lab`, exit 0; `describe-instances` |
| prod-sim deleter | This workstation's `kubectl/v1.36.3 (darwin/arm64)` under `AccountFullAccessRole`, between 2026-12-02 16:52Z and 17:10Z. No later deletes. No local `kubectl`, `verify` or `smoke` process running | CloudWatch `/aws/eks/lab-aegis/cluster`, `kube-apiserver-audit` streams |
| ALB end to end | 8 of 8 PASS, exit 0 | `scripts/smoke-test.sh aegis-dev` with a discovery-only shim outside the repo |
| ALB health | `/healthz` 200, `/readyz` 200, unauthenticated create 401 | `curl` to the ALB host |
| Argo CD applications | 4 of 4 `Synced` / `Healthy` at the start of the session. Not re-read after the login expired | `kubectl -n argocd get applications` |

### Decisions the owner must make

1. **Done:** `aegis-infrastructure` `47ef733` is on `zenops-labs/aegis-infrastructure`
   `main`. The owner asked for it in the 2026-12-03 instruction. No owner decision is open.
2. **Seed `prod-sim` or not.** `scripts/seed-env.sh aegis-prod-sim` deletes the
   shared `aegis-data` Postgres pod. The database is `emptyDir`, so the seed wipes
   every environment's data, including `dev`, which the screenshots use. `prod-sim`
   is already `Synced` and `Healthy`, so the seed is not needed for the Argo goal.
   I did not run it. If you want it, expect `dev` data to be gone and the smoke test
   to need re-running.

### What the next agent must not do

- Do not treat the `aws-network-policy-agent` name as a container. It is the image.
- Do not re-state the denial as a timeout. It is an RST on this dataplane.
- Do not put the account ID, the workstation's public IP or the `lt-` template ID
  into any committed document. The showcase deliberately omits them.

## AEGIS-072 / 073 / 074 / 075 — enforcement, IMDSv2, prod-sim, docs (2026-12-03)

**State:** Done, measured on the live cluster. Cluster `lab-aegis` is still
running and **has not been destroyed**. Screenshots are the next step, then
teardown.

Decision taken by the owner: **D-113**, NetworkPolicy enforcement is a dataplane
property and is owned in `aegis-infrastructure`, not by a `kubectl` step.

### What changed

| Repository | Change | Commit |
| --- | --- | --- |
| `aegis-infrastructure` | `aws_launch_template.nodes` (IMDSv2 required, hop limit 1, no SSH), `node_group_name_prefix`, `launch_template` on the node group, `aws_eks_addon.vpc_cni` with `enableNetworkPolicy=true` | local worktree, not yet pushed |
| `aegis-gitops` | `base/network/40-allow-alb-ingress.yaml`, `tools/verify-network-policy.sh`, smoke-test payload fixes, docs | `c354b75`, `729154e` on `main` |
| `aegis-project` | D-113, AEGIS-072–075, this handoff | this commit |

### Verified, with the command

| Check | Command | Result |
| --- | --- | --- |
| Enforcement is on | `aws eks describe-addon --addon-name vpc-cni` | `ACTIVE`, `enableNetworkPolicy: "true"` |
| The agent is running | `kubectl -n kube-system get ds aws-node -o wide` | third container `aws-network-policy-agent` |
| Cross-namespace traffic denied | `./tools/verify-network-policy.sh` | dev -> staging:50051 and :8080 denied (RST) |
| Data plane still open | same | postgres:5432 and nats:4222 open, DNS resolves |
| IMDSv2 | `aws ec2 describe-instances` on all three | `HttpTokens=required`, hop 1, cluster SG only |
| No drift | `tofu plan -detailed-exitcode` | `No changes. Your infrastructure matches the configuration.` |
| Node group | `aws eks describe-nodegroup` | `ACTIVE`, 3 Ready, launch template attached |
| Applications | `kubectl -n argocd get applications` | 4/4 `Synced Healthy` |
| End to end through the ALB | `./scripts/smoke-test.sh aegis-dev` | 8/8, 201 / 200 / 200 / 200 / 409 / 3 events |

### The three findings, and why each mattered

1. **Policies were enforced by nothing.** The VPC CNI ran with
   `--enable-network-policy=false`. The measurement that proved it was a packet
   from `aegis-dev` to `aegis-staging:50051`, which succeeded.
2. **The ALB had no ingress allow.** Default-deny denies ingress and only
   `api -> shipment:50051` was allowed. Switching enforcement on without
   `40-allow-alb-ingress.yaml` takes the only external entry point offline, and
   the symptom is unhealthy targets, not a policy error.
3. **A node security group with no ingress rules made the node group
   unjoinable.** The first launch template named `lab-aegis-nodes`; the apply
   ended after 33 minutes with `NodeCreationFailure`. Removing the field is the
   fix, because EKS then attaches the cluster group. The empty group is a defect
   in `modules/network`, tracked as AEGIS-077.

### Two smaller defects found while making the smoke test pass

- **No private JWT key existed anywhere.** All three namespaces held a public
  key with no retained private half, so no token could be minted and every
  authenticated request was `401` while `/healthz` stayed green. `dev` was
  re-keyed; `staging` and `prod-sim` were **not**, and cannot authenticate today.
- **The smoke test sent a payload the domain rejects.** It omitted `reference`
  and used lowercase place names; the domain requires a 4–64 character
  `reference` and 1–8 characters of `A-Z`/`0-9` for each place. The API's own
  validation is weaker, so the rejection arrived as a generic `400`. The script
  is fixed; the API gap is AEGIS-076.

### What the next agent must not do

- **Do not run `tofu destroy` before the screenshots exist.**
- **Do not re-add `vpc_security_group_ids` to the launch template** without
  first giving `lab-aegis-nodes` an ingress rule that admits the cluster group on
  443. As exported, that group allows nothing.
- **Do not switch the add-on to `PRESERVE`.** It reports `ACTIVE` while the
  self-managed `--enable-network-policy=false` stays in force.

---

## AEGIS-068 / 069 / 070 — database, ingress, guardrails (2026-12-01)

**State:** In review. Built, applied to the local cluster, and verified. **Nothing
applied to AWS.** No ALB, no RDS, no spend.

Decisions taken by the owner, all recorded in `docs/DECISIONS.md` and
`coordination/APPROVALS.md`:

| Decision | Choice |
| --- | --- |
| Database (1A) | In-cluster PostgreSQL 16 arm64. No `modules/data`, no RDS |
| Ingress (2B) | AWS Load Balancer Controller with EKS Pod Identity. ADR-0006 **Accepted** |
| Architecture (3A) | Graviton guardrail on `node_instance_types` |
| Spend (4B) | USD 15.00 ceiling, 2–3 day window, budget at 50% and 80% |

### What exists now

- `aegis-gitops/platform/data/` — PostgreSQL 16.16-alpine, PSS `restricted` with
  no exception, digest-pinned image, `emptyDir` with `sizeLimit`, readiness
  `pg_isready`, liveness `tcpSocket` only.
- `aegis-gitops/platform/ingress/` — ALB controller chart 1.7.2, pinned by
  version, Pod Identity (no `role-arn` annotation anywhere).
- `aegis-gitops/base/workload/ingress.yaml` — one Ingress, host patched per
  overlay (`aegis-dev|staging|prod-sim.aegis.invalid`).
- `aegis-infrastructure` — Graviton `validation` on both `node_instance_types`
  variables, `aws_eks_pod_identity_association`, `aws_budgets_budget`.

### Verified, with the command

| Check | Command | Result |
| --- | --- | --- |
| All overlay rules | `ruby tools/verify-overlays.rb` | PASS |
| Platform workload rules | `./tools/verify-cloud-readiness.sh` | PASS |
| Network CIDRs | `./tools/verify-network-cidr.sh` | PASS |
| Argo CD values | `./tools/verify-argocd.sh` | PASS |
| Observability | `./tools/verify-observability.sh` | 161 assertions PASS |
| Reconcile | `kubectl -n argocd get applications` | 4/4 Synced Healthy |
| Database serves | `psql -c 'select version()'` | PostgreSQL 16.16 aarch64 |
| Reseed | `scripts/reseed-dev.sh` | exit 0 |
| Request path | `curl` create/replay/status/events | 201 / 200 / 409+200 / 200 |
| Idempotency | `select count(*) ... where reference=...` | 1 row, 2 events |
| Graviton guard | `tofu plan -var node_instance_types=["t3.small"]` | rejected |

### Four defects found and fixed while verifying

1. **Postgres crash-looped five times.** The entrypoint's `chmod` on `PGDATA`
   failed with `EPERM` because the `emptyDir` root is uid 0 and `chmod` needs
   `CAP_FOWNER`; `restricted` forbids `drop: [ALL]` being undone. Fixed with an
   init container that creates a `PGDATA` **subdirectory**, so the chmod targets
   a directory uid 70 owns. The first two attempted fixes were both wrong; the
   mechanism was reproduced in a busybox probe rather than guessed.
2. **`aegis-shipment` crash-looped with `Connection refused` to NATS.** The
   namespace default-deny applied to the unmanaged NATS pod. Fixed with an
   explicit `allow-ingress-nats`; the default deny stays.
3. **The Ingress never existed** despite ADR-0006 being accepted. Added to
   `base/workload/` with the host patched per overlay.
4. **`verify-overlays.rb` banned all Ingresses** — a check that encoded the
   pre-decision state and would have failed a correct tree. Replaced with
   constraints (class, scheme, target-type, `/healthz`, no wildcard hosts, no
   Gateway), and each new assertion was falsified to confirm it bites.

### Traps for the next agent

- **The ALB controller is in `CrashLoopBackOff` locally and that is correct.**
  No IMDS to read a region from. Do not "fix" it by pinning `region` in
  `values.yaml`: that value would be wrong for any other cluster and would hide
  the fact that the chart has never reconciled a real ALB.
- **The budget is a detector, not a cap.** Reaching USD 15.00 notifies; it does
  not stop spend. Destroying is the control.
- **A 3-day window is 94% of the ceiling.** Spot→on-demand alone breaches it.
  Plan 2 days.
- **Local cluster secrets are not in Git** and were created by hand. A fresh
  cluster needs `aegis-pg`, `aegis-api-jwt` (`JWT_KEY` = the **public** key for
  RS256), and then `scripts/reseed-dev.sh`.

## AEGIS-063 — observability stack (2026-11-25)

**State:** In review. Deployed and available on the local cluster; the ADR-0010
acceptance test is not yet passing, because the services do not emit OTLP.

| Item | Value |
| --- | --- |
| Manifests | `aegis-gitops/platform/observability/`, seven workloads, all `1/1` |
| Verification | `aegis-gitops/tools/verify-observability.sh` -> exit 0, 149 assertions |
| Falsification | `aegis-gitops/tools/falsify-observability.sh` -> exit 0, 17/17 mutations gave exit 1 |
| Runbooks | `docs/sre/runbooks/`, nine, one per alert, all `Draft` and unrehearsed |
| Cluster | `k3d` cluster `aegis`, created by another task. Nothing here created one |
| Deployed or rendered? | **Deployed.** Seven deployments report `1/1` available |
| Alert path proven | `TelemetryIngressDown` fired, routed, and arrived in Alertmanager with its `runbook_url` |
| Not proven | One request producing a trace plus a log line under the same trace id |
| Next action | Wire `aegis-api` to `otel-collector.aegis-platform.svc:4317`, send one request, then compare the `trace_id` in Tempo with the one in Loki |

**What deployment found that rendering could not** — eight defects, all fixed
and documented in `aegis-gitops/platform/observability/README.md`. The two worth
remembering: a sub-kustomization without `namespace:` installs into `default`
and reports success, and NetworkPolicy egress is evaluated on the pre-DNAT
destination, so a rule selecting pods never matches a client dialling a Service.

**One defect is not in these repositories' scope to fix and is recorded rather
than patched:** `aegis-gitops/base/network/20-allow-telemetry.yaml` matches the
collector's pod label, but a client dials the Service VIP. Its egress rule needs
an `ipBlock` twin for the Service range. It is listed in
`aegis-gitops/REMAINING_WORK.md`.

## Where the work stopped

G0 and G1 are complete and G2 is in progress. The five private repositories exist
and the control documentation is pushed. Two Rust services have code, tests and CI
workflows.

The work stopped at the boundary this phase cannot cross without a decision: **a CI
runner does not exist**, so every workflow is written and unexecuted. That is a real
blocker, not a formality, and `AEGIS-062` records it as such.

**2026-11-25 update — AEGIS-061 is done.** A local k3d cluster runs with Cilium 1.20.5 as the only CNI and the only policy enforcer, Hubble enabled, verified and measured. Evidence: `coordination/reports/AEGIS-061/cluster-and-cilium.md`. Two things a next agent must read there before trusting the environment:

1. **The DNS rule was broken and is now fixed.** As committed in `aegis-gitops` before 2026-11-25, `allow-egress-dns` admitted only CoreDNS pod IPs, not the kube-dns ClusterIP. A pod with default-deny in force could therefore resolve nothing, which presents as a broken workload rather than a policy gap. Fixed in `aegis-gitops` commit `6f47ad2` by adding an `ipBlock` egress rule for `10.43.0.10/32` on port 53. Verified: a policy-enforced pod now resolves both `github.com` and `aegis-api.aegis-dev.svc.cluster.local`. If you see resolution failures again, check that this rule survived any overlay change.
2. **The cluster in the colima guest is shared.** Four workstreams converge on one k3d cluster; Argo CD, Prometheus and kube-state-metrics arrived while AEGIS-061 was being measured. Before creating a cluster run `k3d cluster list`, and before measuring memory run `helm list -A` so the number is attributed.

3. **`aegis-platform` was applied by hand, not from Git.** Its namespace and network policies carry `kubectl.kubernetes.io/last-applied-configuration` and no matching files exist under `aegis-gitops`. That is a GitOps violation in the one repository whose whole purpose is to prevent it. Accounted for under AEGIS-063.

The node container uses **1.76 GiB of 7.74 GiB** with everything above running, and the guest had 5.75 GiB available. Memory is not the near-term constraint; the **4 vCPU** will be.

## Exact state

| Item | Value |
| --- | --- |
| Control repository | `zenops-labs/aegis-project`, private, branch `main` |
| Last commit | run `git log -1 --format='%H %s'`; local commits are ahead of `origin` |
| Repositories created | five, all private |
| `aegis-api` | Rust service, tests pass, CI workflow written, **never run** |
| `aegis-shipment` | Rust workspace, tests pass, CI workflow written, **never run** |
| Contract pin | both services pin `aegis-project` commit `8333673` in `contracts/PINNED_CONTRACT`; verified locally |
| Contract pin, CI route | **cannot succeed yet**: `8333673` is unpushed, so it is not fetchable |
| Images | none. No Dockerfile in either service, so no image to build or scan |
| Signing | **not implemented.** `cosign` absent, `AEGIS-056` `Awaiting approval` |
| CI | `validate` green on the pushed commits; the two service workflows have never run |
| `tested_combination` | deliberately `null`; see the comment in `coordination/repositories.yaml` |
| AWS | no account, no resources, no credentials, no spend |
| Visibility | private everywhere |
| Tools verified | see `coordination/repositories.yaml` → `toolchain` |
| Tooling language | Go for repository tooling, Rust for services (D-109); no interpreter scripts |
| Docker | colima running, 4 CPU, 7.7 GiB, arm64 |
| Emulator | smoke-tested; container removed after the test |

## Three traps for the next agent

1. **A workflow file is not evidence.** Every CI claim in this repository is
   `Implemented`, not `Tested`, and `docs/security/SUPPLY_CHAIN.md` says so in its
   first section. Do not upgrade a row to `Tested` without a run URL.
2. **Do not pipe a scanner into `tail`.** The shell reports the last command's
   status, so a failing `trivy` or `gitleaks` looks green. This cost time during
   `AEGIS-062`; measure the exit status directly.
3. **`tools/validate` does not validate `tasks.yaml` against `task-schema.json`.**
   Unknown task fields are silently accepted. If you add a field, check by hand
   that the validator's `task` struct knows it.

## What the next agent must not do without a new approval

- Write application code (needs G2 and a task packet).
- Create any AWS resource or account (needs G3).
- Change repository visibility (needs G5).
- Invite collaborators (needs usernames and approval).
- Install global tools or community skills.
- Rewrite history or force-push.

## Next actions, in order

### 1. Ask the owner three questions (do not guess the answers)

```
Please decide:

(a) Q-01 — GitHub plan. On Free, private repositories cannot enforce branch
    protection, required reviewers or CODEOWNERS. Options:
      1. Stay Free; review becomes a documented convention (no cost).
      2. Upgrade to GitHub Team so review is enforced (paid, per user).
      3. Make repositories public sooner (contradicts D-003).

(b) ADR-0002 (three execution layers) and ADR-0004 (application topology).
    Approve, or tell me what to change.

(c) Approve AEGIS-020b: extend the AWS Emulator operation matrix and attempt a
    real `tofu apply` of the network module against it. Local only, $0,
    no AWS account.
```

### 2. If AEGIS-020b is approved

1. `make emulator-build && make emulator-up` (the Makefile has the exact flags).
2. Extend the matrix with `CreateInternetGateway`, `CreateRouteTable`, `AssociateRouteTable`, `DescribeVpcs`, `sts:GetCallerIdentity`, S3 bucket CRUD, IAM role/policy create+attach.
3. Write the network module in `aegis-infrastructure/modules/network`, then apply it against the emulator and record every provider error verbatim.
4. Update `docs/research/EMULATOR_COVERAGE.md` with observed results only — no inference presented as observation.
5. Update `coordination/tasks.yaml` statuses and this file.

### 3. If the ADRs are approved

1. Change `Status: Proposed` to `Accepted` with the date and decider.
2. Update `docs/DECISIONS.md` to point at the accepted ADR.
3. Start the research package AEGIS-030…AEGIS-036 as one approved batch, or one at a time.

## Open questions that still block work

| ID | Blocks | Who can answer |
| --- | --- | --- |
| Q-01 | the "reviewed change" claim | owner |
| Q-02 | the two Windows machines in the day-1 plan | the two friends running `scripts/preflight.ps1` |
| Q-05 | review rotation, independent evaluation | owner providing usernames |

## Traps

1. **Do not trust the emulator's issue tracker.** It moves faster than its documentation. A document in this repository was already corrected once for exactly this.
2. **Do not treat namespace isolation as tenancy.** The security documents say so; keep saying so.
3. **Do not claim enforced review.** Verified: both rulesets and branch protection return 403 on a private repo on the Free plan. This is not an inference from the pricing page.
4. **Do not add a sixth repository** without an ADR (D-001).
5. **Do not "fix" `skills-lock.json` by regenerating hashes** without re-verifying content — that would launder an unresolved provenance problem.
6. **Do not trust a documentation-only `AGENTS.md`.** Each repository's instructions say which commands are verified; most are not yet runnable because the code does not exist.
7. **Do not add an interpreter script.** `tools/validate` is Go (D-109) because macOS system Ruby is 2.6.10, end-of-life since 2021. If a check is missing, add a subcommand there, plus a test that fails when the invariant breaks.
8. **YAML list items containing `": "` are mappings, not strings.** Two `acceptance` entries were written as `- If Free: …` and silently became maps. Quote them.

## How to verify the repository is healthy

```bash
make validate        # registry schema, repository map, JSON, links, forbidden files
make validate-test   # the validator's own Go tests
make status          # git state and task counts
bash scripts/preflight.sh
```

`make validate` passed at the time of this handoff, including with `GOPROXY=off`, because the validator's only dependency is vendored. If it fails now, the failure is the first thing to fix.
