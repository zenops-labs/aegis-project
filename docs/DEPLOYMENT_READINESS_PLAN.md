# Deployment readiness plan

**Status:** `Verified` for work packets 1 to 3, `Not started` for 4 onwards. Updated 2026-11-26.
**Purpose:** the single document a new agent reads before touching the cluster. It records what actually runs, what is broken, and what must happen next — without requiring the reader to trust a chat log.
**Rule:** a claim in this file without a command beside it is not evidence. Where something was not run, it says so.

---

## 1. What is working right now, and how it was proven

Cluster `k3d-aegis-lab`, k3s `v1.35.5-k3s1`, reached with:

```bash
k3d kubeconfig get aegis-lab > /tmp/lab-kc.yaml
kubectl --kubeconfig /tmp/lab-kc.yaml get nodes   # Ready
```

| Capability | State | Evidence |
| --- | --- | --- |
| Request path `REST → gRPC → PostgreSQL` | **Working** | `POST /v1/shipments` returns `201` with a persisted row |
| Idempotency | **Working** | same key twice returns the same id; exactly one DB row |
| Status machine | **Working** | `created→in_transit` 200; `created→delivered` 409 |
| Event timeline | **Working** | `GET /v1/shipments/{id}/events` returns `created` + `status_changed` |
| Outbox | **Working** | one row per event; relay publishes on JetStream |
| JWT validation | **Working** | unsigned 401; signed accepted; `alg` pinned RS256 |
| Network policy | **Working** | 8 policies; deny proven by Hubble `DROPPED` verdicts |
| Observability pods | **Working** | 7/7 `1/1`: Prometheus, Loki, Tempo, Grafana, Alertmanager, OTel, KSM |
| Trace **propagation** | **Working** | inbound `traceparent` id is honoured and echoed as `x-request-id` |
| Trace **export to Tempo** | **NOT working** | neither service initialises an OTLP exporter |

## 2. The exact gap that remains

`opentelemetry` and `opentelemetry_sdk` are dependencies of `aegis-api` but nothing initialises them, so no span is ever exported. `src/trace.rs` correctly parses, generates and forwards W3C `traceparent`, which is why propagation passes and export fails. The same is true of `aegis-shipment`.

The ADR-0010 acceptance test — one request producing a trace findable in Tempo plus a log line in Loki under the same id — therefore cannot pass yet.

---

## 3. Work packets

### Packet 1 — Reconcile the branches (owner: aegis-project)
The five repositories each carry local commits that have never been pushed or seen by another repository's CI. `coordination/repositories.yaml` `tested_combination` is still `null`. Record the commit tuple that is known to work: `aegis-api@f40f100`, `aegis-gitops@a87041c`, `aegis-shipment@c149339`, `aegis-project@<this commit>`.

### Packet 2 — OTLP export from both services (owner: aegis-api, aegis-shipment)
Initialise `opentelemetry_sdk` with an OTLP gRPC exporter pointed at `OTEL_EXPORTER_OTLP_ENDPOINT`, create spans in the request and gRPC paths, and shut the tracer down on SIGTERM so buffered spans are flushed. Pass: a trace id found in Tempo matches a Loki log line and a span tree spanning both services. **This is the only remaining acceptance test.**

### Packet 3 — Metrics endpoints (owner: both services)
Neither service exposes `/metrics`. Prometheus has nothing to scrape for application behaviour, so every alert in `aegis-gitops` that references request rate is evaluating an empty series. Pass: `curl` on `/metrics` returns a `200` with process and request counters.

### Packet 4 — Argo CD reconciling from Git (owner: aegis-gitops)
Argo CD is installed but its Applications are not reconciling the repositories in this cluster. The git-daemon workaround exists but is a snapshot, not the delivery model. Pass: `kubectl -n argocd get applications` shows `Synced`/`Healthy` for the three overlays.

### Packet 5 — Data durability (owner: aegis-gitops)
Postgres uses `emptyDir`, so a pod restart destroys every row and all migrations. Acceptable for a throwaway lab, unacceptable for a "repeatable local deployment". Either a PVC with an explicit storage class, or a documented, tested re-seed path. Pass: recreate the Postgres pod and confirm data survives, or confirm the documented reseed takes one command.

### Packet 6 — Load and failure experiments (owner: aegis-project, task AEGIS-065)
Still unauthorised. Needs `AEGIS-065` approval. Pass: a k6 baseline with p50/p95/p99 recorded, plus three induced failures each naming the alert that fired and the runbook that resolved it.

### Packet 7 — AWS entry gate (owner: aegis-infrastructure, task AEGIS-066)
Modules exist and validate; none has been planned against real AWS. Blocked on Q-03 (account) and Q-04 (spend ceiling). **Do not apply anything.**

---

## 4. Traps a new agent will hit

These cost hours in this session. They are not opinions.

1. **Pre-DNAT policy evaluation.** Cilium evaluates NetworkPolicy before the DNAT that rewrites a Service ClusterIP to a pod IP. A `namespaceSelector`+`podSelector` peer admits a pod IP and NOT a Service name. Symptom: a pod reaches `10.42.x.x:5432` but not `postgres.svc:5432`. Fix: add an `ipBlock` peer for the Service VIP. This broke DNS, data access, and the api→shipment call.
2. **`from_rsa_pem` wants the PUBLIC key.** Giving it a private PEM parses without error and then fails every signature check with `the signature did not verify`. The Secret must hold the public key.
3. **Positional JSON6902 env patches drift.** `env/0/value` silently overwrote `LISTEN_ADDR` when the base env list was reordered; the container said `invalid socket address syntax`. Use a strategic-merge patch matched by name.
4. **`k3d image import` yields no digest.** An imported image has no registry to assign one. Never invent a digest. Tag it and record why.
5. **`k3d registry create` with a bare port binds `0.0.0.0`.** Pass `127.0.0.1:PORT` or the registry is on the LAN.
6. **Argo CD selfHeal reverts uncommitted `kubectl apply`.** It looks exactly like a broken fix. Commit before believing a change failed.
7. **Migrations run in order `0001, 0002, 0005, 0003, 0004`.** `0005` grants the `CREATE` that `0003`/`0004` need. Numeric order silently loses the deferrable constraint.
8. **`emptyDir` Postgres loses everything on restart.** Re-run migrations and `ALTER ROLE ... LOGIN PASSWORD` after any pod restart.

## 5. Commands that reproduce the working state

```bash
k3d kubeconfig get aegis-lab > /tmp/lab-kc.yaml
K="kubectl --kubeconfig /tmp/lab-kc.yaml"

# images
k3d image import aegis-api:handoff-v3 aegis-shipment:handoff -c aegis-lab

# data
$K -n aegis-data get pods            # postgres and nats must be 1/1
# then apply migrations 0001,0002,0005,0003,0004 and ALTER ROLE ... LOGIN PASSWORD

# workloads
$K apply -k <aegis-gitops>/overlays/dev
$K -n aegis-dev get pods            # api and shipment must be 1/1

# observability
$K create ns aegis-platform
$K apply -k <aegis-gitops>/platform/observability
$K -n aegis-platform get pods       # seven pods 1/1

# proof
$K -n aegis-dev port-forward svc/aegis-api 18080:8080 &
# mint a token with the public key secret, then POST /v1/shipments
```

## 6. What must never be claimed

- "Runs on EKS" — no AWS account exists.
- "Images are signed" — `cosign` is absent.
- "Production ready" — one laptop, soft namespace isolation, no real data.
- "Observability complete" — spans are propagated but never exported.
