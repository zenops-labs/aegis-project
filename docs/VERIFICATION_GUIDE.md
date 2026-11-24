# Verification guide — how to see it working, and how to see it break

**Status:** `Draft`. Written 2026-11-25. Next action: run each check after AEGIS-070 to AEGIS-078 merge and record the result.
**Purpose:** a person who did not build this must be able to confirm it works, and confirm it fails when it should, without trusting a claim in a document.

Every check below is binary. It passes or it fails. "Looks right" is not a result.

---

## 0. Prerequisites

```bash
colima status                    # must be running
k3d version                      # v5.9.0
docker info --format '{{.MemTotal}}'   # expect ~7.9 GiB; this is the ceiling everything shares
```

If `docker info` fails, start colima first. Nothing below works without it.

---

## 1. The cluster is real

```bash
kubectl get nodes -o wide
kubectl get pods -A --field-selector status.phase!=Running
```

**Pass:** nodes `Ready`, and the second command returns nothing (or only Completed jobs).
**Fail:** any pod `Pending`, `CrashLoopBackOff` or `Error`. Read `kubectl describe pod <name> -n <ns>` before doing anything else.

Check Cilium is the CNI, not flannel:

```bash
kubectl -n kube-system get ds
kubectl -n kube-system exec ds/cilium -- cilium status --brief
```

**Pass:** a `cilium` daemonset exists and reports OK.
**Fail:** a `kube-flannel` daemonset exists. Two CNIs is a misconfiguration; recreate the cluster.

---

## 2. Network policy is enforced, and you can see the drop

This is the check that distinguishes real enforcement from YAML that nobody applies.

```bash
# 1. A pod in aegis-dev tries to reach a pod in aegis-staging
kubectl -n aegis-dev run probe --rm -it --image=curlimages/curl:8.11.1 --restart=Never \
  -- curl -m 5 http://aegis-api.aegis-staging.svc.cluster.local:8080/healthz
```

**Pass:** the curl fails AND Hubble shows a dropped flow:

```bash
kubectl -n kube-system port-forward ds/cilium 4244:4244 &
# or, if hubble CLI is available:
hubble observe --verdict DROPPED --last 20
```

**Fail:** curl succeeds — policy is not enforced. **Also fail:** curl fails but Hubble shows no drop — then something other than the policy is blocking, and you have not proven the control works. Both observations are required, per ADR-0009.

### Test it the other way
Temporarily add an allow rule, re-run, confirm it now succeeds, then revert. A control you cannot turn off is a control you have not tested.

---

## 3. The request path works

```bash
kubectl -n aegis-dev port-forward svc/aegis-api 8080:8080 &

# 1. No token — must be 401
curl -i http://localhost:8080/v1/shipments | head -1

# 2. Valid token — get one from the fixture generator
cargo run -p token-fixture -- --sub test-user
curl -i -H "Authorization: Bearer $TOKEN" http://localhost:8080/v1/shipments | head -1
```

**Pass:** `401` without a token, non-401 with one, and the 401 body contains **no** stack trace, no type name, no internal string — only a `code` and a `request_id`.

**Fail if the 401 body leaks anything.** Read the body, do not just read the status code.

### Idempotency
```bash
KEY=$(uuidgen)
curl -s -H "Authorization: Bearer $TOKEN" -H "Idempotency-Key: $KEY" \
  -d '{"reference":"R1","origin":"LHR1","destination":"NYC1"}' \
  http://localhost:8080/v1/shipments | jq -r .id
# send the identical request again
curl -s ... -H "Idempotency-Key: $KEY" ... | jq -r .id
```

**Pass:** both ids are identical. **Then confirm in the database** that there is exactly one row — an identical id in the response with two rows in the table is a bug, not a pass.

---

## 4. One request, one trace, three signals

This is the single most important check in this document. Everything else can be faked more easily than this.

```bash
# make a request and capture its trace id
TRACE=$(curl -s -H "Authorization: Bearer $TOKEN" http://localhost:8080/v1/shipments \
  -D- -o/dev/null | grep -i x-trace-id | cut -d' ' -f2 | tr -d '\r')
echo $TRACE
```

Then find that **same** id in all three:

```bash
# Tempo
curl -s "http://localhost:3200/api/traces/$TRACE" | jq '.batches | length'
# Loki
curl -sG http://localhost:3100/loki/api/v1/query --data-urlencode "query={namespace=\"aegis-dev\"} |= \"$TRACE\"" | jq '.data.result | length'
# Grafana: open Explore, paste the id
```

**Pass:** the trace exists in Tempo, at least one log line in Loki carries the id, and the trace spans **both** services (api → shipment), not just one.
**Fail:** the id is in one place only. That means propagation broke at a boundary, which is the most common real defect in this area.

---

## 5. A failure is visible without watching a screen

```bash
# 1. Stop the domain service
kubectl -n aegis-dev scale deploy/aegis-shipment --replicas=0

# 2. Expect 503 within the timeout, not a hang
curl -m 10 -i http://localhost:8080/v1/shipments -H "Authorization: Bearer $TOKEN" | head -1

# 3. The alert must fire on its own
curl -s http://localhost:9093/api/v2/alerts | jq '.[].labels.alertname'
```

**Pass:** a `503` within the deadline (not a 30s hang), and an alert present in Alertmanager whose `runbook_url` resolves to a real file.
**Fail:** the request hangs — the deadline is not propagated. **Fail:** no alert — the alerting path is decorative.

---

## 6. GitOps is real

```bash
argocd app list
argocd app get aegis-dev
```

**Pass:** `Synced` and `Healthy`.

### Drift must be detected

```bash
kubectl -n aegis-dev annotate deploy/aegis-api gitops-test=drift
argocd app get aegis-dev --refresh
```

**Pass:** status becomes `OutOfSync` while `selfHeal` has not yet reverted it, or it reverts within the sync window and the event is visible. Either way, drift was **detected**.

### Rollback must work

Note the current image digest, revert the last app commit, sync, confirm the previous digest is restored, and time it. Record the number. An untimed rollback is an opinion.

---

## 7. Policy actually denies

```bash
kubectl apply -f - <<'YAML'
apiVersion: v1
kind: Pod
metadata: {name: should-be-denied, namespace: aegis-dev}
spec:
  containers:
    - name: c
      image: nginx:latest
      securityContext: {privileged: true}
YAML
```

**Pass:** the apply is **refused** by Kyverno with a message naming the policy. **Fail:** it is created. If it is created, delete it and treat that as a real finding.

Repeat for: an image without a digest, and a container without limits. Each must be refused, and the refusal recorded verbatim.

---

## 8. Tests that catch regressions

```bash
# aegis-gitops
ruby tools/verify-overlays.rb                 # policy assertions on the manifests
bash tools/verify-observability.sh            # resource limits, digests, runbook urls

# aegis-api
cd aegis-api && cargo test                    # 59 tests

# aegis-shipment (needs real Postgres and NATS — see its tests/README.md)
cd aegis-shipment && cargo test --workspace --features integration -- --test-threads=1

# aegis-project
make validate && make validate-test
```

### Prove the tests can fail

A test suite that has never failed has not been tested. For each tool above, break one thing it claims to check and confirm it exits non-zero. Record what you broke and the exit code. `tools/verify-overlays.rb` was falsified this way on 2026-11-25 by patching in `nginx:latest` and deleting a liveness probe; it reported both and exited 1.

---

## 9. What cannot be verified here, and must not be claimed

| Claim | Status | Why |
| --- | --- | --- |
| "Runs on EKS" | **Not run** | No AWS account. Emulator returns 403 on `CreateCluster` |
| "Scales under load" | **Not run** | No load baseline yet; needs a cluster |
| "Recovers from node failure" | **Not run** | Single-node k3d has no other node |
| "Images are signed" | **Not run** | `cosign` not installed |
| "Production ready" | **Never claimable** | Single laptop, soft namespace isolation, no real data |

Anyone summarising this project must carry these five lines. They are the difference between a portfolio and a false claim.
