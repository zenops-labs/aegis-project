# Project Aegis — high-level architecture

**Status:** Draft HLD. `Proposed`, not approved. Approval arrives with the G1 architecture packet.
**Scope:** local lab, real-cloud target, delivery path, security and telemetry boundaries. Low-level designs are in `docs/architecture/`.

## 1. What the system is

```mermaid
flowchart LR
  subgraph client["Client"]
    U[curl / k6 / learner]
  end

  subgraph edge["Edge"]
    API["aegis-api<br/>REST + JWT validation"]
  end

  subgraph domain["Domain"]
    SHIP["aegis-shipment<br/>gRPC + REST handlers"]
    WORKER["optional worker<br/>JetStream consumer"]
  end

  subgraph data["Data"]
    PG[(PostgreSQL / RDS)]
    VK[(Valkey)]
    NATS[[NATS JetStream]]
  end

  subgraph obs["Telemetry"]
    COL[OTel Collector]
    PROM[Prometheus]
    TEMPO[Tempo]
    LOKI[Loki]
    GRAF[Grafana]
  end

  U -->|HTTPS/HTTP local| API
  API -->|gRPC| SHIP
  SHIP --> PG
  SHIP --> VK
  SHIP -->|publish shipment.*| NATS
  NATS -->|consume| WORKER
  SHIP --> COL
  API --> COL
  WORKER --> COL
  COL --> PROM
  COL --> TEMPO
  COL --> LOKI
  GRAF --- PROM
  GRAF --- TEMPO
  GRAF --- LOKI
```

Two independently deployable services. The worker is a second binary in `aegis-shipment` and is deployed separately only if it earns its place; the event consumer can start in-process for the first milestone.

## 2. Why this shape

| Choice | Reason | Trade-off accepted |
| --- | --- | --- |
| API gateway service separate from the domain service | Exercises network hops, deadlines, retries and cross-service tracing — the actual learning target | One more deployment to operate |
| gRPC between services | Generates real contract and codegen work, and a realistic failure surface | Harder to debug than plain REST from a browser |
| Events for the tracking timeline | Makes idempotency, ordering, replay and backpressure concrete | Requires an outbox or an accepted at-least-once gap |
| Postgres for state, Valkey for reads | Managed-relational learning plus a cache that can be made to fail on purpose | Cache invalidation becomes a real problem to teach |
| NATS JetStream over Kafka | Single small binary, low memory, real persistence and consumer semantics | Smaller ecosystem; fewer résumé keywords |

## 3. Three execution layers

```mermaid
flowchart TB
  subgraph L1["Layer 1 — local Kubernetes (k3d)"]
    K1[k3s server + agents]
    A1[Rust services]
    D1[Postgres, NATS, Valkey]
    P1[OTel, Prometheus, Grafana, Argo CD]
  end

  subgraph L2["Layer 2 — AWS Emulator"]
    E1[AWS API surface on 127.0.0.1:9297]
    E2[S3 · DynamoDB · SQS/SNS · Secrets Manager · KMS · STS · IAM]
  end

  subgraph L3["Layer 3 — real AWS (not yet authorized)"]
    W1[VPC · EKS · RDS · ECR · ELB]
  end

  APP[application and OpenTofu] --> K1
  APP -->|"SDK / CLI only"| E1
  APP -->|"only after G3"| W1
  L2 -.->|"accepts the API call<br/>but runs no node, pod or packet"| L3
```

**Layers are not substitutes.** Verified by direct call in G0 (emulator `v1.0.603`): creating a VPC, subnets, security groups, an EKS cluster record and a node-group record all return 200, and the emulated RDS endpoint is a real PostgreSQL wire-protocol server. Verified gap: nothing was observed running a node, scheduling a pod, or authorising IAM — and an open issue still reports that the emulated cluster's Kubernetes API lacks an OpenAPI discovery document, so `kubectl apply` fails client-side validation. See `docs/research/EMULATOR_COVERAGE.md` and `coordination/reports/AEGIS-020/`.

Consequences for the design:

- Layer 1 is the only place where scheduling, networking, probes, rollouts, policy admission and pod failure are real.
- Layer 2 is where infrastructure code and AWS SDK calls are proven to be *shaped* correctly: provider schema, dependency order, IAM policy documents, presigned URLs, queue and secret semantics — cheaply and offline.
- Layer 3 is the only place where IAM actually authorises, security groups actually filter, nodes actually run, and ELB and RDS actually exist.
- Neither Layer 1 nor Layer 2 evidence may be presented as Layer 3 evidence, and an accepted API call is not a running cluster.

## 4. Trust boundaries

```mermaid
flowchart LR
  subgraph untrusted["Untrusted"]
    INET[Internet / learner laptop]
    PR[fork PR code]
  end

  subgraph semi["Semi-trusted"]
    CI[GitHub Actions runner]
    REG[Container registry]
  end

  subgraph cluster["Cluster — trusted only after admission"]
    NS1[dev ns]
    NS2[staging ns]
    NS3[prod-sim ns]
  end

  subgraph aws["AWS account — highest trust"]
    IAM[IAM / STS]
    RDS[(RDS)]
  end

  INET -->|"authn + authz"| NS1
  PR -->|"no secrets, no cloud creds"| CI
  CI -->|"push immutable digest"| REG
  REG -->|"admission policy"| NS2
  NS1 -.->|"denied by default"| NS2
  NS3 -->|"IRSA / Pod Identity, scoped"| IAM
  NS3 --> RDS
```

Boundaries that must be enforced, not assumed: git → CI, CI → registry, registry → cluster, namespace → namespace, pod → AWS API, pod → database, agent → anything.

Details and the control matrix are in `docs/security/THREAT_MODEL.md` and `docs/security/CONTROL_MATRIX.md`.

## 5. Resource ownership — one writer per field

| Resource | Owner | Everyone else |
| --- | --- | --- |
| AWS accounts, VPC, EKS, RDS, ECR, IAM roles | `aegis-infrastructure` (OpenTofu) | read only |
| Bootstrap of the cluster and the GitOps controller | `aegis-infrastructure`, once, then handed over | — |
| All Kubernetes objects after bootstrap | `aegis-gitops` (Argo CD) | never `kubectl apply` in the delivery path |
| Application replica count within `min..max` | HPA (later KEDA) | values files set the bounds only |
| Node capacity (later) | Karpenter, if selected | static node groups own it until then |
| Secret values | Secrets Manager / local secret store | pods reference, never embed |
| Image build and publish | `aegis-api`/`aegis-shipment` CI | GitOps promotes digests only |
| Contracts (OpenAPI, protobuf, events) | `aegis-project` (provisional, Q-10) | consumers pin a revision |

Two reconcilers writing the same field is the most common self-inflicted outage in this kind of project. This table is the rule.

## 6. Lifecycle

```mermaid
sequenceDiagram
  participant Dev
  participant Git as aegis-gitops
  participant Argo as Argo CD
  participant K8s as k3d / EKS
  participant Obs as telemetry

  Dev->>Git: PR with image digest
  Git->>Argo: desired state changed
  Argo->>K8s: apply, wait for health
  K8s->>Obs: metrics, traces, logs
  Obs-->>Dev: dashboard and alerts
  Dev->>Git: revert (rollback)
  Note over K8s: schema migrations stay backward compatible<br/>for one release so revert is safe
```

Rollback is a Git revert of the digest, not a rebuild. Database migrations are additive for one release so that the previous image still runs.

## 7. Cost and blast radius

| Control | Lab value | Enterprise difference |
| --- | --- | --- |
| Clusters | 1 | one per environment, often per account |
| Accounts | 1 | separate accounts with SCPs and consolidated billing |
| NAT | single NAT gateway, or none with endpoints | one per AZ |
| RDS | single-AZ small instance | Multi-AZ, larger, with PITR |
| Availability zones | 2 for node groups, 1 for RDS | 3 |
| Teardown | full destroy after the lab | persistent with drift detection |

These compromises are chosen for cost and are stated explicitly in `docs/finops/COST_MODEL.md`. They are not production recommendations.

## 8. Open architecture questions

Ingress (Q-06), GitOps controller (Q-07), contract publication (Q-10), backup mechanism (Q-08). Each resolves through an ADR before implementation.
