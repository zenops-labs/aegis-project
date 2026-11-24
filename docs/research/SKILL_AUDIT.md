# Skill audit

**Audit date:** 2026-11-24. **Auditor:** initialization agent (read-only inspection of files in `.agents/skills/`).
**Scope:** the three project-local skills present in this repository. Global or user-level skill directories were not inspected and are not covered by this audit.

## 1. Inventory

| Skill | Files | Frontmatter | Licence | Vendor claim |
| --- | --- | --- | --- | --- |
| `cloud-architect` | `SKILL.md` + 5 reference files | `author: jeffallan`, `version 1.1.0`, `role: architect` | MIT | skills.sh assessment reported by the previous agent |
| `devops-engineer` | `SKILL.md` + 9 reference files | `author: jeffallan`, `version 1.2.0`, `role: engineer` | MIT | idem |
| `find-skills` | `SKILL.md` | source `vercel-labs/skills` | not declared in frontmatter | idem |

Total: 3 skills, 18 files, all Markdown. No executables, no scripts, no `hooks/`, no `package.json`, no binaries.

## 2. Provenance check — **failed**

`skills-lock.json` records these hashes:

| Skill | Recorded `computedHash` | Actual SHA-256 of `SKILL.md` |
| --- | --- | --- |
| `cloud-architect` | `f392c46e9e50aa13…` | `25180d324dcb07b9…` |
| `devops-engineer` | `e5688e01331cfddf…` | `552f6b0f31bc5d6c…` |
| `find-skills` | `b146008599c31057…` | `c00eeea0e13e74fe…` |

All three differ. Two explanations are possible and this audit cannot distinguish them:

1. the lockfile hashes something other than the raw `SKILL.md` bytes (a normalised file, a directory tree, or a package tarball);
2. the installed files drifted from the audited revision.

Because the hash algorithm is not documented in the lockfile, **the recorded hashes do not currently prove which revision is installed.** This is recorded as a finding, not an accusation.

**Required action:** regenerate the lock with the actual skills CLI (`bunx skills` on this machine, since `bun` is the package manager here) in a scratch directory and compare, or re-install from a pinned commit and re-record. Do not claim these skills are the audited revisions until that is done. This is task `AEGIS-021`.

## 3. Capability analysis

| Question | Finding |
| --- | --- |
| Do any skills execute shell commands on load? | **No.** They are instructional Markdown. |
| Do any contain pipe-to-shell installers (`curl … \| sh`)? | **No.** |
| Do any read credentials, `~/.aws`, `~/.ssh`, keychains or browser data? | **No.** |
| Do any write outside the workspace, or persist? | **No.** `find-skills` recommends `npx skills add/update`, which a human or agent would have to run deliberately. |
| Do any contain instructions that would override project rules or approval gates? | **No.** `find-skills` encourages installing more skills, which is a *permission* risk rather than a direct instruction-conflict risk. Treated as untrusted advice. |
| Do they contain real secrets? | **No.** Placeholder strings such as `postgres://user:<db-password>@…` appear in illustrative examples. |
| Are illustrative commands correct for this project? | **Not verified.** Some examples use Terraform rather than OpenTofu, Redis rather than Valkey, and generic CI patterns. They must be adapted, never copied. |

The one line worth calling out is `gitlab-ci.md:63`, which builds a registry auth header with `base64`. It is a legitimate GitLab pattern, illustrative, and irrelevant to this project's GitHub Actions pipeline. It is not executed by anything.

## 4. Risk assessment

| Risk | Level | Note |
| --- | --- | --- |
| Prompt injection carried by the skill text | Low | No instructions directed at the agent to change scope, permissions or exfiltration targets |
| Unsafe defaults normalised into the project | **Medium** | Generic advice (Terraform, Redis, `latest` tags in some examples) conflicts with this project's pinned-version and OpenTofu rules |
| Wrong-but-plausible technical detail | **Medium** | Version numbers and API details in community references age quickly |
| Supply-chain (skill updated upstream into something worse) | **Medium** | No verified pinning due to §2 |
| Permission escalation via `find-skills` | Low | Requires a deliberate install action; blocked by the approval rule |

Overall: usable as **advisory reading**, not as authority. Nothing in them may override `AGENTS.md`, `docs/DECISIONS.md` or an approval gate.

## 5. Allowlist and usage policy

| Skill | Allowed for | Not allowed for |
| --- | --- | --- |
| `cloud-architect` | architecture review checklists, cost-model structure, DR question prompts | citing its numbers as AWS prices; claiming any control is implemented |
| `devops-engineer` | CI/Docker/Kubernetes pattern brainstorming | copying manifests; adopting Terraform, Redis or unpinned images |
| `find-skills` | discovering a skill for a narrow task | installing anything without an approval record; global installs |

Policy:

1. Project-local only. No global installs. No `--global`/`--all` style flags without explicit approval.
2. Every newly installed skill: record source repository, commit SHA, licence and a content review in this file before use.
3. Prefer self-authored, short project skills grounded in official documentation for the recurring high-risk work: IaC review, incident analysis, acceptance-test evaluation, architecture review. A 40-line project skill we understand is worth more than a 400-line community skill we do not.
4. A skill that cannot be reviewed is disabled, not deleted, if someone else may rely on it.

## 6. Recommended additions (needs approval)

| Candidate | Why | Status |
| --- | --- | --- |
| `aws-emulator` skill (`aws agent-toolkit add-skill --skill-name aws-emulator`) | Official AWS skill that analyses a repository's AWS operation set against emulator fidelity tests — directly useful for `AEGIS-020` and `AEGIS-035` | **Proposed**, requires approval and review; it is first-party but not yet inspected here |
| Project skill: `aegis-iac-review` | Enforces "no state in git, pinned providers, tags present, no public buckets" on every OpenTofu diff | **Proposed**, self-authored |
| Project skill: `aegis-acceptance` | Turns an acceptance list into an executable evidence check | **Proposed**, self-authored |

`sre-engineer` was previously removed after a Critical Risk assessment. It is **not** reinstalled. Kubernetes and IaC community skills previously rejected are **not** reinstalled.

## 7. Next actions

1. `AEGIS-021` — reconcile `skills-lock.json` with the installed files, or re-install from a pinned revision.
2. Review the official `aws-emulator` skill before any use.
3. Write the two self-authored project skills, each under 100 lines, each citing official docs.
