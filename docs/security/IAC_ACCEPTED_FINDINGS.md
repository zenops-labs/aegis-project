# Accepted security findings

**Status:** `Confirmed` 2026-12-01. Reviewed after `trivy config --severity HIGH,CRITICAL` over `aegis-infrastructure`.
**Rule:** a finding is either fixed or recorded here with a reason. A finding that is neither is an unreviewed risk, and this file exists so that none is.

---

## Fixed

| ID | Finding | Fix |
| --- | --- | --- |
| AWS-0164 | Public subnets auto-assign public IPv4 | `map_public_ip_on_launch = false`. The comment justifying `true` described instances that this design does not place in public subnets; every node and the database are private. |

## Accepted, with reasons

### AWS-0040 — EKS public endpoint enabled (CRITICAL)

**Finding:** the cluster endpoint allows public access.

**Why it is accepted:** the operator is on a laptop outside the VPC, and this is a lab. Reaching the API without public access needs a bastion, an SSM session or a VPN — all of which cost more effort than the lab justifies.

**What constrains the risk:**
- `endpoint_public_access` defaults to `true` **only for this lab root**. The module variable exists precisely so a production stack sets it false.
- `public_access_cidrs` is **required** when public access is on, and the variable **rejects `0.0.0.0/0`** with a validation error. trivy cannot evaluate that conditional and reports the worst case.
- The endpoint still authenticates through IAM. Public reachability is not public authorisation.

**What would change the decision:** any deployment where the cluster reaches real data. Then `endpoint_public_access = false` plus SSM session manager.

### AWS-0041 — open CIDR on the public endpoint (CRITICAL) — **was a real defect, now fixed**

**First triage was wrong.** I recorded this as a false positive because the variable validation rejects a literal `0.0.0.0/0`. That check was insufficient: `modules/cluster` collapsed `public_access_cidrs` to `[]` whenever public access was off, and **an empty list means EKS stores `0.0.0.0/0`**. The live exposure was therefore wider than the tfvars implied, and a future flip of the boolean would have opened the control plane with no reviewable diff.

Fixed three ways:
1. The module passes the real CIDR list through instead of collapsing it.
2. A CIDR-parse validation rejects any range whose network address is `0.0.0.0`, which catches `/0` written another way — the literal string comparison did not.
3. `endpoint_public_access = true` with an empty list is now rejected outright, with a message naming the consequence.

Verified: all three bad inputs are rejected by `tofu plan`; a valid `/32` plans with zero configuration errors.

The remaining AWS-0041 finding is trivy reading the default config, where public access is on by design for the lab.

### AWS-0104 — node security group egress to 0.0.0.0/0 (CRITICAL)

**Finding:** the node security group permits unrestricted egress.

**Why it is accepted:** EKS nodes must reach several AWS APIs whose addresses are not known in advance — ECR (per-region and per-layer), STS, the EKS control plane, and the telemetry endpoint. Enumerating them means maintaining a list that breaks when AWS adds an endpoint, and a broken node that cannot pull an image is worse than a node that can reach more destinations.

**What constrains the risk:** egress only. The node group has **no ingress** rule from anywhere; the database group accepts 5432 only from the node group, by reference rather than by CIDR.

**What would narrow it:** a VPC endpoint for ECR, STS and S3, after which egress can be limited to the VPC CIDR. That is a real improvement and a real cost (three interface endpoints bill hourly). Recorded as a follow-up, not silently ignored.

---

## How to re-check

```bash
trivy config --severity HIGH,CRITICAL aegis-infrastructure
```

Expected after this review: three findings, all listed above. **A new finding means something changed and should be triaged, not assumed to be in this list.**
