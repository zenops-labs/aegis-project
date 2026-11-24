# Source log

**Rule:** every material technical claim must have a row here with URL, access date, version and what it establishes. Search results are discovery, not proof.

Accessed: **2026-11-24** unless stated.

## Primary sources verified in G0

| # | Source | Version / date | Establishes | Still untested |
| --- | --- | --- | --- | --- |
| S-01 | https://aws.amazon.com/about-aws/whats-new/2026/11/aws-emulator-now-available/ | posted 2026-11-11 | AWS Emulator exists, is official, needs no AWS account, returns 501 for unimplemented operations, keeps state in memory, has no additional fee, is CC0-1.0 | Actual behaviour on this machine |
| S-02 | https://docs.aws.amazon.com/emulator/latest/userguide/fidelity.html | accessed 2026-11-24 | Fidelity is measured per service from published tests; control-plane fidelity is closest; data-plane and IaC-tool support "varies by service"; unimplemented operations return 501 | Per-service scores for our operation set |
| S-03 | https://github.com/aws/aws-emulator | `main`, `v1.0.603` (2026-11-24) | README: no prebuilt image, Linux-only source builds, macOS/Windows via Docker, HTTPS 127.0.0.1:9297 self-signed, telemetry on by default, "don't use … to test security", CC0-1.0 with Apache-2.0 `vendor/` | Local install |
| S-04 | https://docs.aws.amazon.com/emulator/latest/userguide/getting-started-docker.html | accessed 2026-11-24 | Dockerfile-based install, `aws-emulator-aarch64.rpm` for Apple Silicon, `--memory=2g` guidance, `EMULATOR_LISTENER_PORT_RANGE` for resource endpoints | Build and run |
| S-05 | https://docs.aws.amazon.com/emulator/latest/userguide/check-project.html | accessed 2026-11-24 | Recommended method for deciding whether a project can rely on the emulator: list operations, check the fidelity manifest, check scores, then test | — |
| S-06 | https://github.com/aws/aws-emulator/blob/main/issues/things-that-do-not-work/20261022T193451Z-ec2-createsubnet-stub.md | issue filed against commit `17f1613` | EC2 `CreateSubnet` returns 501 and persists nothing | Whether newer commits implement it |
| S-07 | https://github.com/aws/aws-emulator/blob/main/issues/things-that-do-not-work/20261115T110546Z-ecr-eks-logs-eks-the-served-cluster-kubernetes-api-exposes-no.md | issue filed against commit `f7526cb` | The emulated EKS cluster's Kubernetes API serves no OpenAPI discovery document, so `kubectl apply` fails validation | Whether `--validate=false` proceed far enough to be useful |
| S-08 | https://github.com/aws/aws-emulator/blob/main/issues/things-that-do-not-work/20261117T065015Z-ec2-ipam-pool-allocation-and-createvpc-provisioning-diverge.md | issue filed against commit `688abb9` | `CreateVpc` provisioning diverges from AWS on the IPAM path | — |
| S-09 | GitHub API `repos/aws/aws-emulator` | 2026-11-24 | 10,030 stars, licence `CC0-1.0`, created 2026-09-11, active | — |
| S-10 | https://aws.amazon.com/eks/pricing/ | accessed 2026-11-24 | EKS standard support **$0.10 per cluster per hour**; extended support **$0.60** ($0.50 surcharge); Provisioned Control Plane and Auto Mode are separate charges | All other service prices in the estimate |
| S-11 | https://docs.github.com/en/get-started/learning-about-github/githubs-plans | accessed 2026-11-24 | GitHub Free for organizations: private repositories get "a limited feature set"; protected branches, required reviewers and code owners are paid (Team/Enterprise) features | — |
| S-12 | https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-rulesets/about-rulesets | accessed 2026-11-24 | Rulesets: up to 75 per repository; organisation-wide rulesets require Team or Enterprise | — |
| S-12b | `gh api -X POST repos/zenops-labs/aegis-project/rulesets` and `-X PUT …/branches/main/protection` | 2026-11-24 | **Verified:** both return 403 "Upgrade to GitHub Pro or make this repository public to enable this feature." on a private repository on the Free plan | — |
| S-13 | https://www.apache.org/licenses/LICENSE-2.0.txt | accessed 2026-11-24 | Canonical Apache-2.0 text used unmodified for `LICENSE` | — |
| S-14 | `gh --version`, `gh auth status`, `gh api user`, `gh api orgs/zenops-labs` | 2026-11-24 | CLI 2.96.0, identity `WarunaUdara`, token scopes `gist read:org repo workflow`, org `zenops-labs` on the **Free** plan, admin membership, 0 repositories | Org billing and policies beyond the API response |
| S-15 | local `go version`; `/opt/homebrew/Cellar/go/1.26.1/LICENSE` | go1.26.1 darwin/arm64, installed 2026-11-24 | Toolchain for repository tooling (D-109). Licence **BSD-3-Clause**, read from the installed licence file | Nothing: version and licence observed locally |
| S-16 | `go.yaml.in/yaml/v3` v3.0.6, vendored at `tools/validate/vendor/`, licence file read after `go mod vendor` | v3.0.6, 2026-11-24 | The validator's only third-party dependency. Licence **dual MIT / Apache-2.0**. Vendored so `make validate` needs no network | Transitive risk: none, the module has no other dependencies |

## Sources not yet consulted (blocking research tasks)

| Topic | Needed for | Task |
| --- | --- | --- |
| EKS supported Kubernetes versions and standard-support dates | cloud design, version pin | AEGIS-030 |
| EKS Pod Identity vs IRSA current guidance | identity ADR | AEGIS-031 |
| VPC CNI network policy support and EKS add-on versions | network policy ADR | AEGIS-031 |
| Gateway API / AWS Load Balancer Controller current releases | ingress ADR-0006 | AEGIS-032 |
| Argo CD vs Flux current releases, Helm chart values and CRDs | delivery ADR-0005 | AEGIS-033 |
| Kyverno vs Gatekeeper current releases and policy syntax | policy ADR | AEGIS-033 |
| NATS JetStream Helm chart, Valkey Helm chart, PostgreSQL Helm chart | local stack | AEGIS-034 |
| k3d and kind behaviour on macOS arm64 and Windows/WSL2 | local stack | AEGIS-034 |
| OpenTofu AWS provider version and module versions | infrastructure | AEGIS-035 |
| Current AWS prices: EC2, RDS, EBS, ECR, NAT, ELB, IPv4, CloudWatch | cost model | AEGIS-036 |
| Trivy, Syft, Cosign, Gitleaks current releases and licence | supply chain | AEGIS-033 |

## Anti-patterns to avoid

- Quoting a version from memory. Every version comes from a release page or a local command with the output recorded.
- Treating a vendor blog as a specification.
- Copying a command from a third-party document without checking it against official docs and this project's constraints.
- Recording "latest" as a version.
