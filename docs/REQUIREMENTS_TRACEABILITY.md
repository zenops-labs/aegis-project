# Requirements traceability

**Status:** Living matrix. An empty cell is a known gap, not an oversight.
**Reading:** requirement → decision → ADR → task → acceptance test. Every requirement must eventually reach a test; every in-progress task must point back at a requirement.

## Matrix

| Requirement | Decision | ADR | Tasks | Acceptance tests |
| --- | --- | --- | --- | --- |
| R-001 Learning + portfolio | D-004 | — | AEGIS-050 (curriculum) | G-1…G-5 |
| R-002 Team, rotation | D-004 | — | AEGIS-050 | G-2 |
| R-003 Four-day milestone | D-004 | — | AEGIS-040 (plan) | A-1 |
| R-004 EKS target, no account | D-101 | ADR-0002 | AEGIS-030, AEGIS-060 (G3) | — (blocked) |
| R-005 Cost as a goal | D-006 | — | AEGIS-036, AEGIS-044 | F-1…F-3 |
| R-006 Emulator then cloud | D-005, D-101, D-102 | ADR-0002 | AEGIS-020 | B-*, E-* in Layer 2 only |
| R-007 Hardware | D-103 | — | AEGIS-010 | A-1, E-7 |
| R-008 Rust | R-010, D-106 | ADR-0004 | AEGIS-052 | B-1…B-7 |
| R-009 REST/gRPC/events/tracing/auth | R-010 | ADR-0003, ADR-0004 | AEGIS-052, AEGIS-054 | B-1…B-7 |
| R-010 Provisional app stack | R-010 | ADR-0004 | AEGIS-052 | B-* |
| R-011 Environments, namespace isolation | D-108 | ADR-0008 | AEGIS-058 | D-4, E-4 |
| R-012 Security, supply chain | D-106, D-107 | ADR-0007 | AEGIS-056 | D-1…D-7 |
| R-013 Reliability, SLOs | — | — | AEGIS-042 | E-1…E-7 |
| R-014 Platform fundamentals, no portal | D-106 | — | AEGIS-050 | G-3 |
| R-015 Five repositories | D-001, D-002, D-003 | ADR-0001 | AEGIS-100 | — |
| R-016 Private first, Apache-2.0 | D-003, D-007 | ADR-0001 | AEGIS-100, AEGIS-070 (G5) | — |
| R-017 Teaching outputs | D-004 | — | AEGIS-050, AEGIS-051 | G-1…G-5 |
| R-018 No custom domain | D-104 | ADR-0006 | AEGIS-032 | — |
| R-019 Agent model, per-task approval | D-008 | — | AEGIS-004, AEGIS-005 | PROC-* in the control matrix |
| R-020 Engineering standards | D-106 | — | all | all |

## Gaps to close

| Gap | Why it matters | Task |
| --- | --- | --- |
| R-004 has no acceptance test | the cloud requirement is unverifiable until G3 | AEGIS-060 |
| R-015, R-016 have no acceptance test | repository/visibility actions are process, not test | AEGIS-100 evidence record |
| R-018 has no acceptance test | ingress is undecided | AEGIS-032 → ADR-0006 |
| No test maps to R-014 | "golden path without a portal" needs a concrete check | define in AEGIS-050 |

## Rules

1. A task with no requirement is scope creep and must justify itself or be closed.
2. A requirement with no task is a planning gap.
3. A requirement with no acceptance test is a claim that cannot be verified — record it in this table rather than pretending otherwise.
4. When a decision changes, update this matrix in the same commit.
