# Handoff

**For:** the next agent or the next human picking this up.
**Read first:** `coordination/CURRENT_STATE.md`, then `coordination/APPROVALS.md`, then `coordination/tasks.yaml`.

## Where the work stopped

G0 is complete. The five private repositories exist and the control documentation is pushed. The phase stopped at the first gate that needs a human decision, which is deliberate.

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
| Tooling language | Go for repository tooling, Rust for services (D-109); no interpreter scripts |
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
