# Current state

**As of:** 2026-12-03. **Phase:** G2 in progress; G3 exercised against a real
account. The lab is **deployed and running** in `ap-southeast-2`, and the three
architectural findings from the review are fixed and measured.

**Publication, 2026-12-03 (AEGIS-101).** All five `zenops-labs` repositories are
**PUBLIC**, approved in `coordination/APPROVALS.md`. Before the flip, the workstation IP
was removed from `aegis-project` history (`main` `8fa0361` to `2deaa5e`) and the
`Co-Authored-By` trailers were removed from the six `aegis-gitops` PR #1 commits (merged as
`1b09886`). GitHub may still cache the pre-rewrite commits. Local work that is **not** on
GitHub, from a parallel 2025-11-24/25 line kept in `.delta/clones/`, is recorded in
`coordination/HANDOFF.md` and archived; it is not published.

**Status after the 2026-12-03 teardown:** the `lab-aegis` EKS cluster, its Spot node
group, the ALB and its target group, the NAT gateway, the Elastic IP, the worker
instances and the VPC with its subnets are **destroyed**. Live checks in
`ap-southeast-2` after the run: zero EKS clusters, zero load balancers, zero target
groups, zero instances tagged for `lab-aegis`, zero NAT gateways, zero Elastic IPs.

**Completed in a second run.** The first `tofu destroy` exited 1 because six ECR
repositories still held images. The owner decided to delete them, so the script now
empties every repository in the stack's state before the destroy. The second run
exited 0: `Destroy complete! Resources: 7 destroyed`. The six ECR repositories are gone,
and the `envs/lab` state is empty. The KMS key `lab-aegis at-rest encryption` is
**pending deletion**, with the deletion date set by its 7-day window. The control-plane
log group `/aws/eks/lab-aegis/cluster` is retained by design and bills pennies, not
hourly.

The local kubeconfig has no `lab-aegis` contexts left.

**Teardown script fixes**, in `aegis-gitops` PR #1 (`docs/screenshot-index`, `1ae84f5`
and `107a6af`): the ALB check previously hid AWS errors, so one failed call read as zero
load balancers. The first run hit this, and the destroy waited about 18 minutes on
subnets that the live ALB still held. The ALB check now fails closed. The script also
removes orphaned target groups and prunes the kubeconfig after a clean destroy. A VPC
delete also stalled on two controller-created security groups that the controller had
not removed. Both were tagged `lab-aegis` and were deleted by hand.

**Screenshots.** The set is in `aegis-gitops` `docs/screenshots/` on PR #1, with the
index in `docs/SCREENSHOT_INDEX.md` and the checklist in `docs/REDACTION_CHECKLIST.md`.
Three planned images were skipped in favour of immediate teardown: `05b-target-group-
healthy.png`, `31-outbox-row-count.png` and `32-teardown-summary.png`.

**Git history.** The raw VPC ID first appears in `698a44d` and the cluster security
group ID in `729154e`, both on `origin/main`. Squashing PR #1 does not remove them.
Every commit on `origin/main` carries the operator's commit email in its metadata. A
rewrite would need explicit owner approval, and this repository's rules do not permit it
without that.

**Still open:** whether to run `seed-env.sh aegis-prod-sim`, which wipes the shared
database (AEGIS-074). Git history stays as it is, by owner decision: the VPC and SG IDs
and the commit email are accepted, and nothing on `origin/main` is rewritten.
**Derived from:** `coordination/tasks.yaml`. If they disagree, the registry wins and this file is stale.

## One-paragraph summary

Five private repositories exist under `zenops-labs`. Repository tooling is Go
(D-109), the two services are Rust, and the lab runs on a real EKS cluster
(`lab-aegis`) with three Graviton Spot nodes in one managed node group. Four Argo
CD Applications are `Synced` and `Healthy`. Ingress is an ALB serving `dev` on
`8080`, and the end-to-end path — create, idempotent replay, two legal
transitions, one illegal transition, event timeline — passes 8 of 8 through that
ALB. NetworkPolicy is now **enforced** by the VPC CNI add-on rather than merely
written down, and a packet test proves cross-namespace traffic is denied while
the shared data plane still answers. IMDSv2 is required by a launch template and
read back from every instance. Two things were found by doing this, both
documented: an ALB ingress rule that had never been needed because nothing was
enforced, and a node security group exported by `modules/network` that has no
ingress rules and makes a node group unjoinable if attached.

## Done

| Item | Evidence |
| --- | --- |
| Requirements R-001–R-020, D-001–D-008, eight ADRs, threat model, SLO spec, cost model, teardown plan, curriculum, task registry | `docs/`, `coordination/` |
| Five private repositories created and pushed | `gh repo list zenops-labs` |
| Ruby validator replaced by a Go tool with its own tests (D-109) | `tools/validate/`, commit `177c3a4`, CI run `45421188501` success |
| EKS cluster `lab-aegis`, three nodes Ready, one managed group | `kubectl get nodes`; `aws eks describe-nodegroup` |
| Digest-pinned arm64 images per environment | `docs/IMAGE_DIGESTS.md`, ECR image tags |
| ALB ingress with `target-type: ip` and a fixed `group.name` | `platform/ingress/`, live Ingress |
| In-cluster PostgreSQL 16 and NATS, seeded per environment | `platform/data/`, `scripts/seed-env.sh` |
| Argo CD reconciles four Applications to `Synced`/`Healthy` | `kubectl -n argocd get applications` |
| NetworkPolicy enforcement on, ALB admitted, packet test green | D-113, `tools/verify-network-policy.sh`, AEGIS-072 |
| IMDSv2 required, hop limit 1, cluster SG only | `aws ec2 describe-instances` on all three nodes, AEGIS-073 |
| `prod-sim` deleter identified as this workstation's own `kubectl` under the admin role, not an external actor; synced | audit-log query, AEGIS-074. Seed from an earlier session; not re-run, because it wipes the shared database |
| End-to-end path through the ALB, 8 of 8 steps | `scripts/smoke-test.sh aegis-dev` |
| Showcase and deployment docs updated to the measured state | `aegis-gitops` commit `7d4fa20` on `origin/main` |

## Not done, deliberately

- **`staging` and `prod-sim` cannot authenticate.** Both hold an RSA public key
  whose private half was not retained, so no token can be minted for them. Only
  `dev` was re-keyed. Recorded in `aegis-gitops/docs/DEPLOYMENT_EKS.md` §11.
- **No teardown yet.** Screenshots come first; `tofu destroy` is a separate,
  explicit step and is **not** approved as part of this work.
- **No image is signed.** `cosign` is not installed; signing remains `Deferred`
  and is stated as not implemented.
- **`aegis-api` validates less than the domain does.** The API accepts any
  non-empty origin/destination up to 64 characters; the domain requires 1–8
  characters of `A-Z`/`0-9` and a 4–64 character `reference`. A request can pass
  the API and fail at the domain with a generic `400` that names no field.
  AEGIS-076.
- **`modules/network` exports a node security group with no ingress rules.**
  Not fixed in the same change as the launch template, because a failure caused
  by two edits cannot be attributed to either. AEGIS-077.
- **`tools/verify-overlays.rb` and `tools/sum-cpu-requests.py` remain** and
  violate D-109. The Ruby script is the only checker for the overlay policy
  rules, so it cannot be deleted without a replacement. AEGIS-021.
- **No `metrics-server`**, so there is no resource-usage measurement on this
  cluster.
- **The Argo CD Helm release is `failed`** (revision 8) and the running pods do
  not carry the requests and limits in `argocd/bootstrap/values.yaml`.
- **No workflow has executed in `aegis-api` or `aegis-shipment`**: there is no
  runner, so those CI files remain `Implemented`, not `Tested`.
- No collaborator invited, no visibility change: both need approval and
  usernames (Q-05).
- **Q-01 GitHub Free cannot enforce branch protection** (403, verified).

## Key findings a next agent must not lose

1. **A NetworkPolicy that nothing enforces is documentation.** This cluster had
   `default-deny-all` in every environment namespace and the VPC CNI ran with
   `--enable-network-policy=false`. `dev -> staging:50051` stayed reachable the
   whole time. The only accepted proof is a packet.
2. **Enforcement is a dataplane property, so it belongs in IaC.** It is set on
   the `vpc-cni` add-on with `resolve_conflicts_on_create = OVERWRITE`; `PRESERVE`
   would report the add-on active while keeping the self-managed spec.
3. **Turning enforcement on breaks every path that lacks an allow, and the
   symptom points elsewhere.** The ALB had no ingress allow; without
   `40-allow-alb-ingress.yaml` the targets go unhealthy and it reads as a load
   balancer fault. The `api -> shipment` rule needs its `ipBlock` because the CNI
   evaluates egress before service DNAT.
4. **A launch template that names a security group can make a node group
   unjoinable.** `lab-aegis-nodes` has no ingress rules, and the private API
   endpoint only admits the EKS-managed cluster group. Omitting the field is the
   fix; attaching an empty group "as well" does not help.
5. **The emulator is an API-acceptance layer, not a cluster** (D-102). Accepted
   calls are not a running workload.
6. **GitHub Free cannot enforce review on private repositories** (Q-01).
7. **Tooling language is Go, services are Rust (D-109).** macOS system Ruby
   2.6.10 is end-of-life and hid a real YAML bug; the Go tool decodes strictly
   and caught it.
8. **A keypair is only useful if both halves are kept.** `dev` looked healthy on
   `/healthz` while no authenticated request could succeed, because only the
   public half was ever stored.

## Next concrete action

1. **Take the screenshots.** `aegis-gitops/docs/DEPLOYMENT_EKS.md` §10.1 lists
   the six commands and §10 quotes the measured output. The ALB hostname is
   discovered from the Ingress, not typed.
2. **Then teardown**, in the order in `docs/finops/TEARDOWN_PLAN.md` and
   `aegis-gitops/docs/DEPLOYMENT_EKS.md` §9. Teardown is approved only after the
   screenshots exist.
3. **Record the final spend** from Cost Explorer once it catches up (it lags 24
   hours). Twenty-two hours of the window measured ~USD 4.55 against the USD 15.00
   ceiling on 2026-12-02.

Deferred and awaiting the owner, not blocking:

- Q-01 — GitHub plan: stay Free with advisory controls, or pay for Team.
- Q-05 — reviewer usernames, needed to invite collaborators.
- AEGIS-110 — accept or amend ADR-0002 and ADR-0004.

See `coordination/HANDOFF.md` for the exact prompts.
