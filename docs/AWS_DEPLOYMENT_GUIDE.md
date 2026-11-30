# Deploying to AWS EKS — a guided walkthrough

**Status:** `Draft`. Written 2026-11-26. Commands marked `[verified]` were run; those marked `[not run]` need an AWS account and have not been executed.
**Audience:** you, learning by doing, with the reasoning given rather than just the commands.
**Rule:** every number about cost is an estimate from published prices, not a quote. Check before you apply.

---

## 0. What you are about to build, and what it costs

A VPC, one EKS cluster, two nodes, two ECR repositories and a KMS key. Your two Rust services run in it, reachable through `kubectl port-forward` only — there is no ingress, because ADR-0006 is unaccepted.

**Rough running cost, single AZ, ARM nodes, 2026 prices:**

| Item | Per day | Notes |
| --- | --- | --- |
| EKS control plane | ~$2.40 | Fixed $0.10/hr. This is the floor; it runs whether or not you use it |
| 2 × `t4g.small` SPOT | ~$0.50 | Spot can be reclaimed, which is the point |
| NAT gateway | ~$1.08 | Often forgotten, always billed |
| ECR + KMS + logs | ~$0.10 | Small but not zero |
| **Total** | **~$4/day** | **~$120/month if you forget it** |

**The single most expensive mistake is forgetting.** Before you create anything, do step 1.

---

## 1. Guardrails first — before any resource exists

This order is not ceremonial. A budget alarm created *after* the cluster cannot warn you about the cluster.

### 1.1 Create the account and secure root

1. Create the AWS account.
2. **Turn on MFA for the root user immediately**, in the console: *Account menu → Security credentials → Assign MFA device*.
3. Do not create root access keys. Ever. If any exist, delete them.

### 1.2 Create the project user

In the console: *IAM → Users → Create user*, name it `aegis-deployer`.

- **Do not** attach `AdministratorAccess`.
- Attach `PowerUserAccess` for a lab plus `IAMFullAccess`. This is what lets EKS create its own roles. It is still too broad for production — §9 explains what to narrow.
- Turn on MFA for this user too.
- Create an **access key** and configure it locally with `aws configure`.

Why a user and not root: a leaked user key can be revoked and audited. A leaked root key cannot be contained.

### 1.3 Set the budget alarm

Console: *Billing → Budgets → Create budget → Zero-spend or monthly cost budget*.

- **Amount:** your chosen ceiling. If you have not chosen one, stop here — the readiness document says the same.
- **Alerts:** at 50% and 100% of forecast, to your email.
- **Do this before step 3.** It takes two minutes and is the difference between a $4 experiment and a $120 surprise.

### 1.4 Verify your identity and scope 

```bash
aws sts get-caller-identity    # [not run] must show your project user, not root
```

If it shows `arn:aws:iam::<acct>:root`, stop and fix it.

---

## 2. What already exists, and what you still need to build

Nothing in this repository has been applied to AWS. What exists:

| Piece | State |
| --- | --- |
| VPC, subnets, IGW, route tables, SGs | Written, validates |
| EKS cluster, node group, OIDC | Written, validates |
| ECR repositories | Written, validates |
| A root that wires them together | Written 2026-11-26, validates |
| IRSA role for a controller | **Missing** — you will create it with `eksctl` in §5 |
| Ingress | **Deliberately missing** — ADR-0006 unaccepted |

The root is `aegis-infrastructure/envs/lab`. That is the only thing you apply.

---

## 3. Provision the infrastructure

### 3.1 Find your public IP

The control plane endpoint must not be open to the world.

```bash
curl -s https://checkip.amazonaws.com    # [verified] returns your public address
```

Use that address with `/32`. The module **refuses** `0.0.0.0/0`.

### 3.2 Plan before applying

```bash
cd aegis-infrastructure/envs/lab
tofu init

# [not run] needs real credentials
cp terraform.tfvars.example terraform.tfvars      # then edit
tofu plan
```

`terraform.tfvars` is gitignored. Put in it: `region`, `owner`, `expiry`, `availability_zones = ["<region>a"]`, and `public_access_cidrs = ["<your-ip>/32"]`.

**Read the plan.** You are looking for:
- `Plan: N to add, 0 to change, 0 to destroy`
- No `destroy` lines on a first apply. If there are, something is wrong — stop.
- The region in the resource ARNs matches what you intended. A wrong region is a bill in the wrong place.

### 3.3 Apply

```bash
# [not run]
tofu apply
```

This takes **15–25 minutes**. EKS control-plane creation alone is ~10. Do not interrupt it; a half-created cluster is worse than waiting.

### 3.4 Point kubectl at the cluster

```bash
tofu output -raw configure_kubectl | sh    # [not run]
kubectl get nodes                            # [not run] expect 2 nodes, Ready
```

**If nodes never appear**, in this order:
1. `kubectl get pods -n kube-system` — is `aws-node` running? If not, the VPC CNI has an IAM problem.
2. `aws eks describe-nodegroup --cluster-name <name> --nodegroup-name default --query 'nodegroup.health'` — EKS reports its own diagnosis here.
3. Check the node role has `AmazonEKSWorkerNodePolicy`, `AmazonEKS_CNI_Policy`, `AmazonECR-ReadOnly`. All three are created by the module; a missing one is a real defect.

---

## 4. Build and push the images to ECR

This is the step that replaces `k3d image import`. On a real cluster there is no local image store, so the cluster must pull from a registry.

```bash
# [not run]
AWS_ACCOUNT=$(aws sts get-caller-identity --query Account --output text)
REGION=$(cd aegis-infrastructure/envs/lab && tofu output -raw region)
REGISTRY="$AWS_ACCOUNT.dkr.ecr.$REGION.amazonaws.com"

aws ecr get-login-password --region "$REGION" | \
  docker login --username AWS --password-stdin "$REGISTRY"
```

Build for **arm64**, because the nodes are `t4g` (Graviton). An amd64 image will fail to start with `exec format error` — the single most common ARM mistake.

```bash
# [not run]
cd aegis-api
docker build --platform linux/arm64 -t "$REGISTRY/aegis-api:$(git rev-parse --short HEAD)" .
docker push "$REGISTRY/aegis-api:$(git rev-parse --short HEAD)"

# then the same for aegis-shipment
```

**Get the digest**, not the tag. This is what replaces the local tags in the manifests:

```bash
docker inspect --format '{{index .RepoDigests 0}}' "$REGISTRY/aegis-api:<sha>"
# -> <registry>/aegis-api@sha256:...
```

### 4.1 Why a digest and not a tag

A tag is a mutable pointer. `:v1.2.3` can be republished with different bytes, so two clusters running `:v1.2.3` can run different code and nothing detects it. A digest names exact content. The `aegis-gitops` manifests enforce digest pinning; local tags are a recorded exception because there is no local registry.

---

## 5. Install what the platform needs

### 5.1 IRSA — the part that changes most on EKS

On k3d, pods that need AWS permissions get them from nothing; on EKS they need an IAM role bound to a Kubernetes service account (IRSA) or Pod Identity. This is the concept most worth learning, because it is what makes EKS secure.

Create the OIDC provider relationship and a role for the load balancer controller:

```bash
# [not run]
export CLUSTER_NAME=$(cd aegis-infrastructure/envs/lab && tofu output -raw cluster_name)
export REGION=$(cd aegis-infrastructure/envs/lab && tofu output -raw region)

eksctl utils associate-iam-oidc-provider --cluster "$CLUSTER_NAME" --region "$REGION" --approve
```

**How IRSA works**, since it will be asked in an interview: the cluster's OIDC issuer is registered in IAM as a trusted identity provider. A role's trust policy says *"only the service account `system:serviceaccount:kube-system:aws-load-balancer-controller` in cluster X may assume me"*. Kubernetes projects a short-lived token into the pod; the AWS SDK exchanges it for credentials. No static key exists anywhere.

Contrast with the wrong way: putting an access key in a Kubernetes Secret. It never expires, it is readable by anyone with Secret access, and it cannot be scoped to a workload.

### 5.2 Load balancer controller, only if you want an endpoint

```bash
# [not run] this creates a real ELB that bills hourly
helm repo add eks https://aws.github.io/eks-charts
helm install aws-load-balancer-controller eks/aws-load-balancer-controller \
  -n kube-system --set clusterName="$CLUSTER_NAME" \
  --set serviceAccount.create=false \
  --set serviceAccount.name=aws-load-balancer-controller
```

**Do not do this for a first run.** `kubectl port-forward` reaches the API without creating an ELB or opening a security group. Add the load balancer once you understand what it costs.

---

## 6. Deploy the application

### 6.1 Point the manifests at ECR

The overlays currently pin local tags. Change the image to the digest from §4:

```bash
# in aegis-gitops/overlays/dev/kustomization.yaml, under `images:`
- name: aegis-api
  newName: <account>.dkr.ecr.<region>.amazonaws.com/aegis-api
  digest: sha256:<...>
```

Commit that. The digest in Git is what makes the deployment auditable.

### 6.2 Apply

```bash
# [not run]
kubectl apply -k aegis-gitops/overlays/dev
kubectl -n aegis-dev get pods -w
```

### 6.3 What will break, and why

| Symptom | Cause | Fix |
| --- | --- | --- |
| `ImagePullBackOff` | Node lacks ECR read, or the image is amd64 on arm64 | Check the node role; rebuild with `--platform linux/arm64` |
| `exec format error` | Wrong architecture | Same |
| `CrashLoopBackOff`, `PoolTimedOut` | No database reachable. There is no Postgres in the cluster | Apply the reseed path or deploy Postgres as you did locally |
| Pods `Pending` | Node group too small | `kubectl describe pod` shows `Insufficient cpu` |
| `readiness` never true | The API cannot reach shipment | `kubectl exec` from the API pod to the shipment port |

**The database is the honest gap.** Locally, Postgres and NATS ran as pods. On EKS you either deploy them the same way (fine for a lab, wrong for production) or use RDS and Amazon MQ. `modules/data` does not exist yet — that is the next infrastructure piece.

---

## 7. Verify it actually works

Same checks as local, because they test the same contract:

```bash
kubectl -n aegis-dev port-forward svc/aegis-api 8080:8080
curl -s localhost:8080/healthz          # 200
curl -s localhost:8080/readyz           # 200 only if the database is reachable
curl -s localhost:8080/metrics | head   # aegis_api_* series
```

Then one authenticated request, exactly as in `docs/HOW_TO_TEST.md`. If it returns 201, the same code that worked on your laptop works on managed Kubernetes — which is the entire point of the exercise.

---

## 8. Operating it

### 8.1 Logs and events

```bash
kubectl logs -f deploy/aegis-api -n aegis-dev
kubectl describe pod <name> -n aegis-dev    # the Events section at the bottom is where the answer is
kubectl get events -n aegis-dev --sort-by=.lastTimestamp | tail -20
```

On EKS specifically, control-plane logs go to CloudWatch under `/aws/eks/<cluster>/cluster`. The module sets 7-day retention because EKS otherwise keeps them forever and bills for it.

### 8.2 Scaling

```bash
kubectl scale deploy/aegis-api --replicas=3 -n aegis-dev
kubectl get hpa -A     # there are none yet; see AEGIS-065
```

There is no HPA because nothing has been load-tested. Adding one before measuring is how you get a replica count nobody can justify.

### 8.3 A rolling update, and what to watch

```bash
kubectl set image deploy/aegis-api api=<registry>/aegis-api@sha256:<new> -n aegis-dev
kubectl rollout status deploy/aegis-api -n aegis-dev
kubectl rollout undo deploy/aegis-api -n aegis-dev   # if it goes wrong
```

Because of the PDB and the 35s grace period, a drain or rollout keeps one replica serving. Without them you would see a burst of 502s during every deploy — that is the difference those two settings make.

---

## 9. From lab to production — what to change

Ordered by risk, not by effort.

| Change | Why |
| --- | --- |
| **Two or more AZs** | One AZ means an AZ failure is total. Pass `availability_zones = ["a","b"]`; the modules now accept it |
| **Private endpoint only** | Set `endpoint_public_access = false` and reach the API through a bastion or SSM. Removes the internet from the control plane entirely |
| **Narrow the deployer user** | `PowerUserAccess` is too broad. Move to per-service roles and CI with OIDC federation, so no long-lived key exists |
| **RDS instead of an in-cluster database** | Managed backups, failover, patching. `modules/data` is the missing piece |
| **IRSA for every workload** | No pod should have node-level AWS permissions |
| **Control-plane logging to a SIEM** | 7-day retention is a lab number |
| **Cluster autoscaler or Karpenter** | Deferred by D-107; needs a real workload to justify |
| **Signed images** | `cosign` is uninstalled, so admission cannot verify provenance |

Each of these is a change you can make deliberately. None of them is something to bolt on the night before a demo.

---

## 10. Destroying it — do this the same day

```bash
# [not run]
# 1. Workloads first, so their ELBs are deleted with them
kubectl delete -k aegis-gitops/overlays/dev

# 2. Then the infrastructure
cd aegis-infrastructure/envs/lab
tofu destroy

# 3. Confirm nothing survived
aws ec2 describe-instances --filters Name=tag:project,Values=aegis --query 'Reservations[].Instances[].InstanceId'
aws eks list-clusters --region "$REGION"
```

Then check the **Billing console**, not the API. The usual survivor is a NAT gateway or a load balancer, neither of which appears in a VPC console by default.

The `tofu output teardown_order` prints this list so you are not reading a document while a meter runs.

---

## 11. What this project still cannot claim

Written plainly because it will be asked:

- **No ingress.** Reachable only by `port-forward`. ADR-0006 is unaccepted.
- **No RDS.** The database runs as a pod if at all.
- **No TLS anywhere.**
- **No load test, no failure experiment.** Performance and recovery are unmeasured.
- **Images are unsigned.**
- **Secrets are Kubernetes Secrets**, not Secrets Manager or External Secrets.
- **One AZ, one cluster, three namespaces** — soft isolation, not tenancy.

A deployment that works proves the Terraform, the manifests and the pipeline are broadly correct. It does not prove the system is production-ready, and the case study has to say so.
