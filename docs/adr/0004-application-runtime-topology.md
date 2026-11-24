# ADR-0004 — Application runtime topology and stack

- **Status:** Accepted
- **Date:** 2026-11-24 (proposed) · 2026-11-25 (accepted)
- **Deciders:** owner, batch approval recorded in `coordination/APPROVALS.md`
- **Requirements:** R-008, R-009, R-010
- **Related:** `docs/architecture/DATA_AND_MESSAGING.md`

> **Acceptance note.** Accepted under the owner's 2026-11-25 batch approval, which authorised the whole G1/G2 batch in one instruction. This ADR did **not** receive a separate review round. If a change is wanted, file it as a new change request rather than editing this document silently.

## Context

Rust is confirmed (R-008). The application exists to exercise platform concerns, so its size must serve those concerns and nothing else. Two risks: too small, and there is nothing to operate; too large, and the four days are spent writing business logic.

A third question is whether the asynchronous consumer should be a separate deployment. That is the only place where "two services" becomes "three", and the difference teaches independent scaling and failure isolation — at the cost of a third pipeline and a third schema owner.

## Decision

1. **Two independently deployable services.**
   - `aegis-api`: REST edge, JWT validation, gRPC client, no domain rules, no database.
   - `aegis-shipment`: domain rules, gRPC server, SQL migrations, event publication, event consumption.
2. **The worker is a second binary in the `aegis-shipment` repository**, deployed as a separate Deployment when it earns its place. It shares the domain crate and the schema, so it does not become a third repository.
3. **Stack:** Axum (HTTP), Tonic (gRPC), Tokio (runtime), SQLx (SQL with compile-time checked queries), `tracing` + `opentelemetry-*` (telemetry), Postgres, NATS JetStream, Valkey.
4. **Authentication:** signed JWT validation only — signature, `iss`, `aud`, `exp`, `nbf`, algorithm pinned. No identity provider, no token minting endpoint. A local fixture generator produces short-lived tokens for tests.
5. **The application owns no cloud SDK calls in the milestone.** Object storage and other AWS integration is a later, separately approved task; the emulator is used then, not now.

## Alternatives considered

| Option | Why not chosen |
| --- | --- |
| Go | explicitly rejected by the user (R-008) |
| Three services from the start | a third pipeline and a third schema owner for one lesson; the lesson is available by splitting the worker binary |
| Actix-web / Poem | Axum's ecosystem alignment with Tonic and Tokio makes one runtime, one tracing stack, one shutdown model |
| Diesel or SeaORM over SQLx | SQLx's compile-time query checking teaches SQL and catches schema drift, which is a better lesson than an ORM's abstraction |
| Kafka instead of NATS | R-009 asks for lightweight; Kafka would consume a large share of a 16 GB laptop |
| An in-process consumer only | loses the independent-scaling and failure-isolation lesson, and loses consumer lag as a real metric |

## Consequences

**Positive**

- Every platform control has something concrete to control: two images, two deployments, two service accounts, two sets of probes.
- The worker split is reversible: deploy it or not, same repository, same build.
- No cloud dependency in the application code during the milestone.

**Negative**

- Two services means two CI pipelines and a contract to maintain for a very small domain.
- SQLx compile-time checking needs a live database in CI, which slows the build.
- The optional worker creates a "should we deploy it" decision that will be made under time pressure on day 1. Default: deploy it in-process, split on day 4 only if the experiment needs it.

## What this does not decide

The separate worker **repository** (needs a new ADR per D-001), the cloud database class, cache sizing, or whether to add object storage later.

## Validation

Both services must show idle RSS below 64 MiB and sustain 50 rps at p95 under 200 ms on the lite profile. If they cannot, the stack choice — not the platform — is reconsidered.

## Revisit trigger

- A third independently owned bounded context appears (it will not).
- Build times exceed ten minutes because of SQLx checking.
- A participant cannot explain the request path without reading the code.
