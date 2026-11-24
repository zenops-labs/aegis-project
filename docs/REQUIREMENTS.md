# Project Aegis — requirements

**Status:** Confirmed baseline. Reconciled 2026-11-24.
**Rule:** a requirement is **Confirmed** only when the user stated it. A tool choice is **Provisional** until an ADR is approved. Evidence means a source document section or a direct user instruction.

Status vocabulary: `Confirmed` · `Provisional` · `Open`.
Evidence vocabulary: `Verified` · `Failed` · `Blocked` · `Not run`.

---

## R-001 — Purpose and level
**Confirmed.** Learning project plus production-oriented portfolio for three engineers progressing from beginner/junior toward senior/architect reasoning.
**Evidence:** master brief §1 R-001; discovery answers.
**Acceptance:** every milestone produces both working artefacts and teaching material a beginner can repeat.

## R-002 — Team profile and rotation
**Confirmed.** Linux and Docker experience across the team; Kubernetes and AWS experience concentrated with the user; IaC new to everyone. Fundamentals refreshed for all; roles rotate; each discipline is taught to everyone.
**Evidence:** master brief §1 R-002.

## R-003 — Time budget
**Confirmed.** Four-day intensive first milestone, then staged advanced labs of unconfirmed duration.
**Evidence:** D-004.
**Acceptance:** the four-day plan fits in person-days honestly; later labs are unapproved backlog.

## R-004 — Cloud target
**Confirmed.** AWS EKS is the real cloud target. No AWS account exists yet. No local work may depend on real AWS credentials.
**Evidence:** master brief §1 R-004.
**Acceptance:** every local command works with no AWS account and no `~/.aws` credentials present.

## R-005 — Cost
**Confirmed.** Cost and resource efficiency are core engineering goals, not merely minimum compute. The expected $100 signup credit is unverified. The out-of-pocket ceiling is deliberately deferred. No real cloud spend before G3.
**Evidence:** D-006; master brief §1 R-005.
**Acceptance:** cost is estimated from cited current prices and re-checked before apply; no figure is presented as approved.

## R-006 — Emulator, then real cloud
**Confirmed.** Official AWS Emulator plus local Kubernetes first; validate emulator fidelity before designing around it; real AWS only after local validation and cloud approval; destroy temporary resources after labs.
**Evidence:** D-005; master brief §1 R-006.
**Acceptance:** `docs/research/EMULATOR_COVERAGE.md` records per-operation evidence before OpenTofu depends on an emulated API.

## R-007 — Hardware
**Confirmed.** One 16 GB MacBook Air, two 16 GB Windows laptops. Actual CPU architecture, WSL2/container readiness and disk capacity must be detected, not assumed.
**Evidence:** master brief §1 R-007.
**Status:** macOS machine **Verified** (Apple M4, arm64, 16 GB, 10 cores). Windows machines **Not run** — the read-only preflight script has not been executed.

## R-008 — Application language
**Confirmed.** Rust for the application. No substitution to Go. Keep the application small.
**Evidence:** master brief §1 R-008; supersedes the Go recommendation in an earlier note.

## R-009 — Communication patterns
**Confirmed.** REST, gRPC, event-driven messaging, distributed tracing, simple authentication, managed relational database on AWS, cache hosted in Kubernetes. Lightweight messaging preferred.
**Evidence:** master brief §1 R-009.

## R-010 — Provisional application stack
**Provisional.** NATS JetStream, PostgreSQL/RDS, Valkey, Rust with Axum/Tonic/Tokio/SQLx. Two independently deployable services; a separate worker only if independent scaling or failure isolation is justified.
**Evidence:** master brief §1 R-010.
**Gate:** ADR-0004 must be approved before implementation.

## R-011 — Environment model
**Confirmed.** Development, staging and production-like environments. Single temporary EKS cluster with namespace isolation as the cost-constrained lab model. The limits and the enterprise alternative (separate accounts/clusters) must be documented.
**Evidence:** master brief §1 R-011.
**Warning:** namespace isolation is soft isolation. Recorded in `docs/security/THREAT_MODEL.md`.

## R-012 — Security
**Confirmed.** Zero-trust principles, supply-chain controls, isolated security testing, mapping to CIS, SLSA and NIST SSDF. No unsupported compliance claims.
**Evidence:** master brief §1 R-012.
**Acceptance:** controls are labelled implemented / tested / deferred / not-applicable, never "compliant".

## R-013 — Reliability
**Confirmed.** Load and failure simulation, SLOs, benchmarking, backup/restore and chaos exercises, with measured evidence.
**Evidence:** master brief §1 R-013.

## R-014 — Platform scope
**Confirmed.** Platform fundamentals and developer workflows. No mandatory internal developer portal. OpenChoreo may be a later comparison only.
**Evidence:** master brief §1 R-014.

## R-015 — Repository model
**Confirmed.** Five repositories owned by a dedicated GitHub organization. Exact remote paths are settled; microservice architecture and repository architecture are separate concerns.
**Evidence:** D-001, D-002, D-003.
**Acceptance:** `coordination/repositories.yaml` matches the actual remotes; the contract revision is recorded on every cross-repo change.

## R-016 — Publication
**Confirmed.** Eventual GitHub portfolio publication; no credentials or sensitive operational data in public artefacts; private-first, public after review; Apache-2.0.
**Evidence:** D-003, D-007.
**Gate:** G5. Visibility is per repository and explicitly approved.

## R-017 — Teaching outputs
**Confirmed.** Theory, internals, trade-offs, commands, concise explanations, practical labs, troubleshooting, interview practice, ADRs, diagrams, runbooks, final case study. Agents may generate code but the team must understand its behaviour.
**Evidence:** master brief §1 R-017.

## R-018 — No custom domain
**Confirmed.** Use local names, port forwards, private trust or provider-generated endpoints with secure access. Never claim public TLS is free for an AWS-owned hostname.
**Evidence:** master brief §1 R-018.

## R-019 — Agent working model
**Confirmed.** Multi-agent planning, building, issue finding, fixing, evaluation and coordination with durable context; bounded loops; evidence; phase gates; **explicit human approval for each major task**.
**Evidence:** R-019, D-008.

## R-020 — Engineering standards
**Confirmed.** Least privilege, reproducibility, maintainability, scalability, meaningful concise comments, measurable trade-offs. No production-certification claim.
**Evidence:** master brief §1 R-020.

---

## Traceability

Requirement → decision → ADR → task → acceptance test links are maintained in `docs/REQUIREMENTS_TRACEABILITY.md`. A requirement with no task is a gap; a task with no requirement is scope creep.
