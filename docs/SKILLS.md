# Agent skills for Project Aegis

## Project-local skills.sh installs

Installed into `.agents/skills/` for Codex and recorded in `skills-lock.json`:

| Skill | Source | Intended use | Review |
| --- | --- | --- | --- |
| `find-skills` | [vercel-labs/skills](https://github.com/vercel-labs/skills), `skills/find-skills` | Find skills for a task | Read the installed prompt; skills.sh reported Gen Safe, Socket 0 alerts, Snyk Medium Risk |
| `devops-engineer` | [jeffallan/claude-skills](https://github.com/jeffallan/claude-skills), `plugin/skills/devops-engineer` | CI/CD, containers, deployment, and ops guidance | Read the installed prompt; skills.sh reported Gen Safe, Socket 0 alerts, Snyk Low Risk |
| `cloud-architect` | [jeffallan/claude-skills](https://github.com/jeffallan/claude-skills), `plugin/skills/cloud-architect` | Cloud architecture, security, cost, and recovery planning | Read the installed prompt; skills.sh reported Gen Safe, Socket 0 alerts, Snyk Medium Risk |

**Not installed:** `sre-engineer` was removed after skills.sh reported Critical Risk from Gen (despite lower Socket/Snyk results). Kubernetes and IaC candidates were not installed because their skills.sh assessments showed Gen Fail and/or Socket Warn. Lower-install Rust-specific candidates were not selected. Revisit only after further review.

Codex also exposes a built-in `find-skills` skill in this session. The project-local copy lets the other agent discover the skills.sh ecosystem from this workspace. Skills are prompt files with agent permissions: treat community guidance as a starting point, review it, and verify technical instructions with current official sources before acting.
