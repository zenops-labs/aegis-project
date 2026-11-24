# Local stack design

**Status:** Draft LLD, `Proposed`. No command in this file has been executed on this machine except where marked Verified.
**Parent:** `docs/ARCHITECTURE.md`. **Decisions:** D-103, D-104, D-101.

## 1. Why local first

Everything in Layers 1 and 2 must be learnable with no AWS account. Local work also produces the fastest feedback loop for the four-day milestone: a cluster reset is seconds, not fifteen minutes.

## 2. Components and memory budget

Target: the full local stack fits inside 16 GB alongside a browser and an editor, with a documented "lite" profile for the two Windows laptops.

| Component | Profile | Approx. memory request | Notes |
| --- | --- | --- | --- |
| Docker (colima) | — | 8 GiB VM | verified: server 29.5.2, 4 CPU, 7.7 GiB, aarch64 |
| k3d control plane + 2 agents | full | ~1.2 GiB | `--disable=traefik --disable=servicelb` |
| k3d server only | lite | ~0.6 GiB | single node, same API surface |
| PostgreSQL 17 | both | 256–512 MiB | replaced by RDS in Layer 3 |
| NATS JetStream | both | 128 MiB | file storage on a PVC |
| Valkey | both | 96 MiB | maxmemory set explicitly |
| `aegis-api` | both | < 64 MiB RSS target | measured, not assumed |
| `aegis-shipment` | both | < 64 MiB RSS target | measured, not assumed |
| Argo CD | full | ~600 MiB | lite profile uses `kubectl apply` and is labelled as such |
| OTel Collector | both | 128 MiB | one pipeline per signal |
| Prometheus | full | ~600 MiB | 6 h retention, capped |
| Grafana | full | 192 MiB | |
| Tempo | full | 256 MiB | trace sampling, short retention |
| Loki + Fluent Bit | full | 384 MiB | |
| Kyverno | both | ~320 MiB | audit mode first, enforce second |
| AWS Emulator container | on demand only | 2 GiB cap | never part of the always-on stack; verified to run on arm64 |

Numbers are **planning budgets**, not measurements. `docs/sre/EXPERIMENT_PLAN.md` E-0 measures the real footprint before the budget is trusted.

**Lite profile** = k3d single node + Postgres + NATS + Valkey + both services + Collector + Prometheus + Grafana. No Argo CD, no Kyverno enforcement, no Tempo/Loki. Documented as a reduced-evidence path, not an equivalent one.

## 3. k3d cluster shape

```
k3d cluster create aegis \
  --agents 2 \
  --k3s-arg "--disable=traefik@server:0" \
  --k3s-arg "--disable=servicelb@server:0" \
  --port "8080:80@loadbalancer" \
  --registry-create aegis-registry:0.0.0.0:5111
```

Reasons: Traefik and ServiceLB would pre-empt the ingress decision (D-104) and complicate the cloud parity story. The registry is created deliberately so that image promotion (`localhost:5111/aegis/api:<digest>`) is a real exercise rather than a `docker push` to a public registry.

**Status: Not run.** Docker is verified working (colima, arm64, 7.7 GiB), but the cluster was not created during G0.

## 4. Namespace layout

| Namespace | Purpose | Quota (requests) | RBAC |
| --- | --- | --- | --- |
| `aegis-dev` | developer iteration | 2 CPU / 3 GiB | devs can deploy; no exec in others' namespaces |
| `aegis-staging` | promotion target | 2 CPU / 3 GiB | GitOps writes; humans read |
| `aegis-prod-sim` | production-like drills | 3 CPU / 4 GiB | GitOps writes; humans read; no exec by default |
| `aegis-platform` | Argo CD, Kyverno, observability | 2 CPU / 4 GiB | platform admin only |
| `aegis-data` | Postgres, NATS, Valkey | 2 CPU / 3 GiB | platform admin only |

Separate namespaces exist to make RBAC, quota, network policy and blast radius **exercisable**, not to claim strong isolation (R-011).

## 5. Failure surface available locally

| Experiment | Local mechanism | Cloud equivalent |
| --- | --- | --- |
| Pod killed | `kubectl delete pod` | same |
| Node lost | `docker stop k3d-aegis-agent-0` | EC2 termination / node group scale-in |
| Bad image | deploy a digest that does not exist | same |
| Cache down | scale Valkey to 0 | ElastiCache/Valkey failure |
| DB down | scale Postgres to 0 or revoke the role | RDS failover |
| Network deny | apply a default-deny NetworkPolicy | security group / NACL |
| Quota exhaustion | raise a deployment above quota | same, plus instance capacity |
| Bad admission | submit a privileged pod | same |

Not available locally: real IAM authorisation, real VPC routing, real load balancer provisioning, real multi-AZ failure, real managed-database failover.

## 6. Safety rules

Verified operational details (see `coordination/reports/AEGIS-020/`):

- The emulator serves HTTPS with a self-signed CA at `~/.aws/emulator/9297/ca.pem`. Trust that file explicitly; never disable verification in a script that also talks to AWS.
- Request authentication is enforced on the API surface, but the **resource endpoints it opens are not signature-checked** (vendor warning). Publish only loopback ports.
- A bind mount that uid 1000 cannot write makes the container fail with `server I/O error: Permission denied`. Either omit the mount or create it with correct ownership.
- Telemetry is on by default: `-e EMULATOR_TELEMETRY=off`.
- Emulator state is in memory: a stopped emulator has no resources. Tests must be self-seeding.

Project rules:

1. Endpoints only via `AWS_ENDPOINT_URL=http://127.0.0.1:9297` with the emulator's throwaway credentials, plus a fail-closed guard that refuses to run if a real AWS profile is set.
2. Never mount `~/.aws` into a container that also has network egress.
3. Never present an emulated result as evidence about AWS.

**On using the emulator's PostgreSQL for application work:** it is a real Postgres wire server, so it *could* serve local SQL tests. It is still not the default, because it couples the application's test loop to an emulator's lifecycle, memory cap and unsigned endpoint port. A plain Postgres container is simpler and more reliable. Revisit if the emulator's RDS auth path is shown to work and the extra component stops paying for itself.

## 7. Next actions

1. Create the k3d cluster with the flags above; record the real start time and memory (`kubectl top nodes` needs metrics-server — note whether it is installed).
2. Fix or confirm the colima DNS port-53 forwarding warning before relying on in-cluster name resolution from the host.
3. Measure the always-on footprint; publish it and correct the table above.
4. Only then add Argo CD, Kyverno and the observability stack, one at a time, recording the memory delta of each.
