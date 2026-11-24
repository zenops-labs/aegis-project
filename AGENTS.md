# Agent instructions — Project Aegis control repository

This is `aegis-project`, the canonical control repository for Project Aegis. Canonical context lives here; conversation history and chat memory are not authoritative.

## Before you do anything

1. Read `coordination/CURRENT_STATE.md` and `coordination/HANDOFF.md`.
2. Read `coordination/APPROVALS.md`. If your task is not listed as `Approved`, stop and ask.
3. Read `docs/DECISIONS.md` and `docs/REQUIREMENTS.md`.
4. Run `git status --short --branch` and `git log --oneline -5`.

## What this repository owns

Requirements, architecture, ADRs, research, the task registry, agent protocol, approvals, system contracts and governance, curriculum, runbooks, evidence index.

It does **not** own application code (`aegis-api`, `aegis-shipment`), cloud infrastructure (`aegis-infrastructure`) or Kubernetes desired state (`aegis-gitops`).

## Hard rules

- **Never** run `git reset --hard`, `git clean -fd`, force-push, or rewrite shared history.
- **Never** commit credentials, AWS account IDs, state files, plan binaries, kubeconfigs, generated secrets or `.env` files.
- **Never** create AWS resources, incur spend, change a repository's visibility, invite collaborators, or publish anything without the specific approval recorded in `coordination/APPROVALS.md`.
- **Never** present a proposal as a decision. Provisional choices are labelled Provisional in `docs/DECISIONS.md`.
- **Never** report work as done without evidence: the command, the exit status and the commit.
- Do not reopen `D-001`–`D-008`. A contradiction becomes a change request, not a silent reversal.

## Verified local toolchain (macOS arm64, 2026-11-24)

Only these are verified present. Do not assume others.

```bash
git --version
gh --version            # 2.96.0, authenticated as WarunaUdara
docker --version        # CLI 29.7.2; daemon must be started (colima) before use
kubectl version --client
k3d version             # v5.9.0
kind version            # 0.33.0
helm version --short    # v4.2.3
tofu version            # v1.12.5
cargo --version         # 1.97.1
go version              # go1.26.1 darwin/arm64; runs repository tooling
k6 version
trivy --version         # 0.70.0
gitleaks version        # 8.30.1
```

Missing and expected later: `aws`, `cosign`, `argocd`, `flux`, `terraform`. Do not add a tool to a lab until its version and licence are recorded in `docs/research/SOURCES.md`.

## Validation

```bash
make validate           # task registry schema, repository map, JSON, links, forbidden files
make validate-test      # the validator's own Go tests
```

`make validate` delegates to `tools/validate` (Go, D-109). It runs offline from a vendored dependency. It is the local gate for documentation changes; report anything it skips. Do not add an interpreter-based script here — add a subcommand to `tools/validate` instead.

## Writing style

- Plain language, explain *why*, no emojis, no filler.
- Comments explain non-obvious reasoning, never restate code.
- Every new doc states its status (`Draft`, `Proposed`, `Confirmed`, `Verified`) and its next action.

## Handoff

At the end of any task, update `coordination/CURRENT_STATE.md`, `coordination/HANDOFF.md` and `coordination/tasks.yaml`. The next agent must be able to resume from files alone.
