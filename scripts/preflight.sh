#!/usr/bin/env bash
# Read-only preflight for a Project Aegis participant machine.
#
# Prints versions and capacity. Installs nothing, changes nothing, reads no
# credential file. Safe to run on a shared or work laptop.
#
# Usage: bash scripts/preflight.sh

set -u

have() { command -v "$1" >/dev/null 2>&1; }

# print one line: <label> <output of the given version command>
probe() {
  local label="$1"; shift
  local cmd="$1"; shift
  if have "$cmd"; then
    local out
    out="$("$cmd" "$@" 2>&1 | head -1)"
    printf '%-14s %s\n' "$label" "${out:-present}"
  else
    printf '%-14s MISSING\n' "$label"
  fi
}

section() { printf '\n== %s ==\n' "$1"; }

section "os and hardware"
printf '%-14s %s\n' "kernel" "$(uname -srm)"
if [[ "$(uname -s)" == "Darwin" ]]; then
  printf '%-14s %s\n' "macos" "$(sw_vers -productVersion)"
  printf '%-14s %s\n' "cpu" "$(sysctl -n machdep.cpu.brand_string)"
  printf '%-14s %s cores\n' "cores" "$(sysctl -n hw.ncpu)"
  membytes="$(sysctl -n hw.memsize)"
  printf '%-14s %s GB\n' "memory" "$((membytes / 1073741824))"
else
  printf '%-14s %s\n' "memory" "$(free -g | awk '/^Mem:/{print $2" GB"}')"
fi
printf '%-14s %s free of %s\n' "disk /" \
  "$(df -h / | awk 'NR==2{print $4}')" "$(df -h / | awk 'NR==2{print $2}')"

section "container runtime"
probe "docker cli" docker --version
if have docker && docker info >/dev/null 2>&1; then
  printf '%-14s %s\n' "docker srv" \
    "$(docker info --format '{{.ServerVersion}}, {{.NCPU}} cpu, {{.Architecture}}')"
  printf '%-14s %s GiB\n' "docker mem" \
    "$(docker info --format '{{.MemTotal}}' | awk '{printf "%d", $1/1073741824}')"
else
  printf '%-14s %s\n' "docker srv" "not running"
fi
if have colima; then
  printf '%-14s %s\n' "colima" "$(colima status 2>&1 | sed -n '1p' | grep -o 'is running.*' || echo stopped)"
fi

section "kubernetes"
probe "kubectl" kubectl version --client
probe "k3d" k3d version
probe "kind" kind version
probe "helm" helm version --short
probe "kustomize" kustomize version

section "build and iac"
probe "tofu" tofu version
probe "terraform" terraform version
probe "rustc" rustc --version
probe "cargo" cargo --version
probe "go" go version
probe "bun" bun --version
probe "node" node --version
probe "python3" python3 --version

section "security and delivery"
probe "trivy" trivy --version
probe "syft" syft version
probe "cosign" cosign version
probe "gitleaks" gitleaks version
probe "k6" k6 version
probe "gh" gh --version
probe "argocd" argocd version --client
probe "flux" flux --version
probe "aws" aws --version

section "windows"
if have wsl.exe; then
  printf '%-14s %s\n' "wsl" "present"
  wsl.exe --status 2>/dev/null | head -4
else
  printf '%-14s %s\n' "wsl" "n/a"
fi

printf '\nReport this whole output back to the team.\n'
printf 'Never paste credentials, tokens or account IDs into a report.\n'
