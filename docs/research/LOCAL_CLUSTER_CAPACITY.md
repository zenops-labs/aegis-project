# Local cluster capacity — measured, not estimated

**Status:** `Verified` on 2026-11-25. Next action: re-measure whenever a component is added.
**Why this file exists:** the lite profile runs on a 16 GB laptop, and colima gives the guest only 7.74 GiB. Every architecture decision about how many components the platform can carry depends on this one number. An estimate would be a guess dressed as a budget.

## The guest

| Property | Value | How measured |
| --- | --- | --- |
| Guest total memory | 7923 MiB = **7.74 GiB** | `colima ssh -- free -m` |
| vCPU | 4 | `docker info` |
| Architecture | aarch64 (Apple silicon, M4) | `docker info` |
| Runtime | docker 29.5.2 via colima, virtiofs | `colima status` |
| Host | 16 GB MacBook Air | `docs/research/COMPATIBILITY.md` |

The guest does **not** have 16 GB. That distinction is the single easiest way to make a plan that cannot run.

## Measured footprint, 2026-11-25

State: k3s + Cilium + Hubble + CoreDNS + metrics-server, **plus** Prometheus and kube-state-metrics in `aegis-platform`, **plus** Argo CD with all five pods running.

| Measurement | Value |
| --- | --- |
| `k3d-aegis-server-0` container | **1.4 GiB / 7.738 GiB (18%)** |
| `kubectl top nodes` | 192m CPU (4%), 1429Mi memory (18%) |
| Guest used | 1817 MiB |
| Guest available | **6106 MiB = 5.96 GiB** |

So a cluster carrying a CNI, flow observability, a GitOps controller and the first slice of a monitoring stack costs roughly **1.8 GiB of 7.74 GiB**. There is headroom, but not unbounded headroom.

## What still has to fit

Loki, Tempo, Grafana, Alertmanager and the OTel Collector are not yet installed. Based on the observed cost of Prometheus and Argo CD, the remaining budget is credible but not generous. The order matters: install one, measure, then decide.

## A finding worth keeping

During the first install, Argo CD sat at `pending-install` for several minutes and `kube-state-metrics` crash-looped with `dial tcp 10.43.0.1:443: i/o timeout` against the API server. Both looked like defects. Neither was: a 219 MB image was pulling for 1m17s while the API server timed out under concurrent load. **Both self-healed.**

The lesson: on a constrained guest, a slow install and a broken install look identical from `helm list`. Before diagnosing a component as broken, check `kubectl describe pod` events for image pull duration and `kubectl top nodes` for saturation. Two agents nearly took destructive action over a slow image pull.

## Re-measure command

```bash
colima ssh -- free -m
docker stats --no-stream --format '{{.Name}}: {{.MemUsage}}'
kubectl top nodes
```
