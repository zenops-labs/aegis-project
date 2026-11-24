# Glossary

Terms used in this project. Definitions are written for someone who knows Linux and Docker but is new to cloud-native operations.

| Term | Meaning in this project |
| --- | --- |
| **ADR** | Architecture Decision Record. A short document capturing one decision, its context, the alternatives and the consequences. Immutable once accepted; superseded, never edited into agreement. |
| **Admission** | The step where the API server asks a controller (Kyverno) whether a request is allowed, before the object is persisted. Denial happens here, not later. |
| **Blast radius** | The set of things a failure can damage. A namespace has a smaller blast radius than an account. |
| **Cache stampede** | Many concurrent requests miss the same key and all hit the database at once. Mitigated with single-flight, not with a longer TTL. |
| **Carry / digest** | An image is identified by `repo@sha256:…`. A tag is a mutable pointer; a digest is content. Delivery must use digests. |
| **Chaos engineering** | Deliberately injecting failure to learn how the system behaves. In this project: manual injection first, tooling only if it earns its place. |
| **Cloud-native** | Designed for dynamic, API-driven infrastructure: declarative, reconciled, horizontally scalable, observable. Not simply "runs in a cloud". |
| **Control plane** | The components that decide *what should happen* (API server, scheduler, controllers). The **data plane** does the work (kubelet, containers, proxying). |
| **Declarative vs imperative** | Declarative states the desired end state and lets a reconciler reach it; imperative states the steps. IaC and GitOps are declarative. |
| **Deadline** | A budget for a whole call chain. Stronger than a timeout, because it propagates: each hop must answer within what is left. |
| **Dead-letter** | The destination for messages that failed too many times, kept so they can be inspected rather than lost. |
| **Drift** | Difference between the desired state in Git and the actual state. GitOps is the mechanism that detects and removes drift. |
| **Emulator (AWS)** | `aws/aws-emulator`. Serves AWS APIs locally with in-memory state. Application-tier fidelity. Does not emulate EKS/VPC faithfully and is explicitly not for security testing. |
| **Error budget** | `1 − SLO`. The amount of failure allowed before a release freeze or a design change. |
| **Eviction** | When the kubelet removes a pod because the node is under pressure (memory, disk). A pod with no requests is evicted first. |
| **Golden path** | The supported, documented way to do a common task (add a service, deploy to an environment). Replacing a developer portal. |
| **GitOps** | Git is the single source of truth for the deployed state; a controller continuously reconciles the cluster toward it. |
| **Graceful shutdown** | On SIGTERM: stop accepting new work, finish in-flight work, close connections, exit before the grace period ends. |
| **Horizontal vs vertical scaling** | More replicas vs bigger replicas. HPA scales horizontally; node size is vertical. |
| **Idempotency** | Repeating an operation produces the same final state. Required for safe retries and for at-least-once delivery. |
| **IRSA / Pod Identity** | Two ways for a pod to obtain scoped AWS credentials without stored keys. The choice is an ADR because it constrains trust policies. |
| **Lag (consumer)** | The gap between what has been produced and what has been acknowledged. The primary freshness signal for an asynchronous path. |
| **Liveness vs readiness vs startup probe** | Liveness: is the process healthy enough to keep running? Readiness: can it serve traffic now? Startup: has it finished booting? Confusing them causes outages. |
| **Namespace** | A Kubernetes scoping boundary for names and access. **Not** a security boundary against a hostile workload. |
| **Node group** | A managed set of EC2 instances joined to an EKS cluster, with a shared instance type and scaling configuration. |
| **Observability** | The ability to understand internal state from outputs (metrics, traces, logs). Distinct from monitoring, which answers known questions. |
| **Outbox pattern** | Write the state change and the event to the same database in one transaction, then publish from the outbox. Avoids the dual-write problem. |
| **Polyrepo** | One repository per deployable or ownership boundary. Chosen here (D-001). Costs cross-repo coordination; buys independent release lifecycles. |
| **Probe / request / limit** | Requests reserve capacity for scheduling; limits cap usage. A pod with a huge limit and no request is a scheduling disaster. |
| **QoS class** | Guaranteed, Burstable, BestEffort — derived from requests and limits, and the order in which pods are evicted. |
| **Reconciliation** | The loop that compares desired vs observed state and acts. The core idea behind Kubernetes, GitOps and agents. |
| **RPO / RTO** | Recovery Point Objective (how much data may be lost) and Recovery Time Objective (how long recovery may take). Both must be measured, not declared. |
| **SLI / SLO / SLA** | Indicator (measured), Objective (target), Agreement (contractual, with consequences). This project has SLIs and design SLOs, and no SLA. |
| **SBOM** | Software Bill of Materials: the inventory of what is inside an image. Useful only if something reads it. |
| **Sigstore / Cosign / keyless** | Image signing where the identity comes from the CI workflow's OIDC token rather than a long-lived private key. |
| **Soft isolation** | Separation that limits accidents but not a determined attacker. Namespaces, quotas and network policies are soft isolation. |
| **Supply chain** | Everything between a developer's commit and a running container: dependencies, build, registry, signature, admission. |
| **Teardown** | Removing every billable resource, in dependency order, with evidence. A plan, not an afterthought. |
| **TTL / retention** | How long data lives. Every store in this project has an explicit one, because unmanaged retention is unmanaged cost. |
| **Zero trust** | Never trust implicitly because of network location; authenticate and authorise every request. A direction, not a certificate. |
