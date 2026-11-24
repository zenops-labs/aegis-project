# Security policy

## Scope

This is a learning and portfolio project. It operates no production service and holds no real user data. That does not make careless handling acceptable — the project exists partly to demonstrate good practice.

## Reporting a vulnerability

Do not open a public issue for:

- a leaked credential, token or key,
- an exploitable vulnerability in this repository's code or configuration,
- a supply-chain concern (a dependency, an action, an image, a skill).

Report privately to the maintainers listed in `CODEOWNERS` or, if that is not possible, open a minimal issue that says only: "security report available on request" — with no details.

Include: what it affects, how to reproduce, the impact you believe it has, and whether you have told anyone else.

Expect an acknowledgement from a three-person volunteer team within a few days, not within an hour. This project has no on-call and no bounty.

## If a secret is committed

1. Treat it as compromised the moment it is pushed. Rotate first, clean second.
2. Revoke or rotate the credential at its source.
3. Remove it from history only with the owner's explicit agreement, and record that the history was rewritten.
4. Add a detection rule so the same class of leak fails CI next time.

A credential removed in a later commit is still in history. Deleting the file is not remediation.

## What this project will never contain

- Real AWS account identifiers, access keys or session tokens.
- Real personal data of any kind. All data is synthetic.
- Private keys, `~/.aws` contents, kubeconfigs, state files or plan output.
- Credentials in CI variables where OIDC is available.

## Supported versions

There are no releases yet. Once the first milestone is tagged, only the latest tag receives fixes.

## Honest limitations

- Private-repository branch protection is unavailable on the current GitHub plan (`docs/OPEN_QUESTIONS.md` Q-01), so review is a convention rather than an enforced control.
- The AWS Emulator is explicitly not intended for security testing, and this project does not use it to demonstrate controls.
- Load, failure and security experiments are performed only against resources this project owns. Never against a third-party service.
