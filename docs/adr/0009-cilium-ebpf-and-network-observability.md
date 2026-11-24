# ADR-0009 — Cilium as CNI, eBPF datapath and the network observability layer

- **Status:** Accepted
- **Date:** 2026-11-25
- **Deciders:** owner instruction, 2026-11-25 ("cilium, ebpf, like given technical things implemented")
- **Requirements:** R-011, R-012, R-013
- **Related:** ADR-0008 (environment isolation), ADR-0005 (controller), D-107 (this ADR lifts Cilium/Hubble from the deferred list)

## Context

D-107 deferred Cilium, Hubble and the service-mesh category out of the four-day milestone. The owner has since required production-grade networking and observability, explicitly naming Cilium and eBPF. This ADR records the reversal and its limits.

The measured constraint is real: a 16 GB Apple-silicon laptop running colima with a 4 CPU / 7.74 GiB guest (verified via `docker info`), arm64, virtiofs. k3d v5.9.0 already runs a k3s control plane (default v1.35.5-k3s1), CoreDNS and Traefik. Adding a CNI, a GitOps controller, a policy engine, Prometheus, Grafana, Loki and Tempo to that guest will exceed it if the components are not bounded and staged.

## Decision

1. **Cilium replaces the default k3s CNI** in the k3d cluster, created with `--flannel-backend=none` and the k3s network-policy controller disabled. Two CNI plugins enforcing policy is the same category of error as two reconcilers.
2. **Cilium enforces policy, not Kubernetes NetworkPolicy alone.** The `CiliumNetworkPolicy` resources carry the default-deny and explicit allows that ADR-0008 specifies. The Kubernetes `NetworkPolicy` objects already committed in `aegis-gitops/base/network/` remain valid and are honoured by Cilium's NetworkPolicy support, so this ADR does not invalidate them and they must not be rewritten.
3. **Hubble is enabled** for flow visibility (`hubble.relay`, `hubble.ui`), exposed by `port-forward` only — never by Ingress, because ADR-0006 is still unaccepted.
4. **L7 policy is not enabled in this milestone.** L7 parsing has a real CPU and memory cost and the milestone has no L7 requirement. It is named here so that its absence is a recorded decision, not an oversight.
5. **eBPF is used for observability, not for a custom program.** No bespoke eBPF bytecode is written. The claim this project can defend is "we operated an eBPF datapath and read its flow data", never "we wrote eBPF".

## Consequences

**Positive**

- Network policy enforcement and flow observability come from one component instead of two disjoint stacks.
- Hubble answers what `kubectl` cannot: which pod talked to which, on what port, and whether it was allowed.
- Dropped-flow visibility makes the default-deny demonstration in AEGIS-058 a real observation rather than an assertion.

**Negative**

- Cilium is the single largest memory consumer added by this ADR. If the guest runs out, everything else degrades. It is therefore installed first and measured before the next component is added.
- Replacing the CNI requires recreating the cluster; there is no in-place migration from flannel on this profile.
- Cilium's own CRDs add a mixed policy dialect alongside `NetworkPolicy`. Documented, not hidden.

## What this does not decide

Whether Cilium's service-mesh features (mutual authentication/mTLS, L7 traffic management) are used later. That is a separate value case; the mesh category stays deferred by D-107.

## Validation

A cross-namespace connection must be refused, and the refusal must appear as a dropped flow in Hubble — not merely as a client-side `Connection refused`. Both observations are required; one alone proves less than it appears to. The same check run with an allow rule added must succeed, proving the control can be turned off.

## Revisit trigger

- The target moves to real EKS and Cilium's ENI/datapath mode does not match the managed node configuration.
- Memory pressure makes the lite profile unusable, in which case Cilium's footprint is re-measured rather than the policy requirement dropped.
