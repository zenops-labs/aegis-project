# Supply chain

**Status:** `Implemented` for the parts that run locally; `Deferred` for signing
and admission verification. **Next action:** push `aegis-project` with
`contracts/` so the contract-pin jobs can be executed for the first time, or
record that they cannot be.
**Requirements:** R-012, R-015. **Decision:** ADR-0007, ADR-0003.
**Control matrix rows:** `docs/security/CONTROL_MATRIX.md` section 3 (SC-01 to
SC-10). That file remains the authority for control status; this file explains the
pipeline that implements it.

## The vocabulary, before anything else

R-012 requires four labels and forbids a fifth word:

| Label | Means |
| --- | --- |
| **Implemented** | the control exists in a file that is committed |
| **Tested** | someone ran it and the output is recorded |
| **Deferred** | decided against, or blocked, with the reason recorded |
| **Not applicable** | the control does not apply to this system |

"Compliant" is not used anywhere in this project. A committed workflow is
**Implemented**, never **Tested**: a workflow file that has never executed is a plan.

## The single most important fact on this page

**No workflow in this project has ever run.** There is no CI runner: GitHub Free
on private repositories was verified to refuse branch protection and rulesets
(`CONTROL_MATRIX.md`, PROC-01), and no runner has been registered. Every workflow
below is therefore `Implemented`, not `Tested`, and the local evidence recorded for
each entry is the scanner command run by hand, not the workflow.

This is stated first because it is the claim most easily overstated. A green local
`cargo test` does not mean the pipeline works. It means the code compiles and the
tests pass.

## What enforces what

### 1. Canonical contracts and the pin — `Implemented`, `Tested` (locally)

`aegis-project/contracts/` is the single source of truth (ADR-0003 rule 1). Both
services **vendor** the contract files and **pin** the commit:

| Repository | Pin file | Files pinned |
| --- | --- | --- |
| `aegis-api` | `contracts/PINNED_CONTRACT` | `openapi/openapi.yaml`, `proto/aegis/shipment/v1/shipment.proto` |
| `aegis-shipment` | `contracts/PINNED_CONTRACT` | the proto and both event schemas |

Each has `scripts/verify-contract-pin.sh`, which recomputes the SHA-256 of every
vendored file against the same file at the pinned commit and exits 1 on any
difference. It refuses a tag or branch as a pin, because those move without a
commit.

**Why this is not a path dependency or a submodule:** ADR-0003 rule 2 forbids a
relative path across repositories and rule 7 forbids submodules. A `build.rs` fetch
would put the network on the `cargo build` path. Vendoring plus a pinned commit plus
a checksum builds offline, works in CI, and still makes an edited copy visible.
The trade-off is stated plainly in each service's `docs/CONTRACT_PINNING.md` and
`docs/CONTRACT_PROVENANCE.md`: **the check is a CI job, not a pre-commit hook**, so a
local build alone proves nothing about the pin.

**Tested, locally:** verified both in the passing direction (`OK: 2/3 contract
file(s) match`) and in the failing direction (one line appended to
`openapi.yaml` produced `FAIL ... drift` and exit 1). The failing direction matters:
without it, a script that always prints OK would look identical.

**Not tested:** the CI route, which clones the pinned commit from the remote. The
pinned commit exists only in local history so far, so that route cannot succeed yet
and has never run. Verified directly rather than assumed:

```
$ git fetch <origin> 8333673f518ce266792c31f3890edc64c6d37068
fatal: remote error: upload-pack: not our ref 8333673f518ce266792c31f3890edc64c6d37068
```

This is why `coordination/repositories.yaml` `tested_combination` is still `null`:
a tuple can only be recorded once the commits exist somewhere another party can
fetch.

### 2. Action pinning — `Implemented`, `Deferred` as a tested control

Every `uses:` in both workflows is a 40-character commit SHA, with the readable tag
in a trailing comment (SC-01). Verified mechanically with a small parser that fails
on an unpinned `uses:`, not by reading the file.

Not enforced by a repository setting: there is no GitHub settings control that
requires SHA pinning on Free, and no Dependabot configuration exists to bump the
pins. A pin that is never bumped slowly becomes a pin to a vulnerable action. That
gap is `Deferred`, not solved.

### 3. Permissions — `Implemented`

Both workflows set `permissions: {}` at the top and an explicit block per job,
all currently `contents: read` (SC-02). A job that needs more must ask for it, so a
copy-pasted job cannot inherit a write token.

### 4. Fork PRs and secrets — `Implemented` by construction

No job references `secrets.`, and neither workflow uses `pull_request_target`, which
is the event that hands a fork's code a repository token. A fork PR therefore has
no secret to reach (SC-03).

This is `Implemented` and **not `Tested`**: the honest test is a deliberately
failing fork-PR run, and no runner exists to make one. The construction is strong,
but "no secret exists" is an argument, not a recorded run.

### 5. Vulnerability scanning — `Implemented`, `Tested` locally, both directions

`trivy fs --scanners vuln --severity HIGH,CRITICAL --exit-code 1 --ignore-unfixed`
(SC-05). Medium and below are reported and do not block. There are no exceptions.

**The gate was verified to fail.** A tree pinning a package with a CRITICAL CVE
returned exit 1; the same command on this repository returned exit 0. `--ignore-unfixed`
is deliberate: this project has no capacity to patch an unremediable transitive
dependency, and a gate that always fails is a gate someone disables.

### 6. Secret scanning — `Implemented`, `Tested` locally, both directions

`gitleaks git . --redact --verbose --exit-code 1` over **full history**
(`fetch-depth: 0`), not just the working tree (SC-10).

**The gate was verified to fail:** a repository with a planted private key and with
real-format AWS key material both returned exit 1. 

A warning worth carrying forward: piping a scanner into `tail` reports the exit
status of `tail`, so it looks green while the scanner failed. That mistake was made
while writing this document and is recorded in the workflow header so the next
person does not repeat it.

### 7. SBOM — `Implemented`, `Tested` locally

Generated with **`trivy fs --format cyclonedx`**.

Why trivy rather than the alternatives:

| Option | Verdict |
| --- | --- |
| `syft` | Not installed, and installing a global tool needs approval. |
| `cargo cyclonedx` | Not installed either; would be a second toolchain to pin for one artefact. |
| `trivy image --format cyclonedx` | Right for a built image, but no Dockerfile exists in either service, so there is no image. |
| **`trivy fs --format cyclonedx`** | **Chosen.** The scanner is already required for SC-05, so this adds no tool, no second database and no second thing to pin. |

The output is real and was inspected, not assumed: CycloneDX 1.6, 183 components for
`aegis-api` and 320 for the `aegis-shipment` workspace, both read from `Cargo.lock`.
The artefact is uploaded with `retention-days: 30` and `if-no-files-found: error`, so
a silently empty SBOM fails the job rather than uploading nothing.

**Not tested:** the upload step, the image SBOM path, and SBOM retention.

### 8. Integration tests against real dependencies — `Implemented`, not `Tested` in CI

The `aegis-shipment` workflow runs a real PostgreSQL 17 and a real NATS 2.11 as
service containers, both pinned by index digest rather than tag, and applies the
migrations in the documented order. Locally the suite has been run before
(39 tests passing without the `integration` feature); the *CI job* has never run,
and the service container wiring, ports and migration order are unexercised.

### 9. Image scan — `Implemented`, `Deferred` in practice

`image-scan` is conditional on `hashFiles('Dockerfile') != ''`. Neither service has
a Dockerfile, so the job does not run. There is no image, so there is nothing to
scan and nothing to sign.

## What is deferred, and why

| Control | Label | Reason |
| --- | --- | --- |
| SC-06 images signed, identity recorded | **Deferred** | `cosign` is not installed and installing it needs its own approval. `AEGIS-056` is `Awaiting approval`. |
| SC-07 admission rejects unsigned images | **Deferred** | Depends on SC-06. Nothing is signed, so there is no signature to verify; a policy that rejects every image is not the control described. |
| SC-09 base images pinned by digest | **Deferred** | No Dockerfile exists. The service images that *are* used (PostgreSQL, NATS) are digest-pinned. |
| PROC-01/02 review enforcement | **Deferred (verified impossible on Free)** | GitHub Free refuses rulesets and branch protection on private repositories (403). |

### Signing is not implemented. It is not "audit-only".

ADR-0007 rule 3 specifies keyless signing through the CI workflow identity, verified
at admission by Kyverno `verifyImages`. None of that exists:

- no `cosign`, and no approval to install it;
- no CI identity, because no workflow has run;
- no image, because there is no Dockerfile;
- no admission controller, because no cluster exists yet.

Both workflows contain a `sign` job that is **disabled with a literal `if: false`**.
A literal, not a repository variable, so enabling it requires a reviewed code change
rather than a settings edit nobody sees. The job's only step would fail loudly by
design.

**No signature has been produced, and none is claimed.** An earlier draft of
ADR-0007's acceptance note described rule 4 as "audit-only"; that wording is weaker
than the truth. A control in audit mode observes and reports. Signing here cannot
observe anything, because there is nothing to observe. `Deferred` with a named
blocking approval is the accurate label, and `CONTROL_MATRIX.md` records SC-06 and
SC-07 that way.

## What is not applicable

| Control | Label | Reason |
| --- | --- | --- |
| SOC 2 / ISO 27001 / SLSA level attestation | **Not applicable** | No attestation body, no certificate, no claim. ADR-0007 and the control matrix map to SLSA and NIST SSDF for learning only. |
| Runtime image scanning by an admission webhook | **Not applicable** | There is no cluster, so no admission path exists to hook. |

## Summary table

| ID | Control | Label | Evidence exists? |
| --- | --- | --- | --- |
| SC-01 | Actions pinned by commit SHA | Implemented | yes, mechanically checked |
| SC-02 | Least-privilege permissions per job | Implemented | yes, parsed from the YAML |
| SC-03 | No secrets to fork PRs | Implemented, not tested | construction only |
| SC-04 | SBOM per build | Implemented | locally, 183 and 320 components |
| SC-05 | Scan gate HIGH/CRITICAL | Implemented | locally, both directions |
| SC-06 | Images signed | **Deferred** | none. Not implemented. |
| SC-07 | Admission rejects unapproved images | **Deferred** | none |
| SC-08 | Images referenced by digest only | Deferred | depends on an image existing |
| SC-09 | Base images pinned by digest | Deferred for services | service containers are pinned |
| SC-10 | Gitleaks over history | Implemented | locally, both directions |

No row in this table is `Tested` in the sense R-012 means, because no workflow has
executed. The "evidence exists" column says what a person ran by hand, which is
weaker than a pipeline run and is labelled that way.

## The next actions that would move a row

1. Register a runner, or push and let GitHub run the workflows, then record the
   run URL against each row. Only then does any row become `Tested`.
2. Push `aegis-project` with `contracts/` so the contract-pin CI route can run.
3. Decide `AEGIS-056`: approve `cosign` installation or record signing as dropped.
4. Add Dependabot or Renovate for the action pins, so a pin does not rot in place.
5. Add a Dockerfile, which unblocks `image-scan`, SC-09 for services and SC-08.
