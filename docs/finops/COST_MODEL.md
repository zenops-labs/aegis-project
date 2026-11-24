# Cost model

**Status:** Structure complete, **prices mostly unverified**. Only the EKS control-plane price is sourced. Do not present any total from this document as an approved cost or a quote.
**Decision:** D-006 — the spend ceiling stays unset until a verified itemised estimate exists.

## 1. Why a cost model and not a budget guess

An earlier note proposed $25–40. That number has no source, so it is a planning placeholder, not a cost. The lab must be able to answer three questions before it spends a cent:

1. What does one hour of the lab cost, itemised?
2. What does the worst realistic case cost (everything up, nothing torn down for the whole window)?
3. What does one successful request cost, so that efficiency has a unit?

## 2. Verified prices

| Line item | Price | Source | Verified |
| --- | --- | --- | --- |
| EKS cluster, standard support | **$0.10 per cluster per hour** | https://aws.amazon.com/eks/pricing/ | 2026-11-24 |
| EKS cluster, extended support | $0.60 per cluster per hour | same | 2026-11-24 |
| AWS Emulator | **$0.00** — no additional fee, no AWS account required | AWS What's New, 2026-11-11 | 2026-11-24 |
| Everything else | **unverified** | — | — |

## 3. Cost structure to fill

Each row must be filled from the official pricing page for the **chosen region** on the **day of the estimate**, with the URL and access date recorded. An empty cell is honest; a guessed cell is not.

### 3.1 Cluster

| Item | Quantity | Unit price | Hours | Subtotal | Source |
| --- | --- | --- | --- | --- | --- |
| EKS control plane | 1 cluster | $0.10/h | 8 | **$0.80** | verified |
| Managed node group, instance type TBD | 2 nodes × 1 type | TBD | 8 | TBD | not quoted |
| EBS root volumes | 2 × size TBD | TBD/GB-month | 8 | TBD | not quoted |
| EBS data volume (PVC) | size TBD | TBD/GB-month | 8 | TBD | not quoted |
| NAT gateway | 1 | TBD/h | 8 | TBD | not quoted |
| NAT data processing | GB | TBD/GB | TBD | TBD | not quoted |
| Public IPv4 | count | TBD/h | 8 | TBD | not quoted |
| VPC interface endpoints | count × AZ | TBD/h | 8 | TBD | not quoted |
| Load balancer (if used) | 1 | TBD/h + LCU | 8 | TBD | not quoted |
| ECR storage | GB-month | TBD | — | TBD | not quoted |
| CloudWatch logs ingest | GB | TBD/GB | — | TBD | not quoted |
| KMS key + requests | 1 | TBD | — | TBD | not quoted |

### 3.2 Data

| Item | Quantity | Unit price | Hours | Subtotal | Source |
| --- | --- | --- | --- | --- | --- |
| RDS PostgreSQL instance, class TBD | 1, single-AZ | TBD/h | 8 | TBD | not quoted |
| RDS storage | size TBD | TBD/GB-month | 8 | TBD | not quoted |
| RDS automated backup | size TBD | TBD/GB-month | — | TBD | not quoted |
| Snapshot retained after destroy | size TBD | TBD/GB-month | 720 | TBD | not quoted |
| Secrets Manager secret | 1 | TBD/secret/month | — | TBD | not quoted |

A retained snapshot is the most common "we destroyed everything but still pay" line. It must be an explicit decision.

### 3.3 Data transfer

| Item | Quantity | Unit price | Subtotal |
| --- | --- | --- | --- |
| Egress to the internet | GB | TBD | TBD |
| Cross-AZ traffic | GB | TBD | TBD |
| Registry pulls | GB | TBD | TBD |

### 3.4 Free-tier and credit assumptions

- AWS Free Tier eligibility, credit balance, credit expiry and whether a credit covers a given service are **unverified**. Credits are not a hard cap and are not funds.
- Never present a figure that assumes the lab is free because of credits.
- A budget alert is not a hard limit; it notifies after the spend.

## 4. Worked pattern — cost per successful request

```
cost_per_hour      = sum of all hourly lines above
requests_per_hour  = rps × 3600              (measured, not assumed)
success_rate       = good / total            (measured)
cost_per_1k_ok     = cost_per_hour ÷ (requests_per_hour × success_rate) × 1000
```

For the local lab this is a methodology exercise. For Layer 3 it becomes a real number and belongs next to the p95 latency on the same dashboard, because "cheap and slow" and "fast and expensive" are both failures.

## 5. Scenario table (to be completed at G3)

| Scenario | Uptime | Notes |
| --- | --- | --- |
| Ideal | 8 h, torn down the same day | the plan |
| Pessimistic | 24 h, forgotten overnight | +16 cluster h, +16 node h, +16 RDS h, NAT, EBS |
| Worst realistic | 7 days, forgotten for a week | the case that must be affordable, or the lab must not start |
| Leaked | 30 days, one orphaned volume + snapshot | the reason for the residual scan |

Add a **20% buffer** to the pessimistic case and state that the buffer is arbitrary.

## 6. Verification checklist before any apply (G3)

- [ ] Region chosen and recorded.
- [ ] Every TBD replaced with a price from the official page for that region, with URL and date.
- [ ] Instance classes and storage sizes chosen, not ranges.
- [ ] EKS Kubernetes version inside standard support (avoid the 6× extended-support price).
- [ ] Free-tier and credit eligibility checked against the actual account.
- [ ] Pessimistic scenario computed, including a forgotten cluster.
- [ ] Teardown plan approved **before** provisioning (`docs/finops/TEARDOWN_PLAN.md`).
- [ ] Spend ceiling and total lab cap approved by the user (Q-04).
- [ ] Budget alert configured (advisory) and understood as advisory.
- [ ] Tagging enforced so a residual scan can find everything.

## 7. What must never appear in this repository

Account identifiers, credit balances, invoice PDFs, screenshots of the billing console with account numbers, or anything that identifies the payer. Publish ratios and percentages instead.
