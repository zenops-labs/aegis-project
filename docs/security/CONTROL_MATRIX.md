# Control matrix

**Status:** `Proposed`. Every row is a target. **No control is implemented or tested yet.**
Status vocabulary: `Planned` · `Implemented` · `Tested` · `Deferred` · `Not applicable`.
Never write "compliant". In this project that word is banned.

## 1. Identity and access

| ID | Control | Layer | Status | Evidence to capture |
| --- | --- | --- | --- | --- |
| IAM-01 | Human access via identity provider or EKS access entries, short-lived credentials | 3 | Planned | `aws sts get-caller-identity` and the session duration |
| IAM-02 | No long-lived access keys on any laptop or in CI | 3 | Planned | `aws iam list-access-keys` empty for all human users |
| IAM-03 | One workload role per service per environment, least privilege | 3 | Planned | Role policy JSON + a denied call |
| IAM-04 | Root account has MFA and no access keys | 3 | Planned | account settings screenshot, redacted |
| IAM-05 | Namespace RBAC denies cross-namespace reads | 1, 3 | Planned | `kubectl auth can-i` matrix, including a negative |
| IAM-06 | No cluster-admin service accounts in application namespaces | 1, 3 | Planned | `kubectl get sa,rolebinding -A` output |

## 2. Network

| ID | Control | Layer | Status | Evidence |
| --- | --- | --- | --- | --- |
| NET-01 | Default-deny ingress and egress per namespace, with explicit allows | 1, 3 | Planned | policy YAML + a failing connection test |
| NET-02 | No public plaintext application endpoint | 1, 3 | Planned | port-forward only; ingress ADR-0006 |
| NET-03 | Private subnets for nodes and database; single NAT documented as a compromise | 3 | Planned | route table dump |
| NET-04 | Security groups scoped to the minimum, no `0.0.0.0/0` on data ports | 3 | Planned | `describe-security-groups` |
| NET-05 | VPC endpoints replace NAT traffic where cheaper/safer | 3 | Planned | endpoint list + cost delta |
| NET-06 | Emulator bound to `127.0.0.1` only | 2 | Planned | `docker run` line + a failed external connect |

## 3. Supply chain

| ID | Control | Layer | Status | Evidence |
| --- | --- | --- | --- | --- |
| SC-01 | Actions pinned by commit SHA | CI | Planned | workflow file + SHA list |
| SC-02 | Least-privilege `permissions:` per workflow job | CI | Planned | workflow file |
| SC-03 | No secrets available to fork PRs | CI | Planned | a deliberately failing fork-PR run |
| SC-04 | SBOM produced per image | CI | Planned | SBOM file + tool version |
| SC-05 | Image scan gate on HIGH/CRITICAL with expiring exceptions | CI | Planned | scan output, exception record |
| SC-06 | Images signed; identity recorded | CI | Planned | `cosign verify` output |
| SC-07 | Admission rejects unsigned/unapproved images | 1, 3 | Planned | denied `kubectl apply` output |
| SC-08 | Images referenced by digest only | 1, 3 | Planned | `kubectl get deploy -o yaml` grep |
| SC-09 | Base images pinned by digest | CI | Planned | Dockerfile |
| SC-10 | Gitleaks on history before publication | repo | Planned | scan output |

## 4. Workload hardening

| ID | Control | Status | Evidence |
| --- | --- | --- | --- |
| WL-01 | Pod Security Standards `restricted` enforced on app namespaces | Planned | `kubectl label ns` + a denied privileged pod |
| WL-02 | Non-root, read-only root filesystem, all capabilities dropped | Planned | manifest + `kubectl exec` proving no write |
| WL-03 | Resource requests and limits on every container | Planned | a policy denial for a container without limits |
| WL-04 | ResourceQuota and LimitRange per namespace | Planned | `kubectl describe quota` |
| WL-05 | Liveness/readiness/startup probes distinct and correct | Planned | a DB outage where readiness fails but liveness does not |
| WL-06 | Graceful shutdown with connection draining | Planned | logs showing drain during a rolling update |

## 5. Data

| ID | Control | Status | Evidence |
| --- | --- | --- | --- |
| DATA-01 | Parameterised SQL only | Planned | code review + a test with a malicious string |
| DATA-02 | Secrets never in Git; synced from a store | Planned | history scan clean + ESO/secret manifest showing a reference only |
| DATA-03 | Encryption at rest (RDS, EBS, S3, etcd) | Planned | service configuration output |
| DATA-04 | Encryption in transit for DB and internal gRPC | Planned | connection string / TLS config |
| DATA-05 | Backup and restore actually performed, with RTO/RPO measured | Planned | restore log and timings |
| DATA-06 | Synthetic data only; no PII | Planned | fixture review |

## 6. Observability and detection

| ID | Control | Status | Evidence |
| --- | --- | --- | --- |
| OBS-01 | One trace id propagates REST → gRPC → event → logs | Planned | a trace link and the matching log lines |
| OBS-02 | Authorization headers and bodies never logged | Planned | log sample + collector redaction config |
| OBS-03 | Two alerts exist and have been fired deliberately | Planned | alert history |
| OBS-04 | Admission denials are visible as a metric | Planned | Prometheus query result |

## 7. Cost and lifecycle

| ID | Control | Status | Evidence |
| --- | --- | --- | --- |
| FIN-01 | Every resource tagged `project`, `owner`, `env`, `expiry` | Planned | tag output |
| FIN-02 | Verified itemised estimate before any apply | Planned | cost model with cited prices |
| FIN-03 | Teardown task approved before provisioning | Planned | approval record |
| FIN-04 | Residual resource scan after destroy | Planned | scan output across services |
| FIN-05 | Bounded replica and node maxima | Planned | HPA/ASG config |

## 8. Process controls and their honesty problem

| ID | Control | Status | Note |
| --- | --- | --- | --- |
| PROC-01 | Pull request required for every change to `main` | **Not enforceable — verified** | GitHub Free refuses rulesets and branch protection on private repos (403). Compensating: documented convention, CI status check on the branch, reviewer named in the PR body |
| PROC-02 | Independent reviewer (builder ≠ evaluator) | **Not enforceable — verified** | Same plan limitation, plus only one org member today (Q-05) |
| PROC-03 | ADR for every material decision | Planned | `docs/adr/` |
| PROC-04 | Approval record per major task | Planned | `coordination/APPROVALS.md` |
| PROC-05 | No force-push, no history rewrite | Planned | convention + training |

Rows PROC-01 and PROC-02 are the most important entries in this document precisely because they are **not** enforced. Presenting them as enforced would be the exact failure this project is supposed to teach against.

## 9. Framework mapping

Mapping is for learning and for locating each control in a recognised structure. It is not an attestation.

| Framework | What is used | What is claimed |
| --- | --- | --- |
| CIS Kubernetes Benchmark | a subset of control checks, run manually with `kube-bench` if added | nothing |
| SLSA | build provenance concepts, evaluated against the level definitions | the level actually evidenced, in `docs/architecture/DELIVERY_AND_SECURITY.md` §2 |
| NIST SSDF (SP 800-218) | practice mapping for the secure development lifecycle | nothing |
| OWASP ASVS / Top 10 | input validation, authn, error handling checks | nothing |

A mapping table is not a certificate. The final case study must list which controls were tested and which were deferred.
