# AEGIS-061 — Local k3d cluster with Cilium, and what it measures

**Status:** Verified for the cluster and CNI. **One defect found in the existing
`aegis-gitops` network policy manifests, not fixed here.**
**Date:** 2026-11-25. **Phase:** G2.
**Specification:** ADR-0009 (Cilium as CNI, eBPF datapath, Hubble flows).
**Next action:** decide the DNS finding in §7; the manifests are owned by
`aegis-gitops` and were not modified.

## 1. What was built

| Piece | Where | Pinned to |
| --- | --- | --- |
| Cluster creation | `aegis-gitops/scripts/cluster-up.sh` | k3s `v1.35.5-k3s1` by tag **and** index digest `sha256:2074403abe1bded11ef3dde09d457e13be8e0b64c218b1c4f8269b4565cfbc65` |
| CNI verification | `aegis-gitops/scripts/verify-cni.sh` | — |
| Cilium values | `aegis-gitops/infra/local/cilium/values.yaml` | chart **1.20.5**, appVersion 1.20.5 |
| Memory probe (read-only) | `$HOME/aegis-hubble-probe` (scratch, not committed) | Cilium Go module `v1.20.5` |

**Why the cluster lives in `aegis-gitops` and not `aegis-project`:** it operates
on that repository's own values and manifests, and `aegis-project`'s Makefile
is limited by its own header to planning, validation and preflight.

**Chart provenance:** repository `https://helm.cilium.io/`, chart `cilium`
version `1.20.5`, appVersion `1.20.5`, licence Apache-2.0, index read
**2026-11-25**. Cross-checked against `helm show chart`. An OCI reference
(`oci://quay.io/cilium/charts/cilium`) and cosign-signed digests exist and are
the stronger pin; `cosign` is not installed, so verification could not be
done and the plain repository pin is what is used.

## 2. Cluster decisions

Disabled at creation, not deleted afterwards, because a component removed after
the fact leaves its CNI configuration and policy controller behind:

- `--flannel-backend=none` — Cilium is the only CNI.
- `--disable-network-policy` — Cilium is the only policy enforcer (ADR-0009 §1).
- `--disable=traefik`, `--disable=servicelb` — D-103; ADR-0006 is unaccepted, so
ingress stays an explicit decision and no LoadBalancer object exists.
- `--disable=local-storage` — no storage decision has been made.

**`kubeProxyReplacement` is `"true"`, not `"strict"`.** k3s ships its own
kube-proxy, and two independent service load balancers on one node is the same
class of error as two CNIs: each keeps its own NAT tables. `strict` refuses to
start when any kernel capability is missing, which is right in production and
wrong in a single-node lab where a readable failure matters more than a refusal
to schedule. With no kube-proxy, `k8sServiceHost` must be set explicitly or the
agent cannot reach the API server; it is taken from the node's InternalIP, not
from the kubeconfig (whose server is `127.0.0.1:6550`, the host loopback
forwarded into the node — correct on one node by accident only).

## 3. Measured memory

Two readings measure different things and both are given, because conflating
them overstates the footprint.

### Guest headroom (`/proc/meminfo` in the colima VM)

| Point | MemAvailable |
| --- | --- |
| No cluster at all | 7608888 kB = **7.26 GiB** of 7.74 GiB |
| Cluster + Cilium + Hubble + CoreDNS + metrics-server | not captured in isolation (see §6) |
| All of the above **plus** Argo CD, Prometheus, kube-state-metrics | 6031244 kB = **5.75 GiB** |

Much of the difference is page cache, not resident cost, which is why the
second reading below is the one to plan with.

### What the workloads actually hold

`docker stats` attributes the container's working set, and `kubectl top nodes`
reports what the kubelet accounts:

| Reading | Value |
| --- | --- |
| `k3d-aegis-server-0` (the whole node) | **1.759 GiB / 7.738 GiB (23%)** |
| `k3d-aegis-serverlb` | 7.5 MiB |
| `k3d-aegis-tools` | 2.7 MiB |
| `kubectl top nodes` | 207m CPU (5%), **1800Mi** memory (22%) |

Per pod at the time of measurement:

| Namespace | Pod | Memory |
| --- | --- | --- |
| kube-system | cilium (agent) | 209Mi |
| kube-system | cilium-operator | 41Mi |
| kube-system | coredns | 12Mi |
| kube-system | hubble-relay | 10Mi |
| kube-system | hubble-ui | 12Mi |
| kube-system | metrics-server | 18Mi |
| argocd | server / repo / appset / controller / redis | 45 / 24 / 33 / 27 / 5 Mi |
| aegis-platform | prometheus | 21Mi |

**The number to plan with: Cilium plus Hubble plus CoreDNS plus metrics-server
plus k3s is about 310 MiB of accounted pod memory inside a roughly 1.76 GiB node
container.** The remainder is the k3s control plane, containerd and the guest's
own overhead — it belongs to Kubernetes, not to Cilium, and it does not grow
when more workloads are added.

**Does it fit in 7.74 GiB?** Yes, with room: at the reading above the guest had
5.75 GiB available. The honest ceiling is not memory but the **4 vCPU** the
guest has, which Cilium's agent competes for at 32m idle and up to 1000m under
policy reload. Three more stacks (Loki, Tempo, Grafana, OTel, Kyverno) have not
been measured and no claim is made that they fit.

This matches the owner's independent measurement on the same cluster
(1.4 GiB node container, 1429Mi from `kubectl top nodes`, 6106 MiB guest
available). The small differences are elapsed time and measurement point, not
disagreement.

## 4. Verification actually run

| Check | Command | Result |
| --- | --- | --- |
| Node Ready | `kubectl get nodes` | `k3d-aegis-server-0 Ready control-plane v1.35.5+k3s1`, InternalIP 172.22.0.3, exit 0 |
| CoreDNS + Cilium running | `kubectl -n kube-system get pods` | cilium 1/1, cilium-operator 1/1, coredns 1/1, hubble-relay 1/1, hubble-ui 2/2, all Running |
| Creation is idempotent | `./scripts/cluster-up.sh` twice | both exit 0; second run printed "cluster aegis already exists; leaving it alone", Helm went to revision 2 |
| Only Cilium is the CNI | `./scripts/verify-cni.sh` | exit 0, 12 checks, including `05-cilium.conflist` as the only file in `/etc/cni/net.d` |
| That check can fail | applied an Ingress, re-ran | exit 1, reported the Ingress; after deleting it, exit 0 |
| Same-namespace pod-to-pod | busybox in nettest-b to probe on :8080 | server logged `accepted` 3x |
| Cross-namespace **without** policy | nettest-a to nettest-b | server `accepted` delta = 1 |

## 5. The cross-namespace denial — both observations required

Default-deny applied to `nettest-b`, then the client attempted the connection.

**Client side:** `client-exit=1`, `wget: download timed out`, and the server's
`accepted` count did not move (delta = 0).

**Hubble side.** The Hubble CLI is absent and was not installed. The relay's
gRPC API was queried with a 30-line Go client built against Cilium's own proto
definitions, reached through
`kubectl -n kube-system port-forward svc/hubble-relay 14245:80`:

```
17:14:52.973  DROPPED  nettest-a/xns-denied -> nettest-b/probe-server
             10.42.0.190:34934 -> 10.42.0.160:8080  POLICY_DENIED
```

**Allow-rule reversal, proving the control can be removed:**

| Step | Client | Server accepted | Hubble verdict |
| --- | --- | --- | --- |
| default-deny only | exit 1, timeout | delta 0 | `DROPPED` `POLICY_DENIED` |
| `allow-from-nettest-a` added | exit 1 (probe writes no HTTP response) | **delta 1** | `FORWARDED` |
| allow rule deleted | exit 1, timeout | **delta 0** | `DROPPED` `POLICY_DENIED` |

The client exit code is not the signal in the middle row: the probe writes a
short reply and closes, so wget reports a truncated download even when the
connection was accepted. The server's accept count and the Hubble verdict are
the evidence.

## 6. The existing `aegis-gitops` policies are enforced by Cilium

`kubectl apply -k overlays/{dev,staging,prod-sim}` — all exit 0, all three
namespaces and their six NetworkPolicies present. Nothing was modified.

- A pod in `nettest-a` connecting to a pod in `aegis-dev` was refused, and
  Hubble showed `DROPPED` / `POLICY_DENIED` to `aegis-dev/policy-server:8080`.
  The committed `default-deny-all` is enforced, not ignored.
- Cilium's realised policy for an `aegis-dev` endpoint lists every committed
  rule by name: `allow-egress-dns`, `allow-egress-telemetry`,
  `allow-egress-postgres`, `allow-egress-nats`, `allow-egress-valkey`.
- Pod Security Standards `restricted` is enforced: `kubectl run` was **refused**
  in `aegis-dev` for lacking `allowPrivilegeEscalation=false`, capability drops
  and a seccomp profile, until a compliant manifest was used.

## 7. Defect found in the committed DNS policy, **not fixed**

The `allow-egress-dns` rule matches the `kube-system` *namespace* and permits
UDP/TCP 53. Cilium compiles exactly that. But with the rule in force:

| Destination | Result |
| --- | --- |
| DNS **pod IP** `10.42.0.1:53` UDP | **answers** (NXDOMAIN from CoreDNS) |
| DNS **ClusterIP** `10.43.0.10:53` UDP | **timeout** |

And in Hubble the ClusterIP attempt is `DROPPED` / `POLICY_DENIED` from
`10.42.0.10:0 -> 10.43.0.10:0` — port 0, destination identity unresolved — while
the pod-IP attempt is `FORWARDED`. A pod in a namespace with **no** policy at
all reaches the ClusterIP fine, so CoreDNS and service routing are healthy.

An `ipBlock` rule naming `10.43.0.10/32` as the destination made the same UDP
lookup succeed, which isolates the cause: **the namespace-selector form of the
rule does not admit traffic addressed to the DNS ClusterIP once policy is
enforced on the pod.**

Reproduced on the final, committed Cilium configuration (`bpf-lb-sock=false`).
Enabling `socketLB.enabled=true` did not fix it and was reverted, so the values
file matches what was measured.

**Consequence:** any pod under policy resolves names only if it happens to use
the DNS pod IP. `nettest-a`-style pods are fine; pods in `aegis-dev`,
`aegis-staging`, `aegis-prod-sim` and `aegis-platform` will see DNS timeouts
that surface as "connection refused" or "no such host" in application logs.
That is a fail-closed failure, not a security hole, but it will be misread as
a broken workload.

**Not fixed here.** `aegis-gitops/base/network/10-allow-dns.yaml` was declared
off-limits for this task. The repair is either a `CiliumNetworkPolicy` with a
`toCIDR` for the `kube-dns` ClusterIP, or Cilium's DNS proxy, and it needs a
decision and a contract-level review.

## 8. Not run

- `shellcheck` — not installed; `bash -n` only.
- Hubble CLI — not installed and not installed; the relay API was used instead.
- `cosign` verification of the Cilium chart — not installed.
- `kubeconform` validation of rendered manifests — not installed; `helm template`
  exit 0 and the chart's own schema check were used.
- No load or failure experiment. No cloud resource. No Ingress or Gateway.
- The memory reading for "cluster + Cilium only" was not captured before Argo CD
  and Prometheus arrived; the §3 figures are the settled-state ones.
