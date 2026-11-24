# Project Aegis — gap analysis and capability matrix

**Status:** `Verified` where stated, `Not run` otherwise. Written 2026-11-25.
**Purpose:** answer three questions honestly: what exists, what is missing against the stated goal, and what can be introduced next.
**Rule:** nothing in this file is called "production ready" or "enterprise ready". This is a learning project with production-oriented practices. Those are different claims, and conflating them is the one thing the brief forbids outright.

---

## 1. What exists today

Measured against the five repositories at 2026-11-25. Each row names the evidence.

| Capability | State | Evidence |
| --- | --- | --- |
| REST edge service (Rust/Axum) | **Built, 59 tests pass** | `aegis-api`, `cargo test` exit 0, clippy clean |
| Domain service (Rust/Tonic) | **Built, 57 tests pass against real Postgres 17 and NATS** | `aegis-shipment`, verified from a fresh database |
| Domain state machine | **Built**, one const table, typed errors | `aegis-shipment/crates/domain/src/status.rs` |
| Idempotency | **Built**, unique constraint in schema | migrations `0001`–`0004` |
| Event outbox + JetStream consumer | **Built**, bounded queues, duplicate-safe | `aegis-shipment/crates/messaging` |
| Canonical contracts | **Built** 2026-11-25 | `aegis-project/contracts/` |
| K8s desired state, three namespaces | **Built**, renders 17 objects per overlay | `aegis-gitops/base`, `overlays/` |
| PSS `restricted`, quota, RBAC, default-deny | **Built** | `aegis-gitops`, `verify-overlays.rb` PASS |
| OpenTofu network module | **Built**, 18 resources apply and destroy against the emulator | `aegis-infrastructure/modules/network` |
| AWS API acceptance matrix | **Verified**, 31 of 34 operations 2xx | `docs/research/EMULATOR_COVERAGE.md` |
| Cluster with Cilium CNI | **Verified on a live cluster** | `AEGIS-061` report; `verify-cni.sh` 12 checks exit 0; Hubble verdicts in four states |
| Network policy enforcement | **Verified both directions** | cross-namespace denied as `EGRESS DENIED`, then `INGRESS DENIED`, then `FORWARDED`, then denied again |
| Pod Security `restricted` admission | **Verified by refusal** | an unscoped pod was rejected at admission with the four violated fields named |
| Argo CD controller | **Installed and running**, five pods | `helm list` status `deployed`, chart `argo-cd-10.19.0` |
| Prometheus + kube-state-metrics | **Running**, with a known allow-list gap | DNS and API-server egress missing from `aegis-platform` default-deny |
| CI and supply chain | **Implemented, never executed** | no runner; signing `Deferred, not implemented` |
| Canonical contract pinning | **Verified both directions** | exit 0 matching, exit 1 on one tampered file, both services |

## 2. What is missing, by area

### 2.1 Delivery and GitOps

| Gap | Why it matters | Owner task |
| --- | --- | --- |
| No running cluster with a real CNI | Nothing in `aegis-gitops` has been reconciled; every render proves shape, not behaviour | AEGIS-070 |
| Argo CD not yet installed | No drift detection, no rollback evidence, no Git-only delivery | AEGIS-076 |
| No image build pipeline | Manifests pin a placeholder digest; nothing produces a real one | AEGIS-072 |
| No progressive delivery | Argo Rollouts was deferred by D-107; canary and blue/green are unproven | future |
| No environment promotion evidence | dev/staging/prod-sim exist as overlays but nothing has been promoted between them | AEGIS-076 |

### 2.2 Security and supply chain

| Gap | Why it matters | Owner task |
| --- | --- | --- |
| **`cosign` not installed → no image signing** | Admission cannot verify a signature that does not exist. ADR-0007 rule 4 is Audit-only | needs owner decision |
| Kyverno not yet enforcing | Policy exists conceptually; no denial has been observed | AEGIS-072 |
| No SBOM published per image | `syft` absent; a CycloneDX SBOM via `trivy` is the workaround | AEGIS-072 |
| No vulnerability gate | `trivy` is installed but nothing blocks a build on a finding | AEGIS-072 |
| No runtime threat detection | Falco/Tetragon deferred by D-107 | future |
| No mTLS between services | Requires Cilium mutual auth or a mesh; mesh category deferred | future |
| No secrets manager | Passwords are local throwaway values; no external secrets operator | future |

### 2.3 Networking

| Gap | Why it matters | Owner task |
| --- | --- | --- |
| Cilium not yet running | Default-deny is declared in YAML but unenforced | AEGIS-070 |
| No ingress or gateway | ADR-0006 deliberately unaccepted; access is `port-forward` only | needs owner decision (Q-06) |
| No TLS anywhere | No certificate management, no cert-manager | future |
| No L7 policy | Named as a decision in ADR-0009, not an oversight | future |

### 2.4 Observability

| Gap | Why it matters | Owner task |
| --- | --- | --- |
| No telemetry backend running | Services emit OTel but nothing collects it yet | AEGIS-074 |
| No correlated trace evidence | The one proof that matters: one request, one trace id, three signals | AEGIS-074 |
| No SLO measurement | `docs/sre/SLO.md` defines SLOs; nothing computes them | AEGIS-074 |
| No alerting | Defined in ADR-0010, not yet firing | AEGIS-074 |

### 2.5 Reliability

| Gap | Why it matters | Owner task |
| --- | --- | --- |
| No load baseline | `k6` installed, never run against these services | AEGIS-078 |
| No failure experiments | Three induced failures are a day-4 gate and none has run | AEGIS-078 |
| No backup or restore | Q-08 open; no RPO/RTO evidence | future |
| No chaos testing | Deferred by D-107 | future |

### 2.6 Cloud (Layer 3)

| Gap | Why it matters | Owner task |
| --- | --- | --- |
| **No AWS account** | Everything Layer 3 is unreachable | Q-03, G3 |
| **EKS cannot be validated at Layer 2** | Emulator returns 403 on `CreateCluster` as of 2026-11-25 | needs owner decision |
| No spend ceiling | D-006 deferred it; no apply is authorised | Q-04 |
| Cost model has empty cells | Every price is a TBD until there is a region and account | future |

### 2.7 Engineering hygiene

| Gap | Why it matters | Owner task |
| --- | --- | --- |
| Migration numbering trap | `0005` grants what `0003`/`0004` need; strict numeric order silently loses the deferrable constraint | follow-up |
| No branch protection | GitHub Free refuses rulesets on private repos (403, verified) | Q-01 |
| Only one org member | No independent review is possible | Q-05 |
| `SQLX_OFFLINE` cache absent | Compile-time query checking is not actually compile-time | follow-up |

## 3. What can be introduced next

Ranked by value per unit of effort, not by novelty.

| Candidate | Value | Cost | Note |
| --- | --- | --- | --- |
| **Signing with `cosign`** | Turns AV-01 from Audit to enforced; closes the largest supply-chain gap | needs one tool install approval | highest value item on this list |
| Argo Rollouts | Canary with metric-based analysis; the real progressive-delivery lesson | medium | best first candidate after signing, per D-107 |
| cert-manager + Gateway API | Makes TLS and exposure real without a cloud load balancer | medium | blocked on ADR-0006 |
| KEDA | Scale on outbox lag rather than CPU — the correct signal for this workload | low | deferred by D-107 |
| External Secrets Operator | Removes local passwords from manifests | low | needs a backend to point at |
| Falco or Tetragon | Runtime threat detection, eBPF-native (pairs with Cilium) | medium | deferred by D-107 |
| Karpenter | Node autoscaling | high | needs real EKS (G3) |
| OpenCost | Per-request cost, which R-005 asks for | medium | needs real spend to be meaningful |

## 4. The honest summary

The platform layer is substantially built and genuinely tested at the application and schema level. The **cluster and delivery layer has never run**, which is why four workstreams are currently open. Until a cluster reconciles `aegis-gitops` from Git and a request produces one correlated trace across three signals, the word "GitOps" and the word "observability" are design claims, not evidence.

The two hard blockers that no amount of engineering removes are: **no AWS account** (so EKS, RDS, real IAM and real cost are untestable) and **no `cosign`** (so signature enforcement is impossible). Both need an owner decision, not more code.

There is now a working local cluster, which changes the picture materially: the platform layer is no longer a design claim. Cilium enforces policy and the enforcement is observable in flow data. What is still missing is the *delivery* half — Argo CD is installed but nothing has been synced from Git yet — and the *telemetry* half, where three of the five backends are not installed and the one that is cannot reach the API server.

## 5. Next action

Run `make verify` (see `docs/VERIFICATION_GUIDE.md`) after the four open workstreams merge, and record the first real result for each row in §1 marked "In progress".
