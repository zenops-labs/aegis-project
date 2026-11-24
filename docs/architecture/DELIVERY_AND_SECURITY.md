# Delivery and supply chain design

**Status:** Draft LLD, `Proposed`. No workflow has been executed.

## 1. Pipeline shape

```mermaid
flowchart LR
  PR[PR from fork] -->|"no secrets<br/>read-only token"| L[lint + unit tests]
  L --> B[build image]
  B --> S[SBOM: Syft]
  S --> T[scan: Trivy]
  T --> G[secret scan: Gitleaks]
  G -->|"pass"| P[sign: Cosign keyless]
  P --> R[push digest to registry]
  R --> PR2[PR to aegis-gitops<br/>image digest only]
  PR2 --> A[Argo CD sync]
  A --> V[admission policy verifies signature]
```

Properties that must hold:

- Fork PRs run with **no secrets** and a read-only token. Anything needing credentials runs only on `main` or on an approved branch from the same repository.
- Cloud credentials (when Layer 3 exists) come from GitHub OIDC, scoped to one repository and one environment, with a short `sub` claim match. No long-lived keys in Actions secrets.
- Actions are pinned to commit SHAs, not tags, once the workflow is written. Record the SHA and its purpose in the workflow comment.
- Permissions are declared per job: `contents: read` by default; `id-token: write` only on the job that needs OIDC; `packages: write` only on the publish job.
- The GitOps repository receives an **immutable digest**, never `latest`.
- Promotion is a digest change in a values/overlay file, reviewed like code.

## 2. Supply-chain levels — what is actually achieved

| Control | Milestone target | Honest status |
| --- | --- | --- |
| Source hosted, reviewed PRs | yes | **Blocked on Q-01**: Free plan cannot enforce review on private repos |
| Build from a clean runner, hermetic-ish | yes | Build is reproducible in principle, not verified byte-for-byte |
| Provenance attestation (SLSA Build L2-ish) | yes, via keyless signing + attestation | Level claim must be substantiated per SLSA requirements, not asserted |
| SBOM per image | yes, SPDX or CycloneDX | Format choice recorded in the ADR |
| Vulnerability scan gating | yes, fail on HIGH/CRITICAL with a documented exception process | Exception expiry is mandatory |
| Signature verification at admission | yes, Kyverno `verifyImages` in enforce mode | Requires the policy and the identity to be configured correctly — a demo, not a guarantee |
| Pinned base images by digest | yes | Renovate/dependabot style updates are out of scope for the milestone |
| SLSA level 3+ | no | Requires hardened, isolated build infrastructure |

Do not write "SLSA compliant" in the README. Write which controls exist and link the evidence.

## 3. Policy

One engine: Kyverno (candidate) or Gatekeeper. Rollout order is fixed:

1. Install in **audit** mode.
2. Produce a report of what would have been denied in the existing cluster.
3. Fix the workloads.
4. Switch the specific rule to **enforce**.
5. Demonstrate a denial with a deliberately bad manifest, and record the output.

Minimum rule set for the milestone:

| Rule | Reason |
| --- | --- |
| No `:latest` tag or digest-less image | reproducibility |
| Image signature required (approved identities only) | supply chain |
| No privileged, no hostPath, no hostNetwork | container escape surface |
| Run as non-root, drop all capabilities, read-only root filesystem where possible | least privilege |
| Resource requests and limits required | capacity and neighbour safety |
| Pod Security Standards `restricted` at namespace level | baseline |
| Disallow `LoadBalancer` services outside the approved namespace | cost and exposure |
| Require standard labels (`app`, `env`, `owner`) | ownership and cost attribution |

## 4. Secret lifecycle

| Stage | Mechanism |
| --- | --- |
| Origin | generated locally or in Secrets Manager; never typed into a manifest |
| Transport | External Secrets Operator (candidate) syncs a reference; the value never enters Git |
| At rest in cluster | Kubernetes Secret, optionally encrypted at rest in etcd (EKS KMS) |
| In the pod | projected file or env; prefer file, avoid env where practical |
| Rotation | documented procedure with a re-sync trigger; not automated in the milestone |
| Leak detection | Gitleaks on history, plus `git log -p` review before publication |

`SealedSecrets` vs `ESO` vs `SOPS` is an ADR, not a mixture.

## 5. Repository flow and rollback

```mermaid
sequenceDiagram
  participant Svc as aegis-api / aegis-shipment
  participant CI as Actions
  participant Reg as registry
  participant GO as aegis-gitops
  participant CD as Argo CD

  Svc->>CI: merge to main
  CI->>CI: test, build, sbom, scan, sign
  CI->>Reg: push api@sha256:...
  CI->>GO: open PR: digest change
  GO->>CD: merge → reconcile
  CD-->>GO: health status
  Note over GO,CD: rollback = revert the digest commit
```

Cross-repository ordering when a contract changes: contract PR → producer PR → consumer PR → GitOps PR. Rollback runs in reverse, and the database migration compatibility window (one release) is what makes the reverse order safe.

## 6. What CI must not do

- Deploy to a cluster from a fork PR.
- Hold long-lived AWS keys.
- Print secrets in logs, even masked.
- Retry a failed security scan until it passes.
- Weaken a policy to make a demo work.

## 7. Open items

Q-01 (enforced review), Q-07 (GitOps controller), signature identity design, SBOM format, registry choice. Each is recorded in `docs/DECISIONS.md` or an ADR before implementation.
