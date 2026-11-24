# Contributing to Project Aegis

Three people and their agents work here. The rules exist so that a future contributor — human or agent — can trust what they read.

## Before you start

1. Read `AGENTS.md` and `coordination/AGENT_PROTOCOL.md`.
2. Check `coordination/APPROVALS.md`. If your task is not `Approved`, stop and ask.
3. Read `docs/DECISIONS.md`. Do not reopen `D-001`–`D-008`.
4. Run `make validate`. A red baseline is not yours to fix, but it is yours to report.

## Branch and commit

```
feat/<area>-<short-description>
fix/<area>-<short-description>
docs/<short-description>
chore/<short-description>
```

Commits are small and explain *why*:

```
feat(shipment): reject illegal status transitions

A shipment could move from delivered back to created, which made the
tracking timeline non-monotonic and broke the freshness SLI. The domain
service now owns the transition table.
```

Rules:

- One logical change per commit.
- No emojis in commit messages.
- Never commit secrets, credentials, state files, plan output, kubeconfigs or generated secrets.
- Never force-push. Never rewrite shared history.
- Conventional prefixes: `feat`, `fix`, `docs`, `chore`, `test`, `refactor`, `ci`, `infra`.

## Pull requests

The template asks for: what changed, why, how it was verified, what could break, and the evidence path.

Given the current GitHub plan, review cannot be enforced on private repositories (see `docs/OPEN_QUESTIONS.md` Q-01). Therefore:

- request a review from a specific person, and record their name in the PR body;
- merge only after someone other than the author has read the diff;
- if nobody is available, say so in the PR body rather than implying a review happened.

Do not claim an enforced control that is not enforced.

## Definition of done

A change is done when the acceptance criteria are met, tests pass with recorded output, an independent person evaluated it, and the documentation reflects reality. See `docs/SCOPE_AND_ACCEPTANCE.md` §4.

## Code style

- Rust: `cargo fmt`, `cargo clippy -- -D warnings`, explicit types over inference where it aids reading.
- Comments explain non-obvious reasoning. They never restate the code.
- No commented-out code. Delete it; Git remembers.
- No `unwrap()` on anything that can fail in a request path.

## Documentation style

- Plain language. Explain the mechanism, then the command.
- State the status of every document: `Draft`, `Proposed`, `Confirmed`, `Verified`.
- Label anything unexecuted as `Not run`. Never imply a test happened.
- Prefer a small honest document over a large aspirational one.

## Working with agents

Agents may write code. A human must understand it. If you cannot explain a change, it is not ready to merge, regardless of who wrote it.

- Give an agent a task ID, the requirement it serves, the allowed files and the stop conditions.
- An agent's report is a claim until it includes the command and the output.
- Never let an agent install a global tool, create cloud resources or change repository settings.

## Security

Report a vulnerability privately per `SECURITY.md`. Do not open a public issue for a secret leak or an exploitable bug.

## Licence

By contributing you agree your contribution is licensed under Apache-2.0 (see `LICENSE`). Third-party code must be compatible and attributed in `NOTICE`.
