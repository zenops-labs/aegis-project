# Contracts

**Status:** `Confirmed`. Created 2026-11-25. Next action: consumers pin a commit SHA (ADR-0003 rule 2).

This directory is the single source of truth for the three contracts that cross repository boundaries. `ADR-0003` rule 1: one source of truth, no copy is authoritative.

| Path | Producer | Consumers | Compatibility |
| --- | --- | --- | --- |
| `openapi/openapi.yaml` | `aegis-api` | `aegis-api` contract tests, documentation | additive within a major version |
| `proto/aegis/shipment/v1/shipment.proto` | `aegis-shipment` | `aegis-api` | package-versioned, additive only |
| `events/aegis.shipment.*.v1.json` | `aegis-shipment` | `aegis-shipment` worker, audit | subject suffix major version, additive only |

## How these arrived, and why it matters

On 2026-11-24 this directory did not exist, although `coordination/repositories.yaml`, `docs/REPOSITORY_MAP.md` and ADR-0003 all named it as canonical. Two services were then built in parallel against private copies:

- `aegis-api` authored `openapi.yaml` and a proto to have something to compile against.
- `aegis-shipment` reconstructed a proto from `docs/architecture/DATA_AND_MESSAGING.md`, marking five choices `PROVISIONAL` in place.

Both agents independently warned that the two copies could drift invisibly. That is exactly the failure ADR-0003 exists to prevent. On 2026-11-25 the shipment reconstruction was promoted here as canonical, and the API copy was reconciled against it. The `PROVISIONAL` markers remain in the proto: they are now contract-level decisions awaiting confirmation, not one service's local guesses.

## Rules

1. A change here is a contract change. Order is contract, then producer, then consumer, then GitOps. Rollback in reverse.
2. Additive only within a major version. A field is deprecated for one release before removal.
3. Consumers pin a tag or commit SHA, never a branch and never a relative path across repositories.
4. The tested combination of commits across all five repositories is recorded in `coordination/repositories.yaml`.

## Open item

The five `PROVISIONAL` markers in the proto are unresolved design questions, not oversights. `grep -n PROVISIONAL contracts/proto/aegis/shipment/v1/shipment.proto` lists them. Confirming or changing each one is a contract change under rule 1.
