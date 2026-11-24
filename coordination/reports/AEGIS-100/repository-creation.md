# AEGIS-100 — repository creation record

**Date:** 2026-11-24
**Agent:** initialization agent (G1)
**Authorising instruction:** the owner created `zenops-labs` for this project and asked for it to be initialized with the GitHub CLI, using master brief v1.1 as the governing prompt, with `D-001`–`D-008` confirmed.

## 1. Preconditions verified before creating anything

| Check | Command | Result |
| --- | --- | --- |
| CLI present | `gh --version` | 2.96.0 |
| Authenticated | `gh auth status` | `WarunaUdara`, scopes `gist, read:org, repo, workflow` |
| Organisation exists | `gh api orgs/zenops-labs` | Organization, plan **free**, `filled_seats: 4` |
| Membership | `gh api user/memberships/orgs/zenops-labs` | `role: admin`, `state: active` |
| No name collision | `gh repo list zenops-labs` | empty (0 repositories) |

Creating repositories was safe: nothing was overwritten, nothing collided, and no unrelated repository was reused.

## 2. Repositories created

| Repository | Visibility | Default branch | Description |
| --- | --- | --- | --- |
| `aegis-project` | private | `main` | canonical control repository |
| `aegis-api` | private | `main` | Rust REST edge service |
| `aegis-shipment` | private | `main` | Rust shipment domain service |
| `aegis-infrastructure` | private | `main` | OpenTofu for AWS and local API acceptance |
| `aegis-gitops` | private | `main` | Kubernetes desired state |

Verified with `gh repo list zenops-labs --json name,visibility,defaultBranchRef,isPrivate`. All five private; no other repository exists in the organisation.

## 3. What each repository contains

Common to all five: `README.md`, `AGENTS.md`, `LICENSE` (Apache-2.0, unmodified canonical text), `NOTICE`, `.gitignore`, `.github/pull_request_template.md`.

`aegis-project` additionally contains the full control set: requirements, decision log, open questions, architecture (HLD + five LLDs), eight ADRs, research, security, SRE, FinOps, learning, coordination (protocol, approvals, task registry, schema, repository map, reports), issue templates and a validation workflow.

No application source, no infrastructure module, no Kubernetes manifest — those are implementation work and remain unapproved.

## 4. Side effects and what was *not* done

Performed: five repository creations, five pushes of documentation, repository descriptions.

Not performed: visibility change (all private), collaborator invitations, organisation settings change, billing change, branch protection attempt beyond a read-only capability test (see §5), issue creation, release, package publication, cloud resource.

## 5. Verified platform limitation

The control matrix claimed branch protection was unavailable on GitHub Free for private repositories based on the plan comparison page. That was a documentation inference. It is now **observed**:

```
POST repos/zenops-labs/aegis-project/rulesets
→ 403 {"message":"Upgrade to GitHub Pro or make this repository public to enable this feature."}

PUT repos/zenops-labs/aegis-project/branches/main/protection
→ 403 {"message":"Upgrade to GitHub Pro or make this repository public to enable this feature."}
```

Both repository rulesets and classic branch protection are refused on a private repository on the Free plan. Consequences are recorded in `aegis-project/docs/security/CONTROL_MATRIX.md` (PROC-01, PROC-02), `docs/OPEN_QUESTIONS.md` Q-01 and `docs/REPOSITORY_MAP.md` §5. Nothing was upgraded and no payment details were entered.

## 6. Rollback

If the creation was not wanted, each repository is empty of work and can be removed without loss:

```bash
for r in aegis-project aegis-api aegis-shipment aegis-infrastructure aegis-gitops; do
  gh repo delete zenops-labs/$r --yes
done
```

Local clones are unaffected.

## 7. Next action

The repositories exist but contain no accepted architecture. Before any implementation, the owner must approve `ADR-0002` and `ADR-0004` (`AEGIS-110`) and decide Q-01.
