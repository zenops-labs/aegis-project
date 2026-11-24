# Teardown plan

**Status:** `Draft`. Rehearsed **locally only**. No cloud teardown has been executed, because no cloud resource has been created.
**Rule:** teardown is approved **before** provisioning, not after. A teardown plan written when the bill arrives is a recovery, not a plan.

## 1. Principles

1. Destroy in reverse dependency order.
2. Remove objects that create cloud resources *indirectly* before destroying the cluster — this is where almost all orphaned spend hides.
3. Never delete a resource the project does not own. Verify by tag and by name prefix.
4. Preserve evidence, not resources.
5. A successful destroy is not proof of zero future charges. Billing lags; state the lag.

## 2. Pre-destroy checklist

| Step | Command / action | Why |
| --- | --- | --- |
| 1. Announce and freeze | note the window; nobody deploys | prevents recreation mid-teardown |
| 2. Stop load | stop k6 runs | a running load test can keep HPA scaled up and delay node drain |
| 3. Suspend GitOps sync | `argocd app set <app> --sync-policy none` for all apps | otherwise Argo CD recreates what you delete |
| 4. Scale apps to zero | `kubectl scale deploy --all --replicas=0 -n <ns>` | frees nodes, simplifies drain |
| 5. Delete `Service type=LoadBalancer` | `kubectl delete svc -l <label> -n <ns>` | each one owns an ELB/NLB and target groups |
| 6. Delete Ingress/Gateway objects | `kubectl delete ingress,gateway --all -n <ns>` | they own load balancers |
| 7. Delete PVCs deliberately | `kubectl get pvc -A` then delete | each PVC owns an EBS volume; deleting the cluster first leaves the volume |
| 8. Wait for controllers | poll `aws elbv2 describe-load-balancers`, `aws ec2 describe-volumes` | the controller is asynchronous; destroying during cleanup causes leaks |
| 9. Verify no cloud objects remain | see §4 | do not skip |

## 3. Destroy order

```mermaid
flowchart TB
  N[Stop load, suspend Argo CD, scale to 0] --> LB[Delete LB services, ingress, gateways]
  LB --> PVC[Delete PVCs, confirm EBS volumes gone]
  PVC --> APP[Destroy application roots: RDS, ECR, secrets]
  APP --> SNAP{Snapshot retained?}
  SNAP -->|yes, approved| KEEP[Record cost + owner + expiry]
  SNAP -->|no| DEL[Destroy RDS, verify snapshots]
  KEEP --> CL[Destroy EKS cluster + node groups]
  DEL --> CL
  CL --> NET[Destroy NAT, endpoints, subnets, VPC, EIP]
  NET --> IAM[Destroy workload IAM roles and policies]
  IAM --> LOGS[Delete CloudWatch log groups]
  LOGS --> ECR[Delete ECR repositories]
  ECR --> STATE[Destroy state bucket LAST]
  STATE --> VERIFY[Residual scan across services]
```

Notes:

- **State bucket last.** Destroying it first orphans everything else.
- The bootstrap root's state is local and small; its `prevent_destroy` guards are removed deliberately, in a separate reviewed step.
- Deleting an ECR repository can require `--force`; that is destructive and must be an explicit action, not a flag buried in a script.
- IAM roles created by the EKS service for the cluster, and the service-linked roles AWS manages, are not the project's to delete silently. Document them.

## 4. Residual scan

Run for the region **and** for global services. Compare against the expected empty set.

```bash
aws eks list-clusters
aws ec2 describe-instances --filters "Name=instance-state-name,Values=pending,running,stopping,stopped"
aws ec2 describe-volumes
aws ec2 describe-snapshots --owner-ids self
aws ec2 describe-nat-gateways
aws ec2 describe-addresses
aws elbv2 describe-load-balancers
aws elbv2 describe-target-groups
aws rds describe-db-instances
aws rds describe-db-snapshots --snapshot-type manual
aws ecr describe-repositories
aws logs describe-log-groups
aws s3api list-buckets
aws iam list-roles --path-prefix /aegis/
aws kms list-keys
aws secretsmanager list-secrets
aws ec2 describe-network-interfaces
aws ec2 describe-security-groups
```

Filter by tag where possible. A resource without the project tag is either a mistake in tagging or not ours — both need an answer.

## 5. Evidence to capture

| Artefact | Why |
| --- | --- |
| Timestamped output of every scan above, before and after | proves the starting and ending state |
| `tofu destroy` output per root, with exit status | proves the destroy ran and succeeded |
| The retained-snapshot decision, with owner and expiry | explains a deliberate residual |
| Billing note: "billing data lags; charges may appear for up to 24 h" | prevents a false "zero cost" claim |
| Final `git` commit of the teardown branch | reproducibility |

Store in `coordination/reports/<task-id>/`, sanitised. No account IDs.

## 6. Failure handling

| Situation | Action |
| --- | --- |
| Destroy fails on a dependency | do not force. Read the error, remove the dependent object first, retry |
| A resource is owned by another team | stop, report, do not delete |
| A load balancer refuses to delete | almost always leftover security-group rules or a stuck target group; investigate before forcing |
| The state bucket is gone but resources remain | recover from the last state backup, or import; do not delete by hand without recording it |
| Time runs out mid-teardown | stop at a documented point, write the exact remaining list, escalate. Never leave an undocumented half-state |

## 7. Local teardown (rehearsed path)

```bash
k3d cluster delete aegis
docker rm -f aegis-registry 2>/dev/null || true
docker volume prune -f          # only when no other project uses this Docker VM
```

Rehearsal requirement: a participant who has never seen the cluster must be able to tear it down and bring it back using only the documentation. That is the local proxy for the cloud procedure.
