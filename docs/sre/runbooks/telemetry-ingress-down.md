# Runbook — telemetry ingress down

**Status:** `Draft`. Never rehearsed. Do not present as tested.
**Severity:** SEV1
**Alert:** `TelemetryIngressDown` — Prometheus cannot scrape the OpenTelemetry Collector for 5 minutes.

## What the alert means

Everything an application emits — traces, metrics and logs — travels through one
collector (ADR-0010 decision 5). When it is down or unscrapeable, the dashboards
do not go red. They **stop updating** and keep showing the last values, which a
reader reasonably interprets as "the system is quiet".

This alert exists so that blindness is loud. It is the one alert whose meaning is
"do not trust the other alerts right now".

## Confirm it, do not trust it

```bash
# 1. Is the collector running, and how many times has it restarted?
kubectl get pods -n aegis-platform -l app.kubernetes.io/name=otel-collector
kubectl describe pod -n aegis-platform -l app.kubernetes.io/name=otel-collector \
  | grep -A10 Events

# 2. Would the collector accept a config, or is the config itself the fault?
kubectl logs -n aegis-platform deploy/otel-collector --tail=100

# 3. Is the scrape failing, or is the pod gone? These are different faults.
kubectl get endpoints -n aegis-platform otel-collector
kubectl exec -n aegis-platform deploy/prometheus -- \
  promtool query instant http://localhost:9090 'up{job="kubernetes-pods", pod=~"otel-collector.*"}'
```

## Diagnose

| Observation | Likely cause | Then |
| --- | --- | --- |
| Pod `CrashLoopBackOff`, log shows a config parse error | the collector config is invalid | fix in Git; `verify-observability.sh` checks structure but not every processor field |
| Pod `Running`, `/health/status` failing | a backend is unreachable and the limiter has wedged | check Loki, Tempo and Prometheus reachability from the pod |
| Endpoints empty | the `Service` selector does not match the pod labels | this is the rename the repository warns about: fix the label, not the Service name |
| `up == 0` but pod Running | Prometheus cannot reach the port, likely a NetworkPolicy | check `allow-ingress-*`; a default-deny with a missing allow looks exactly like this |
| Pod evicted | the emptyDir or memory limit was exceeded | check for `Evicted`; the collector's `memory_limiter` should shed before this |
| Everything else also down | node pressure | the collector is the first casualty of memory pressure on this guest; check node availability |

## The name is load-bearing

The three environment namespaces allow egress on 4317/4318 to pods labelled
`app.kubernetes.io/name: otel-collector` in `aegis-platform`, at service name
`otel-collector`. Renaming either side denies all telemetry egress, and the
symptom is silence rather than errors. `tools/verify-observability.sh` asserts
this contract, but only a cluster test proves the packet path.

## Mitigate

1. **Fix the config** if it is invalid. The collector is stateless apart from its
   buffers, so a restart is safe; the data in flight is lost and that is accepted.
2. **Restore the NetworkPolicy allow** if the pod is up but unscrapeable.
3. **If the cause is node memory pressure**, restore the collector last. Bringing
   it up first adds a consumer to a node that is already out of memory and delays
   the recovery of whatever evicted it.

## Verify recovery

`up{job="kubernetes-pods", pod=~"otel-collector.*"} == 1`, a fresh span appears in
Tempo for a new request, and the `platform-health` dashboard's "Telemetry ingress
scrape" panel returns to 1.

The stronger check: send one request and confirm it appears as a trace **and** as
a log line carrying the same trace id. That is the ADR-0010 acceptance test.

## Follow-up

- How long were the dashboards stale? Anyone who read them in that window drew a
  wrong conclusion; say so in the incident record.
- Add an alert for "telemetry volume dropped to zero" so a backed-up pipeline
  that is up but receiving nothing is also visible.
