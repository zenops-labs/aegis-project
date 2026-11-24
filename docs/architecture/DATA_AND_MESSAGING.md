# Data and messaging design

**Status:** Draft LLD, `Proposed`. Application code does not exist yet.

## 1. Domain

Shipments move parcels between locations. Keep it small deliberately.

| Entity | Key fields | Notes |
| --- | --- | --- |
| `shipment` | `id` (uuid), `reference` (unique, opaque), `origin`, `destination`, `status`, `created_at`, `updated_at` | status is a small enum: `created`, `in_transit`, `delivered`, `cancelled` |
| `shipment_event` | `id`, `shipment_id`, `type`, `payload`, `occurred_at`, `recorded_at`, `idempotency_key` unique | append-only tracking timeline |
| `outbox` | `id`, `aggregate_id`, `type`, `payload`, `published_at` | only if the outbox pattern is adopted |

No real people, no addresses beyond coarse synthetic city/site codes, no payment data, no PII.

## 2. API surface

`aegis-api` (external, REST, JWT required except `/healthz`, `/readyz`, `/metrics`):

| Method | Path | Purpose |
| --- | --- | --- |
| POST | `/v1/shipments` | create; idempotent on `Idempotency-Key` |
| GET | `/v1/shipments/{id}` | read one |
| GET | `/v1/shipments/{id}/events` | tracking timeline, paginated |
| PATCH | `/v1/shipments/{id}/status` | advance status; rejects illegal transitions |
| GET | `/healthz` `/readyz` `/metrics` | probes and telemetry |

`aegis-shipment` (internal, gRPC): `CreateShipment`, `GetShipment`, `AdvanceStatus`, `ListEvents`. Each call carries a deadline and a trace context. The REST edge must not invent its own status rules — the domain service owns them.

Contracts: one OpenAPI document, one protobuf package, one event schema set. Producers and consumers are listed, and backward compatibility is defined as "a consumer built against version N still works against N+1" (additive fields only, no field reuse, no silent enum reuse).

## 3. Events

| Subject | Payload | Producer | Consumers |
| --- | --- | --- | --- |
| `aegis.shipment.created.v1` | shipment id, reference, origin, destination, occurred_at | shipment | worker, audit |
| `aegis.shipment.status_changed.v1` | id, from, to, occurred_at | shipment | worker, audit |

Rules:
- JetStream stream with file storage, explicit retention, explicit `max_msgs`/`max_bytes`/`max_age`.
- Durable consumer with an explicit `ack_wait` and `max_deliver`.
- Consumers are **idempotent** on `idempotency_key` (unique constraint in `shipment_event`). Duplicate delivery is a test case, not a bug report.
- Failures after `max_deliver` land in a dead-letter subject with the original headers preserved.
- The publisher either writes state and outbox in one transaction and publishes from the outbox, or documents the dual-write gap and the reconciliation job. This is a decision, not an accident.

## 4. Data access and migrations

- `sqlx` with compile-time-checked queries against a migrated database in CI.
- Migrations are forward-only and additive within one release; a destructive change takes two releases so that a Git revert of the image stays safe.
- Every migration has a stated rollback position (which image versions can run against it).
- The application never runs as a superuser. One role per service per environment, least privilege, separate credentials (R-011).

## 5. Cache

| Aspect | Design |
| --- | --- |
| Use | read-through for `GET /v1/shipments/{id}` only |
| Key | `shipment:v1:{id}` |
| TTL | 60 s, jittered ±10% to avoid synchronized expiry |
| Invalidation | write-through delete on status change; TTL is the backstop |
| Failure mode | cache error is a **miss**, logged and counted, never a 5xx |
| Stampede | single-flight per key, bounded |
| Metrics | hit ratio, latency delta, fallback count |

A cache that can be switched off by configuration is required, so the "cache down" experiment measures the real fallback path.

## 6. Resilience settings

| Setting | Value | Reason |
| --- | --- | --- |
| HTTP/gRPC request deadline | 2 s edge → 1.5 s domain | leaves room for one retry |
| Upstream retry | 1 retry, exponential with jitter, only on idempotent calls | retries are how outages spread |
| DB pool | max 10, acquire timeout 2 s | bounded, observable |
| DB statement timeout | 1 s | protects the shared instance |
| Graceful shutdown | drain connections, flush telemetry, 20 s grace | EKS sends SIGTERM, then SIGKILL |
| Probes | liveness = process alive; readiness = dependencies needed to serve; startup = initial migration check only | a liveness probe that checks the DB will restart pods during a DB outage — a classic self-inflicted outage |
| Backpressure | bounded channel on the consumer; pause on full | memory cannot grow without limit |

## 7. Contracts and versioning across repositories

`aegis-api` and `aegis-shipment` must agree on protobuf, and the worker must agree on event schemas. The contract must not be resolved by a cross-repository relative path at build time.

Provisional approach: contracts live in `aegis-project` under `contracts/`, tagged by semantic revision; consumers pin a revision and the control repository's `coordination/repositories.yaml` records the tested combination. Q-10 covers whether to split this into its own repository later.

## 8. Test strategy for this layer

| Test | Proves |
| --- | --- |
| Unit: state transitions | illegal transitions rejected |
| Contract: protobuf/OpenAPI compatibility | additive-only change |
| Integration: real Postgres, real NATS (testcontainers or the k3d cluster) | migrations and consumer semantics |
| Duplicate delivery | idempotency works |
| Cache disabled / cache down | fallback works, no 5xx |
| DB unavailable | readiness fails, no crash loop, bounded timeouts |
| Shutdown during in-flight request | no dropped acknowledged work |

## 9. Explicitly excluded

Payments, real identities, geocoding, route optimisation, a UI, mobile clients, multi-tenancy in the business sense, and any feature that exists only to make the application bigger.
