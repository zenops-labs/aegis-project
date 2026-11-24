# Compatibility and preflight

**Status:** Partial. The macOS machine is verified. The two Windows machines are **Not run**. Container ecosystem versions are **Unknown**.

## 1. Machine 1 — macOS (verified 2026-11-24)

| Property | Value | Command |
| --- | --- | --- |
| OS | macOS 27.0.1 (build 26A434) | `sw_vers` |
| Architecture | arm64 | `uname -m` |
| CPU | Apple M4, 10 cores | `sysctl -n machdep.cpu.brand_string`, `hw.ncpu` |
| Memory | 16 GB | `sysctl -n hw.memsize` |
| Free disk | ~106 GiB | `df -h /` |
| Container runtime | Docker CLI 29.7.2; server 29.5.2 via **colima** (4 CPU, 7.7 GiB, aarch64) — running | `docker info` |
| kubectl | v1.36.3, Kustomize v5.8.1 | `kubectl version --client` |
| k3d | v5.9.0 | `k3d version` |
| kind | 0.33.0 | `kind version` |
| Helm | v4.2.3 | `helm version --short` |
| OpenTofu | v1.12.5 | `tofu version` |
| Rust | 1.97.1 | `rustc --version`, `cargo --version` |
| Go | 1.26.1 darwin/arm64 | `go version` — runs repository tooling (D-109) |
| Ruby | 2.6.10, system | **Deliberately unused.** End-of-life since 2021 and unpatched; nothing in this project may depend on it |
| Bun / Node / Python | 1.4.2 / v22.23.1 / 3.14.3 | — |
| k6 | v1.5.0 | `k6 version` |
| Trivy | 0.70.0 | `trivy --version` |
| Gitleaks | 8.30.1 | `gitleaks version` |
| gh | 2.96.0, authenticated | `gh auth status` |
| Missing | `aws`, `cosign`, `syft`, `argocd`, `flux`, `terraform`, `kustomize` (standalone), `docker compose` is present via the plugin | `command -v` |

**Resolved during G0:** Docker is provided by colima (`colima start --cpu 4 --memory 8 --disk 60`). Verified running with 4 CPU / 7.7 GiB / aarch64, and `public.ecr.aws/amazonlinux/amazonlinux:2023-minimal` pulls and runs as arm64.

**Remaining gap:** a colima start warning was observed — `failed to set up forwarding tcp port 53 … address already in use`. It is reported as negligible when something else already forwards DNS, but it should be checked before assuming DNS inside containers resolves reliably. Not investigated further.

## 2. Machines 2 and 3 — Windows (not verified)

Unknown: architecture (x64 vs arm64), Windows build, WSL2 presence and version, Docker Desktop backend (WSL2 vs Hyper-V), free disk, whether the team can install CLI tools, corporate policy restrictions.

Required output from each participant: the contents of `scripts/preflight.ps1`.

Until that exists, the plan must not assume a shared experience. The **lite profile** in `docs/architecture/LOCAL_STACK.md` exists for this reason, and day 1 must include a fallback where a participant pairs with someone whose machine works.

## 3. Version pinning policy

1. Pin everything: Kubernetes version, each Helm chart version, each container image by digest, each CLI version, each GitHub Action by commit SHA.
2. Record the pinned set in `coordination/repositories.yaml` (cross-repo tested combination) and in each repository's own lockfile or values file.
3. Never pin by "latest". Never silently upgrade.
4. Before pinning, check: liveness of the project, latest release date, licence, known critical CVEs, ARM64 image availability, and Kubernetes version support skew.
5. Kubernetes skew rule: components must stay within the supported version skew of the API server; add-ons must declare supported versions.

## 4. Known compatibility risks

| Risk | Why it matters | Mitigation |
| --- | --- | --- |
| Docker Desktop/colima on macOS arm64 vs k3s networking | k3d needs the VM to forward ports and allow privileged containers | Test cluster creation first, before building anything on it |
| Windows laptops with 16 GB and WSL2 | Windows + WSL2 + Docker + a 4–6 GiB cluster can exhaust memory | Lite profile; measure before adding Argo CD and the observability stack |
| Helm v4 vs charts written for v3 | Helm 4 is installed; some charts declare `apiVersion: v2` compatibility | Verify per chart; record the chart version tested |
| Argo CD / Kyverno CRDs vs Kubernetes version | CRD `apiextensions.k8s.io/v1` and removed APIs break installs | Read each chart's supported-version matrix before install |
| EKS add-on versions vs cluster version | add-ons have their own support matrix | Pin from the EKS add-on catalogue at provisioning time |
| `kubectl` 1.36 client vs older cluster | skew limits | Match the cluster version when the cloud lab exists |
| Multi-arch images | Apple Silicon will fail on amd64-only images | Verify each image's platforms before adopting |
| OpenTofu provider version drift | state incompatibility across provider majors | Pin provider constraints in every module |

## 5. Skew and support table to fill in

| Component | Pinned version | Supported until | Source | Status |
| --- | --- | --- | --- | --- |
| EKS Kubernetes | — | — | — | Not researched |
| k3s (via k3d) | — | — | — | Not researched |
| Argo CD | — | — | — | Not researched |
| Kyverno | — | — | — | Not researched |
| NATS | — | — | — | Not researched |
| PostgreSQL | — | — | — | Not researched |
| Valkey | — | — | — | Not researched |
| OpenTofu AWS provider | — | — | — | Not researched |

Filling this table is task `AEGIS-030`…`AEGIS-036` in `coordination/tasks.yaml`. An empty cell is honest; a guessed version is not.
