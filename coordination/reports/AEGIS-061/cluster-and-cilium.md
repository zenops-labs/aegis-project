# AEGIS-061 — cluster, Cilium, and network policy proven in both directions

**Status:** `Verified`, except where marked `Not run`. 2026-11-25.
**Environment:** k3d `aegis`, k3s `v1.35.5+k3s1`, Cilium chart `1.20.5`, colima guest 7.74 GiB.

## 1. Cilium is the only CNI

```
kubectl -n kube-system get ds
NAME     DESIRED   CURRENT   READY
cilium   1         1         1
```

No `kube-flannel`, no `traefik`, no `svclb` daemonset. `scripts/verify-cni.sh` exits 0 with twelve checks against the live cluster, including `--flannel-backend=none` and `--disable-network-policy` present in the running k3s process, and only `05-cilium.conflist` in `/etc/cni/net.d`.

## 2. Pod Security Standards refused an unsafe pod

This happened by accident and is the better evidence for it. A first attempt used `kubectl run` without a security context:

```
Error from server (Forbidden): pods "netprobe" is forbidden: violates PodSecurity
"restricted:latest": allowPrivilegeEscalation != false,
unrestricted capabilities, runAsNonRoot != true, seccompProfile
```

Admission refused it. The control is enforced, not merely declared.

## 3. Cross-namespace denial, proven at the network layer

A client in `aegis-dev` reached for a server in `aegis-staging`. A client-side failure alone proves nothing, so the Hubble verdict is the evidence.

**State A — default-deny on both sides:**

```
kubectl -n aegis-dev exec netprobe -- nc -w 5 -z 10.42.0.141 8080
BLOCKED

# hubble observe --from-pod aegis-dev/netprobe
aegis-dev/netprobe -> aegis-staging/netserver:8080 policy-verdict:none EGRESS DENIED
Policy denied DROPPED (TCP Flags: SYN)
```

**State B — egress allow added only:** still blocked, and the verdict moved:

```
INGRESS DENIED ... Policy denied DROPPED (TCP Flags: SYN)
```

That transition is the valuable part: it proves the egress rule took effect and that the destination's own default-deny is a **second independent control**, not a duplicate of the first.

**State C — both allows present:**

```
REACHED
# hubble
aegis-dev/netprobe -> aegis-staging/netserver:8080 to-endpoint FORWARDED (TCP Flags: RST)
```

**State D — allows removed:** `BLOCKED` again.

Four states, one variable changed at a time. The control is enforced, observable, and reversible. A control you cannot turn off is a control you have not tested.

## 4. What this proves, and what it does not

**Proves:** Cilium is the datapath; default-deny is enforced in both directions; the refusal is visible in flow data rather than inferred from a client error; the policy is removable.

**Does not prove:** anything about EKS, ENI mode, real IAM, or L7 policy. ADR-0009 point 5 stands: no bespoke eBPF was written. Layer 2 and Layer 3 remain unexercised.

## 5. Not run

- L7 policy — excluded by ADR-0009 point 4.
- Multi-node behaviour — the cluster is single-node; node failure is untestable here.
- Hubble UI — reachable by `port-forward` only; not exercised as a UI.

## 6. Defect found while verifying, and recorded rather than hidden

`aegis-platform` has a default-deny policy whose allow-list covers DNS, the OTel collector backends, Grafana datasources and Alertmanager — but **not the Kubernetes API server**. Prometheus and kube-state-metrics both need `10.43.0.1:443` to list and watch pods.

Observed:

```
kube-state-metrics: failed to communicate with apiserver:
  Get "https://10.43.0.1:443/version": dial tcp 10.43.0.1:443: i/o timeout
prometheus: Failed to watch *v1.Pod: dial tcp 10.43.0.1:443: i/o timeout
```

This is the *correct behaviour of a correct policy applied to an incomplete allow-list*. The policy is not wrong; the allow-list is missing a dependency. It matters because the failure presents as a slow, flapping monitoring stack rather than as a policy denial, which is the same confusion that made Argo CD look broken earlier.

**Fix (follow-up, not done here):** add an egress allow from `aegis-platform` to the API server. The clean form targets the `default/kubernetes` service or the cluster CIDR on 443, with a comment saying why monitoring agents are exempt from default-deny for control-plane access. This belongs to `AEGIS-063`, which owns that namespace's policies — not to the CNI workstream.

Do not widen `default-deny-all` to "fix" this. That would remove the control that just proved it works.
