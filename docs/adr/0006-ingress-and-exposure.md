# ADR-0006 — Ingress and service exposure

- **Status:** Accepted — **2026-12-01**, AWS Load Balancer Controller with EKS Pod Identity
- **Date:** 2026-11-24 (proposed) · 2026-12-01 (decided)
- **Deciders:** owner, batch decision recorded in `coordination/APPROVALS.md`
- **Requirements:** R-018, R-009
- **Related:** Q-06, `docs/architecture/CLOUD_EKS.md` §5

> **Decision history.** This ADR was deliberately left undecided for a week because the
> candidates had not been compared. On 2026-12-01 the owner chose option `2B`:
> reach the API through an ALB, rather than continuing with `port-forward` only.
> The comparison below is the evidence for that choice.

## Context

R-018 removes a custom domain and rules out claiming that public TLS on an AWS-owned hostname is free. The lab still needs a way to reach the API, and one of the exercises is to compare exposure models.

Two facts shape this:

- Port forwarding through an authenticated path is sufficient for every experiment in the four-day milestone.
- Adding an ingress controller early creates a default that is hard to remove and a second controller later means two reconcilers for one concern.

## Decision

**The AWS Load Balancer Controller, provisioned by Ingress, with EKS Pod Identity for its
credentials.** One ALB in front of the API. No gateway, no second controller.

### The comparison that decided it

Evaluated against what this project actually needs: one externally reachable HTTP endpoint,
AWS-native, cheap, and teachable.

| | **AWS Load Balancer Controller (ALB)** | **Gateway API via Cilium** | **NGINX Ingress Controller** |
| --- | --- | --- | --- |
| **Cost** | ~$0.023/hr per ALB (~$0.55/day) + LCU. The one real recurring cost of the three | **$0** for the proxy; the LB underneath (if any) costs the same as ALB | **$0** for the controller; needs a `LoadBalancer` Service, which on EKS still provisions an NLB at ~$0.55/day |
| **AWS integration** | Native. Security groups, WAF, ACM certificates, target groups are first-class | Cilium sees only L2/L3; AWS specifics need extra annotation support that is still maturing | None natively. Annotations are nginx's own; AWS features need bolt-ons |
| **TLS** | ACM certificate attached by ARN, no secret to manage | Certificate secrets in Kubernetes; cert-manager needed for automation | Same as Cilium — secrets and cert-manager |
| **WAF** | One annotation (`wafv2-acl-arn`). This is the single strongest argument for ALB | Not available without putting another proxy in front | Not available |
| **Operational overhead** | Controller pod + IAM role + Pod Identity. No config files to tune | Cilium already runs in this cluster, so the marginal pod cost is near zero — **but** this repository runs flannel in the lab, so choosing it would require replacing the CNI | Dedicated controller pod; nginx config knowledge that transfers to no other AWS service |
| **Learning value** | Highest for an AWS-focused portfolio: target groups, health checks, security groups, ACM, LCU billing are the vocabulary of EKS in production | Highest for Kubernetes-native portability | Highest for generic HTTP routing |
| **Teaches an AWS-specific cost model** | Yes — LCU billing is a real thing candidates get asked about | No | No |

### Why ALB won

1. **It is the answer a hiring manager expects for EKS.** The other two are correct in
   other contexts; ALB is what AWS shops actually run, and the vocabulary is reused
   everywhere.
2. **WAF in one annotation.** Neither alternative gives a managed WAF without another
   component. That is directly relevant to R-012.
3. **Pod Identity makes the credential story the lesson**, not a distraction. IRSA is
   legacy now; Pod Identity is the current recommendation and is what a 2026 deployment
   should demonstrate.

### Why not the alternatives

- **Cilium Gateway API** would be technically elegant and cheaper per month, but this
  repository's lab cluster runs **flannel**, so it would require replacing the CNI before
  the ingress work could start. That is a much larger change than the one being approved,
  and it conflates two decisions.
- **NGINX** costs the same as ALB once you pay for the NLB underneath it, teaches nothing
  AWS-specific, and loses the WAF path entirely.

### What this commits the project to

- An ALB exists for as long as the cluster does. It is the **second-largest recurring cost
  after the EKS control plane**, and it must be destroyed with the cluster or it survives
  and bills.
- The ALB target type is `ip`, not `instance`, because the VPC CNI gives pods their own
  addresses. `instance` mode would route through node ports and bypass the pod's own
  security context.
- Certificate management uses ACM, which requires a certificate to exist in the region
  before the Ingress can reference it. Without a domain (R-018) the practical path is a
  self-signed certificate imported into ACM, with a documented trust step — exactly the
  evidence this ADR originally demanded.

## Alternatives considered

| Option | Why not now |
| --- | --- |
| Install nginx-ingress immediately | it would become the de facto default for every later decision, and would add a component to debug on day 1 |
| Install both a gateway and an ingress controller | two controllers writing the same exposure field — the anti-pattern this project forbids |
| Expose through a service mesh gateway | a mesh is deferred (D-107) and would conflate two labs |
| Port-forward only (the previous default) | kept as the zero-cost fallback: `enable_load_balancer_controller = false` disables the whole path, so a deployment that cannot afford the ALB still works |

## Consequences

**Positive**

- A real public endpoint exists, so the ingress lesson is a running system rather than a
  design review. The case study can show a request arriving over the internet.
- Pod Identity is demonstrated on a real workload, not described.

**Negative**

- Approximately **$0.55/day**, which against a $15 ceiling over three days is **11% of
  the whole budget** for one component.
- An ALB left behind after `tofu destroy` keeps billing. The teardown output names it;
  the owner must check the Billing console, not just the VPC console.
- The lab still has no domain, so TLS is self-signed and every client must trust it
  explicitly. Public CA certificates are impossible without owning a name (R-018).

## What this does not decide

Rate limiting at the edge, WebSocket support, multi-cluster ingress, or a custom domain.

## Validation

When the decision is finally made, exactly one load balancer or gateway instance exists after a full apply, and a `tofu destroy` plus a GitOps prune removes it with no orphan.

**Not yet validated.** The comparison above rests on published prices and documented
behaviour, not on an ALB this project has provisioned. Until one exists and is destroyed
cleanly, this ADR records a decision, not a demonstrated outcome.

## Revisit trigger

- A lab genuinely needs an externally reachable endpoint.
- The cloud lab requires a TLS demonstration.
- A candidate's cost model changes materially.
