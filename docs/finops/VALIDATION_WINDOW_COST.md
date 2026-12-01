# AWS validation window — cost table

**Status:** `Draft`, awaiting owner sign-off. 2026-12-01.
**Ceiling:** **$15.00 USD** over **2–3 days**, approved in `coordination/APPROVALS.md`.
**Prices:** published AWS on-demand rates, accessed 2026-12-01, `ap-southeast-2` (Sydney).
These are estimates, not a quote — AWS prices change and LCU usage is workload-dependent.

---

## Hourly and daily breakdown

Single AZ, Graviton nodes, ALB ingress, **no database**.

| Component | Rate | Per hour | Per day | Per 2 days |
| --- | --- | --- | --- | --- |
| **EKS control plane** | $0.10/hr flat | $0.10 | **$2.40** | **$4.80** |
| **2 × `t4g.small` nodes (Spot)** | ~$0.0104/hr each | $0.021 | **$0.50** | **$1.00** |
| **NAT gateway** | $0.048/hr | $0.048 | **$1.15** | **$2.30** |
| **Public IPv4 on the NAT EIP** | $0.005/hr | $0.005 | **$0.12** | **$0.24** |
| **ALB** | $0.0225/hr + LCU | ~$0.026 | **$0.55** | **$1.10** |
| **EBS for nodes** (2 × 20 GiB gp3) | $0.08/GiB-mo | ~$0.004 | **$0.11** | **$0.22** |
| **ECR storage** (2 images, ~128 MB) | $0.10/GiB-mo | <$0.001 | **$0.01** | **$0.02** |
| **KMS key** | $1.00/mo | ~$0.001 | **$0.03** | **$0.06** |
| **CloudWatch logs** (7-day retention) | $0.50/GiB | ~$0.001 | **$0.02** | **$0.04** |
| **RDS / database** | **not provisioned** | $0 | **$0.00** | **$0.00** |
| **Subtotal, hourly-y fixed** | | **~$0.202/hr** | **~$4.88** | **~$9.76** |
| **NAT data processed** (one-off) | $0.048/GB + cross-AZ | — | — | **~$0.03** |
| | | | | |
| **Total** | | | | **~$9.79** |

### NAT data processing — measured, not assumed

An earlier draft of this table was costed against a **150 GB** image-pull
assumption, which put the two-day total at **$17.71 — 118% of the ceiling**. That
figure was a guess and it was wrong by a factor of about 1200.

The images are **57.1 MB** (`aegis-api`) and **70.5 MB** (`aegis-shipment`),
measured with `docker images`. A first deployment pulls each onto each of two
nodes: four pulls, **0.50 GB** through the NAT gateway, about **$0.03**. A pod
restart is served from the node's local image cache and does not traverse NAT
again; only node replacement does.

So the data line is negligible **provided nothing else egresses**. It becomes
the dominant line the moment someone streams logs out of the cluster, pulls a
large third-party image, or leaves a chatty client against the API. The limit
worth stating: **a two-day window stays inside $15.00 only while NAT data
stays under ~98 GB**, which is 200× the realistic image traffic and therefore
not a constraint in itself.

## What that means against the ceiling

| Scenario | Cost | vs $15 ceiling |
| --- | --- | --- |
| **2 days, tidied up** | **~$9.97** | **66% — safe** |
| 2 days, ALB left behind | ~$10.52 | 70% |
| 2 days, nodes on-demand not Spot | ~$10.57 | 70% |
| 2 days, ALB + NAT/EIP left behind | ~$11.79 | 79% |
| **3 days, tidied up** | **~$14.94** | **100% — at the ceiling** |
| 3 days, ALB left behind | ~$15.49 | **103% — breached** |
| 4 days | ~$19.91 | **133% — breached** |
| 1 week | ~$34.82 | 232% |
| 1 month | ~$149.13 | 994% |

**Plan 2 days, not 3.** A tidy 3-day window is already $14.94 against a $15.00
ceiling — 99.6% of it, with 6 cents of margin. Any single oversight breaches it.
At 2 days even leaving the ALB, the NAT gateway *and* its EIP running to the end
costs $11.79, which stays inside. The shorter window is the control, not the
hope of executing perfectly.

## The three things that would break the estimate

1. **A second ALB.** A `Service type=LoadBalancer` in addition to the Ingress creates one,
   and each is ~$0.55/day. Two is a 6% overrun on a 2-day window, and 12% on a 3-day one.
2. **NAT data processing while something else egresses.** Image pulls are 0.50 GB, which
   is $0.03. The line is negligible until logs or a large third-party image leave the
   cluster through the same gateway; the ceiling holds while that stays under ~98 GB.
3. **Spot interruption and replacement.** Replaced nodes re-pull images, but a t4g.small
   cluster replacing a node a few times is still under a gigabyte of NAT data.
4. **A forgotten NAT EIP.** It bills ~$0.005/hr (~$0.12/day) on its own, separately from
   the gateway, and the old table omitted it entirely.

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
