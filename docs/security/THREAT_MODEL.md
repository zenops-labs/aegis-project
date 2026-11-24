# Threat model

**Status:** Draft. `Proposed`. No control is claimed as implemented.
**Method:** STRIDE over the trust boundaries in `docs/ARCHITECTURE.md` §4, plus supply-chain and cost abuse (which STRIDE does not cover).

## 1. Assets

| Asset | Why it matters |
| --- | --- |
| AWS account and its IAM roles | Full blast radius; the only asset that can generate real money loss |
| Cloud credentials and OIDC trust policies | Path to the account |
| Database contents | Synthetic, but the *access path* patterns are the lesson |
| Image registry contents | Supply-chain integrity |
| Git history | Contains everything ever committed; a leaked secret there is permanent |
| Telemetry data | Can leak structure and identifiers |
| The team's laptops | Hold credentials, kubeconfigs, browser sessions |
| Reputation of the artefact | A README that overclaims is a professional liability |

## 2. Trust boundaries and threats

### TB-1 Internet / learner → API

| Threat | STRIDE | Control (target) | Milestone? |
| --- | --- | --- | --- |
| Forged or expired token | Spoofing | Signature, `iss`, `aud`, `exp`, `nbf` validation; reject `alg: none`; pin algorithms | yes |
| Missing authorisation | Elevation | Per-route authorisation, deny by default | yes |
| Replay / duplicate create | Tampering | Idempotency key with unique constraint | yes |
| Injection | Tampering | Parameterised SQL only; no string-built queries | yes |
| Body/log flooding | DoS | Request size limits, rate limits, bounded logs | yes |
| Error leakage | Information disclosure | No stack traces or internal messages to clients; `request_id` only | yes |
| Plaintext public exposure | Information disclosure | Port-forward baseline; no public plaintext endpoint | yes |

### TB-2 Fork PR → CI

| Threat | STRIDE | Control | Milestone? |
| --- | --- | --- | --- |
| Malicious PR exfiltrates secrets | Information disclosure | No secrets on fork PRs; read-only token; `pull_request` (not `pull_request_target`) for untrusted code | yes |
| Malicious PR modifies the workflow to gain permissions | Elevation | Workflow changes on `main` require review; permission blocks per job | partially — review is not enforceable on the Free plan (Q-01) |
| Dependency confusion / typosquat | Tampering | Pinned actions by SHA; locked dependency versions; review new dependencies | yes |
| CI runs arbitrary code from a branch with cloud credentials | Elevation | OIDC environment-scoped to `main` only | yes (when Layer 3 exists) |

### TB-3 CI → registry

| Threat | STRIDE | Control | Milestone? |
| --- | --- | --- | --- |
| Malicious image pushed | Tampering | Signature by an approved identity; admission verifies it | yes |
| Mutable tag reused | Tampering | Digest-only references | yes |
| Unscanned image deployed | — | Scan gate with an expiring exception process | yes |
| Compromised signing key | Spoofing | Keyless signing tied to the workflow identity, not a long-lived key | yes |

### TB-4 Registry → cluster

| Threat | STRIDE | Control | Milestone? |
| --- | --- | --- | --- |
| Privileged pod escapes | Elevation | PSS `restricted`, no privileged/hostPath/hostNetwork, drop ALL capabilities | yes |
| Unsigned or unapproved image | Tampering | Kyverno `verifyImages` in enforce, after an audit phase | yes |
| Resource exhaustion by a workload | DoS | Requests/limits required; ResourceQuota per namespace | yes |
| Neighbour interference | DoS | Quotas, priority classes, and an honest note that nodes are shared | yes |

### TB-5 Namespace → namespace

| Threat | STRIDE | Control | Milestone? |
| --- | --- | --- | --- |
| Pod reads another environment's secret | Information disclosure | Default-deny NetworkPolicy; separate service accounts; RBAC forbids cross-namespace reads | yes |
| Lateral movement after compromise | Elevation | NetworkPolicy egress restrictions; no cluster-admin service accounts | yes |
| Shared node memory/CPU interference | DoS | Limits, quotas — **incomplete by design**; nodes are shared | documented limitation |

### TB-6 Pod → AWS API

| Threat | STRIDE | Control | Milestone? |
| --- | --- | --- | --- |
| Over-broad workload role | Elevation | One role per service per environment, scoped resources and actions | yes |
| Credential theft from the pod | Information disclosure | Short-lived projected credentials; no long-lived keys; IMDS access restricted where supported | yes |
| Emulator used to "prove" IAM | — | Explicit rule: the emulator must not be used to demonstrate security (vendor statement) | yes |

### TB-7 Pod → database

| Threat | STRIDE | Control | Milestone? |
| --- | --- | --- | --- |
| SQL injection | Tampering | Parameterised queries only (R-020, global rule) | yes |
| Credential sprawl | Information disclosure | Secrets from a store, injected as references, rotated on a schedule | yes |
| Over-privileged DB role | Elevation | Per-service, per-environment roles; no superuser; no DDL at runtime | yes |
| Unbounded connections | DoS | Pool caps, statement timeout | yes |

### TB-8 Git history

| Threat | STRIDE | Control | Milestone? |
| --- | --- | --- | --- |
| Committed secret | Information disclosure | Gitleaks pre-commit and CI; history scan before publication | yes |
| Committed state file with resource IDs | Information disclosure | `.gitignore` plus CI check | yes |
| Personal data in fixtures | Information disclosure | Synthetic data rule; review of every fixture | yes |
| Force-push destroying evidence | Tampering | Never force-push; no history rewrite (agent rule) | yes |

### TB-9 Agents and skills

| Threat | STRIDE | Control | Milestone? |
| --- | --- | --- | --- |
| Prompt injection from docs, issues or web pages | Spoofing/Elevation | Retrieved content is data, not instruction; approval gate before side effects | yes |
| Agent creates cloud resources | Elevation | Approval record required; separate credentials; OIDC not available to agents by default | yes |
| Skill supply chain | Tampering | Content review, pinning, project-local only | partially — lockfile mismatch, see `SKILL_AUDIT.md` |
| Agent prints secrets into a report | Information disclosure | Sanitised evidence only; `coordination/reports/**/raw/` is gitignored | yes |

### TB-10 Cost abuse

| Threat | STRIDE | Control | Milestone? |
| --- | --- | --- | --- |
| Forgotten cluster running overnight | — | `expiry` tag, teardown task approved before provisioning, budget alerts (advisory, not a hard cap) | yes |
| Orphaned load balancers / EBS volumes | — | Pre-destroy cleanup of `Service type=LoadBalancer` and PVCs; residual scan | yes |
| Runaway autoscaling | — | Bounded replica counts and node group maxima; HPA `maxReplicas` set | yes |
| Snapshot retention | — | Snapshot decision is explicit and approved | yes |

## 3. Explicit non-goals

- Multi-tenant hostile isolation. The lab has no untrusted tenants.
- Real personal data. Synthetic only.
- Protection against a compromised AWS account.
- Regulatory compliance attestation. CIS, SLSA and NIST SSDF are used as *mappings for learning*, never as certifications.
- Zero-trust as an achieved property. Zero-trust is a direction of travel; the README says what is verified.

## 4. Residual risks the project must state publicly

1. Namespace isolation shares a control plane and nodes.
2. Private-repo branch protection is not enforceable on the current GitHub plan (Q-01).
3. Skill provenance is unresolved (`SKILL_AUDIT.md` §2).
4. Load and failure experiments run on a shared 16 GB laptop and may be noisy.
5. A four-day lab cannot produce statistically meaningful SLO evidence over a 30-day window.

## 5. Review trigger

Re-review this model when: a new trust boundary appears, a new AWS service is added, the repository becomes public, a new agent or skill gains write access, or a security experiment produces a finding.
