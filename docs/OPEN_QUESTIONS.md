# Project Aegis — open questions

**Status:** reconciled 2026-11-24. Closed questions are kept as a record so they are not asked again.

The original 13 discovery questions are **closed or converted**. See `docs/DECISIONS.md` for `D-001`–`D-008`. What follows is only what genuinely still blocks work.

## Still open

### Q-01 — GitHub plan for private repositories
`zenops-labs` is on GitHub **Free**.

**Verified on 2026-11-24, not inferred.** Two API calls against `aegis-project` were refused:

```
POST repos/zenops-labs/aegis-project/rulesets
  → 403 "Upgrade to GitHub Pro or make this repository public to enable this feature."

PUT  repos/zenops-labs/aegis-project/branches/main/protection
  → 403 "Upgrade to GitHub Pro or make this repository public to enable this feature."
```

So repository rulesets **and** classic branch protection are both unavailable on a private repository on this plan. Required reviewers and enforced CODEOWNERS follow the same gate.

Consequence: the project cannot enforce "no direct push to main", required review, or CODEOWNERS. The DevSecOps story becomes a documentary control instead of an enforced one — stated as such in `docs/security/CONTROL_MATRIX.md` (PROC-01, PROC-02) rather than glossed over.

Options:
1. **Stay on Free**, apply the compensating practices in `docs/security/CONTROL_MATRIX.md` §8 (PR-only by convention, CI check on the branch, reviewer named in the PR body, branch deleted after merge). Zero cost. Controls are advisory, and the case study must say so.
2. **Upgrade to GitHub Team** — paid, per user per month, requires the owner's payment decision. Controls become enforced. This is a material cost decision and has not been made.
3. **Make repositories public sooner** — contradicts `D-003` (private first) and needs a G5-style review.

**Needs:** a decision. Default if unanswered: option 1, documented honestly as unenforced.

### Q-02 — Windows preflight
Two 16 GB Windows laptops. Architecture, WSL2 version, Docker backend, free disk and whether the team can install CLI tools are all unverified. `scripts/preflight.sh` has not been run on them.

**Needs:** each participant runs the preflight and returns the output. Blocks the day-1 plan only for those machines.

### Q-05 — Participant GitHub accounts
Only `WarunaUdara` is a member of `zenops-labs`. Review rotation and the "builder is not the evaluator" rule need at least one other member.

**Needs:** usernames, and the user's approval to invite (an org membership change is a separate approved action).

### Q-06, Q-07, Q-08, Q-10
Ingress, GitOps controller, backup mechanism and contract publication are engineering choices with research attached. They do not block G1 and are resolved by ADRs in G2.

### Q-03, Q-04 — later
AWS account creation, MFA, region, quotas, credit eligibility, spend ceiling and teardown scope. Deliberately deferred to G3 after a verified estimate. Not asked now.

---

## Closed — do not reopen

| Former question | Resolution |
| --- | --- |
| Repository split and visibility | Five repos, dedicated org, private first (`D-001`, `D-002`, `D-003`) |
| Time horizon | Four-day first milestone, later labs (`D-004`) |
| Which emulator | Official AWS Emulator (`D-005`) |
| Learning emphasis | Provisional ordering: AWS/EKS + IaC/GitOps + DevSecOps first, observability as a minimal dependency of SRE (`D-101`, plan §2) |
| Application language and size | Rust confirmed; two services, optional worker behind an ADR (`R-008`, `R-010`) |
| Environment model | One cluster, three namespaces, limits documented (`R-011`) |
| Budget | Deferred to G3 (`D-006`) |
| Hardware | Confirmed for macOS, preflight pending for Windows (`R-007`) |
| Licence | Apache-2.0 (`D-007`) |
| Ingress | Delegated to research and ADR-0006 (`D-104`) |
| Authentication | Simple signed JWT validation (`D-105`) |
| Advanced topics | Staged and unapproved (`D-107`) |
| OpenChoreo | Comparative lab only, no portal dependency (`R-014`) |
| Agent autonomy | Approval per major task (`D-008`) |
