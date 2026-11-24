# AWS / EKS design

**Status:** Draft LLD, `Proposed`. **Nothing here has been provisioned.** No AWS account exists. Costs are order-of-magnitude planning figures from the cited public price pages, not a quote.

## 1. Non-negotiables before any apply

1. Account exists, MFA on, root locked away, least-privilege human access configured.
2. Region chosen and written down; the emulator has no region and implies nothing about the cloud region.
3. An itemised estimate exists from current public prices for that region, with a pessimistic case.
4. A spend ceiling and total lab cap are approved (Q-04).
5. A teardown task is approved **before** provisioning, not after.
6. Tags on every resource: `project=aegis`, `owner=`, `env=`, `expiry=`.

## 2. Topology

```mermaid
flowchart TB
  subgraph vpc["VPC 10.20.0.0/16 — 2 AZs"]
    subgraph pub["Public subnets"]
      NAT[NAT gateway x1]
      ELB[Load balancer, later]
    end
    subgraph priv["Private subnets"]
      NG1[managed node group AZ-a]
      NG2[managed node group AZ-b]
      RDS[(RDS PostgreSQL, single-AZ)]
      VPCE[VPC endpoints: ECR api/dkr, S3, logs]
    end
    EKS[EKS control plane<br/>private + restricted public endpoint]
  end
  NG1 --> EKS
  NG2 --> EKS
  NG1 --> VPCE
  NG2 --> VPCE
  NG1 --> NAT
  NG2 --> NAT
  NG1 --> RDS
  NG2 --> RDS
  ECR[(ECR repositories)] --> NG1
```

## 3. Deliberate cost compromises

| Choice | Lab decision | Production would differ because |
| --- | --- | --- |
| NAT | 1 NAT gateway | an AZ failure removes egress for both AZs; production uses one per AZ or none with endpoints |
| RDS | single-AZ, small burstable or `m` class | no automatic failover; production needs Multi-AZ and PITR |
| Node group | one managed group, 2 AZs, small instances | no separate system/workload pools |
| EKS endpoint | public restricted by CIDR + private | production restricts to private with a bastion/VPN |
| Control plane | standard support only | extended support costs 6× |
| Observability | in-cluster, short retention | managed, long retention |
| Clusters | 1 | one per environment, often per account |

## 4. Identity

- Human access: IAM Identity Center or EKS access entries with short-lived credentials. No long-lived access keys on laptops, ever.
- Workload access to AWS: **EKS Pod Identity** is the default candidate; IRSA is the documented alternative. The choice is an ADR because it constrains which SDK versions and which trust policies are used.
- No node-role permissions beyond what the CNI, EBS CSI driver and log agent require.
- Each namespace gets its own service account and its own least-privilege role. A pod in `dev` must not be able to read the `prod-sim` secret.

## 5. Networking and ingress

Baseline: no public application exposure during the first cloud lab. Access by `kubectl port-forward` through an authenticated, audited path.

If ingress is required, exactly one solution is chosen (ADR-0006) among:
- an AWS-native load balancer via the in-tree/out-of-tree controller,
- a Gateway API implementation with AWS LB configuration,
- a self-managed Gateway API data plane.

Constraints regardless of choice: no plaintext public endpoint, TLS terminated with a provider-generated certificate only where that is genuinely free of charge for the hostname used, and one gateway only (D-104).

## 6. Kubernetes version and skew

Pin the EKS Kubernetes version after the lab dates are known, then record: the version, its standard-support end date, the node AMI family, `kubectl` skew, and every add-on version from the EKS add-on catalogue. Do not default to "latest". **Status: Not researched.** `docs/research/COMPATIBILITY.md` tracks it.

## 7. Provisioning order

```mermaid
flowchart LR
  A[state bucket + lock] --> B[IAM roles]
  B --> C[VPC, subnets, endpoints]
  C --> D[ECR]
  D --> E[EKS control plane]
  E --> F[node group + add-ons]
  F --> G[bootstrap: Argo CD, Kyverno]
  G --> H[GitOps owns everything after]
  F --> I[RDS]
  I --> J[secrets: DB URL into Secrets Manager]
  J --> H
```

Circular dependency to avoid: the cluster must not depend on a Kubernetes object that only exists after Argo CD runs, and Argo CD must not be bootstrapped by the same apply that the cluster needs to exist for. The split is: OpenTofu creates, `bootstrap/` installs the controller once, GitOps takes over.

## 8. Remote state

- S3 bucket, versioned, encrypted, public access blocked, in the same region, created by a separate bootstrap root with its own local state that is deliberately small and reviewed.
- Locking by native S3 lockfile support rather than a DynamoDB table if the installed OpenTofu version supports it; verify before designing around it.
- One state root per lifecycle and blast radius: `bootstrap`, `network`, `cluster`, `data`. Not one giant root.
- Never commit state, plans or outputs containing secrets.

## 9. Teardown ordering

Reverse of provisioning, with these traps handled:

1. Stop load generators, suspend Argo CD auto-sync, scale application replicas to zero.
2. Delete objects that create cloud resources indirectly: `Service type=LoadBalancer`, `PersistentVolumeClaim`s (they leave EBS volumes and load balancers behind), ingress objects.
3. Wait for the cloud controllers to finish, then verify no ELB, target group or EBS volume remains.
4. Destroy data roots last, with an explicit decision about snapshots (a snapshot is a residual bill).
5. Destroy cluster, then network, then IAM, then the state bucket last, with `prevent_destroy` removed deliberately.
6. Verify residuals across EKS, EC2/ENI, NAT/EIP, ELB, EBS, RDS and snapshots, ECR, CloudWatch logs, S3 versions, IAM.
7. Record evidence. Billing lags; do not claim zero future charges from a successful destroy.

Full procedure: `docs/finops/TEARDOWN_PLAN.md`.

## 10. What this design does not prove

Surviving one node loss in a shared cluster is not a production SLO. Namespace isolation is not tenancy. A single-AZ database is not a recovery story. Every cloud claim in the final case study must name the experiment that produced it.
