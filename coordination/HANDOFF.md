# Handoff

**For:** the next agent or the next human picking this up.
**Read first:** `coordination/CURRENT_STATE.md`, then `coordination/APPROVALS.md`, then `coordination/tasks.yaml`.

## Where the work stopped

G0 is complete. The five private repositories exist and the control documentation is pushed. The phase stopped at the first gate that needs a human decision, which is deliberate.

**2026-11-25 update — AEGIS-061 is done.** A local k3d cluster runs with Cilium 1.20.5 as the only CNI and the only policy enforcer, Hubble enabled, verified and measured. Evidence: `coordination/reports/AEGIS-061/cluster-and-cilium.md`. Two things a next agent must read there before trusting the environment:

1. **The committed `allow-egress-dns` rule does not admit DNS to the ClusterIP** once policy is enforced on a pod. The CoreDNS pod IP `10.42.0.1` works; `10.43.0.10` is dropped. Any pod in `aegis-dev`, `aegis-staging`, `aegis-prod-sim` or `aegis-platform` will resolve nothing and it will look like a broken workload. Not fixed: the file is owned by `aegis-gitops/base/network/` and was out of scope.
2. **The cluster in the colima guest is shared.** Four workstreams converge on one k3d cluster; Argo CD, Prometheus and kube-state-metrics arrived while AEGIS-061 was being measured. Before creating a cluster run `k3d cluster list`, and before measuring memory run `helm list -A` so the number is attributed.

The node container uses **1.76 GiB of 7.74 GiB** with everything above running, and the guest had 5.75 GiB available. Memory is not the near-term constraint; the **4 vCPU** will be.

## Exact state

| Item | Value |
| --- | --- |
| Control repository | `zenops-labs/aegis-project`, private, branch `main` |
| Last commit | `8dd1015` and later — run `git log -1 --format='%H %s'` |
| Repositories created | five, all private, all empty of application code |
| CI | `validate` workflow green on both pushed commits |
| AWS | no account, no resources, no credentials, no spend |
| Visibility | private everywhere |
| Tools verified | see `coordination/repositories.yaml` → `toolchain` |
| Docker | colima running, 4 CPU, 7.7 GiB, arm64 |
| Emulator | smoke-tested; container removed after the test |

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

## How to verify the repository is healthy

```bash
make validate      # registry schema, JSON, links, forbidden files
make status        # git state and task counts
bash scripts/preflight.sh
```

`make validate` passed at the time of this handoff. If it fails now, the failure is the first thing to fix.
