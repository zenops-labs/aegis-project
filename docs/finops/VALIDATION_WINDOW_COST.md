# AWS validation window — cost table

**Status:** `Draft`, awaiting owner sign-off. 2026-12-01.
**Ceiling:** **$15.00 USD** over **2–3 days**, approved in `coordination/APPROVALS.md`.
**Prices:** published AWS on-demand rates, accessed 2026-12-01, `ap-southeast-2` (Sydney).
These are estimates, not a quote — AWS prices change and LCU usage is workload-dependent.

---

## Hourly and daily breakdown

Single AZ, Graviton nodes, ALB ingress, **no database**.

| Component | Rate | Per hour | Per day | Per 3 days |
| --- | --- | --- | --- | --- |
| **EKS control plane** | $0.10/hr flat | $0.10 | **$2.40** | **$7.20** |
| **2 × `t4g.small` nodes (Spot)** | ~$0.0104/hr each | $0.021 | **$0.50** | **$1.50** |
| **NAT gateway** | $0.048/hr + data | ~$0.045 | **$1.08** | **$3.24** |
| **ALB** | $0.0225/hr + LCU | ~$0.026 | **$0.55** | **$1.65** |
| **EBS for nodes** (2 × 20 GiB gp3) | $0.08/GiB-mo | ~$0.004 | **$0.11** | **$0.33** |
| **ECR storage** (2 images, ~150 MB) | $0.10/GiB-mo | <$0.001 | **$0.01** | **$0.03** |
| **KMS key** | $1.00/mo | ~$0.001 | **$0.03** | **$0.10** |
| **CloudWatch logs** (7-day retention) | $0.50/GiB | ~$0.001 | **$0.02** | **$0.06** |
| **RDS / database** | **not provisioned** | $0 | **$0.00** | **$0.00** |
| | | | | |
| **Total** | | **~$0.197/hr** | **~$4.70/day** | **~$14.11** |

## What that means against the ceiling

| Scenario | Cost | vs $15 ceiling |
| --- | --- | --- |
| 2 days, tidied up | ~$9.40 | 63% — safe |
| **3 days, tidied up** | **~$14.11** | **94% — inside, but barely** |
| 3 days, ALB forgotten | ~$14.66 | 98% — still inside |
| 4 days | ~$18.82 | **125% — ceiling breached** |
| 1 week | ~$32.90 | 219% |
| 1 month | ~$141 | 940% |

**The margin on a 3-day window is about $0.89.** That is thin enough that a slow first
debug session, a second ALB created by a mistyped annotation, or a NAT gateway left after
a partial destroy would breach it.

## The three things that would break the estimate

1. **A second ALB.** A `Service type=LoadBalancer` in addition to the Ingress creates one,
   and each is ~$0.55/day. Two is a 12% overrun on its own.
2. **NAT data processing.** The $3.24 assumes modest image pulls. Every node pulling the
   two images adds negligible volume, but a `docker pull` loop would not.
3. **Spot interruption and replacement.** Replaced nodes re-pull images through NAT.

## On-demand instead of Spot

Spot is ~70% cheaper for `t4g.small`. If Spot capacity is unavailable and nodes fall back
to on-demand (~$0.0168/hr each), nodes go from $0.50/day to ~$0.81/day — **+$0.93 over
three days**, which alone takes the total to ~$15.04 and breaches the ceiling.

**Recommendation:** if any component is uncertain, plan for **2 days, not 3**.

## What is NOT in this table

- Data transfer out to the internet beyond the ALB's included LCU allowance.
- CloudWatch metrics beyond the free tier.
- Any resource created outside this repository (a console experiment, a stray instance).
- AWS Support plan, if one is activated on the account.

## Teardown is the control

A budget **alerts**; it does not stop spend. In order:

```
kubectl delete -k aegis-gitops/overlays/dev        # deletes the ALB via the controller
cd aegis-infrastructure/envs/lab && tofu destroy   # nodes, control plane, VPC, NAT
```

Then check the **Billing console**, not the VPC console. The usual survivor is the NAT
gateway or an ALB whose Ingress was deleted after the Terraform state was destroyed.
