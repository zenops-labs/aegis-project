# Tool matrix

**Status:** `Proposed`. No tool in the "selected" column is installed by this document. Versions marked `Unknown` have not been verified.
**Scoring:** 1–5 per capability, weighted Security/reliability 25%, Architecture fit 20%, Efficiency 15%, Maintainability 15%, Ecosystem maturity 10%, Cost 10%, Teaching value 5%. These weights are a **proposal**, not a user-approved formula. Hard constraints (licence, budget, platform, safety) fail before scoring.

`Unknown` is not a zero. Where a row has unknowns, no total is computed — the comparison is qualitative.

## Responsibility map

| Responsibility | Primary | Documented alternative | Status |
| --- | --- | --- | --- |
| Local Kubernetes | **k3d** (v5.9.0 installed) | kind (0.33.0 installed), k3s on host | Selected provisionally, D-103 |
| Real cloud Kubernetes | **EKS** | — | Confirmed requirement |
| AWS API emulation | **aws/aws-emulator** (v1.0.603, smoke-tested locally) | LocalStack (contingency, needs approval) | Confirmed D-005 |
| IaC | **OpenTofu** (v1.12.5 installed) | Terraform (not installed), CDK, CloudFormation | Provisional |
| GitOps | **Argo CD** | Flux | Open, ADR-0005 |
| Packaging | **Helm** (v4.2.3 installed) | Kustomize (bundled with kubectl) | Provisional; Helm for third-party charts, Kustomize overlays for our own manifests is a candidate hybrid |
| Policy | **Kyverno** | Gatekeeper | Open, ADR-0007 |
| Secrets in cluster | External Secrets Operator | Sealed Secrets, SOPS+age | Open |
| Image scanning | **Trivy** (0.70.0 installed) | Grype | Provisional |
| SBOM | **Syft** | Trivy SBOM output, cdxgen | Provisional |
| Image signing | **Cosign** (not installed) | Notary v2 | Provisional |
| Secret scanning | **Gitleaks** (8.30.1 installed) | TruffleHog, GitHub secret scanning (paid on private repos) | Provisional |
| Policy-as-code for IaC | Checkov or Trivy config | tfsec (superseded), Open Policy Agent | Open |
| Messaging | **NATS JetStream** | SQS/SNS, RabbitMQ, Kafka | Provisional R-010 |
| Database | **PostgreSQL** locally, **RDS PostgreSQL** in cloud | — | Confirmed managed RDBMS requirement |
| Cache | **Valkey** | Redis (licence change), Memcached | Provisional |
| Application framework | **Axum + Tonic + Tokio + SQLx** | Actix, Poem | Provisional |
| Telemetry SDK | **OpenTelemetry** | vendor agents | Provisional |
| Metrics | **Prometheus** | VictoriaMetrics, Mimir | Provisional |
| Dashboards | **Grafana** | Perses | Provisional |
| Traces | **Tempo** | Jaeger | Provisional |
| Logs | **Loki + Fluent Bit** | Vector, Promtail (deprecated path) | Provisional |
| Load testing | **k6** (v1.5.0 installed) | Vegeta, Locust | Provisional |
| CI | **GitHub Actions** | — | Constrained by the org plan |
| Runtime security | Falco or Tetragon | — | Deferred (D-107) |
| CNI / policy | VPC CNI + Kubernetes NetworkPolicy first | Cilium | Deferred (D-107) |
| Autoscaling | HPA | KEDA, Karpenter | HPA in milestone; others deferred |
| Progressive delivery | Argo Rollouts | Flagger | Deferred |
| Cost visibility | manual estimate + tags | OpenCost, Kubecost | Deferred |

## Comparison notes that matter

### Local Kubernetes: k3d vs kind
k3d runs k3s in Docker: fast start, small footprint, built-in registry, and its service load balancer can be disabled. kind runs upstream Kubernetes in Docker: closer to upstream defaults, widely used by CNCF projects for conformance-style testing, marginally heavier.
Not a security difference. Both run containers with elevated privileges on the host; neither isolates hostile workloads.
Decision D-103: k3d primary, kind documented and used for CI if the need appears.

### GitOps: Argo CD vs Flux
Argo CD has a UI that helps teach desired-state reconciliation and is easier to demo to beginners. Flux is lighter and more composable, with a steeper conceptual curve and no UI.
Memory cost on a 16 GB laptop is the practical constraint, not capability. Decision deferred to ADR-0005 with measured memory, not opinion.

### Policy: Kyverno vs Gatekeeper
Kyverno policies are Kubernetes resources; no second language to learn. Gatekeeper uses Rego, which is a transferable skill and a better long-term investment but a bigger upfront cost for a four-day milestone.
Kyverno also provides `verifyImages`, which collapses two responsibilities into one engine — attractive, and a vendor-lock-in consideration to state honestly.

### Messaging: NATS JetStream vs managed queues
NATS teaches durable consumers, ack semantics, redelivery and dead-lettering in one local binary, with no cloud dependency. SQS is cheaper to operate but hides the mechanics and cannot be run faithfully in the emulator for the parts that matter. R-009 requires lightweight messaging; NATS fits.

## Hard constraints checked

| Constraint | Result |
| --- | --- |
| Licence compatibility with Apache-2.0 distribution | Not yet reviewed per tool. Required before publication (G5) |
| ARM64 availability for every image and binary | Partially verified: k3d, kind, kubectl, helm, tofu, cargo, k6, trivy run natively on arm64 here. Container images for NATS, Valkey, Postgres, Argo CD, Kyverno, Prometheus, Grafana, Tempo, Loki are multi-arch per their projects but unverified here |
| Runs on a 16 GB laptop | Unverified. See `docs/architecture/LOCAL_STACK.md` budget and `docs/sre/EXPERIMENT_PLAN.md` E-0 |
| No paid SaaS in the critical path | Holds. GitHub Free Actions minutes are the one quota to watch |
| No credentials required for the local lab | Holds, except the emulator's own dummy credentials |

## Next actions

Each unknown above becomes a task in `coordination/tasks.yaml` with a specific question, a source to read and a decision it feeds. A matrix row without a source is not evidence.
