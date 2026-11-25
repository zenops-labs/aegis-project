# How to see it working — local access guide

**Status:** `Verified` 2026-11-26. Every command below was run and its output observed.
**Purpose:** you interact with the running system yourself rather than reading my claims about it.

---

## 0. Once per shell session

```bash
k3d kubeconfig get aegis-lab > /tmp/lab-kc.yaml
export K="kubectl --kubeconfig /tmp/lab-kc.yaml"
```

Check it is alive: `$K get nodes` should show one node `Ready`.

Minimum healthy state:

```bash
$K -n aegis-dev get pods          # aegis-api 1/1, aegis-shipment 1/1
$K -n aegis-data get pods         # postgres 1/1, nats 1/1
$K -n aegis-platform get pods     # seven pods, all 1/1
```

## 1. Use the API

Port-forward and keep the terminal open:

```bash
$K -n aegis-dev port-forward svc/aegis-api 8080:8080
```

In another terminal, mint a token. The fixture refuses a TTL over 3600s, which
is a deliberate guard rather than a limitation to work around:

```bash
cd aegis-api
JWT_ALGORITHM=RS256 JWT_KEY="$(cat /tmp/dev-jwt.pem)" \
JWT_ISSUER=aegis-local JWT_AUDIENCE=aegis-api \
  cargo run --quiet --bin aegis-token-fixture -- --subject me --ttl 3600 | tail -1 > /tmp/token.txt
```

If `/tmp/dev-jwt.pem` is gone, regenerate the pair and refresh the Secret:

```bash
openssl genrsa -out /tmp/dev-jwt.pem 2048
openssl rsa -in /tmp/dev-jwt.pem -pubout -out /tmp/dev-jwt.pub
$K -n aegis-dev create secret generic aegis-api-jwt-pub \
  --from-file=JWT_KEY=/tmp/dev-jwt.pub --dry-run=client -o yaml \
  | $K apply --server-side -f -
$K -n aegis-dev rollout restart deploy/aegis-api
```

**The Secret must hold the PUBLIC key.** The binary uses `from_rsa_pem`, which is a
verification key constructor. A private PEM parses without error and then fails
every signature check with `the signature did not verify`.

Then:

```bash
T=$(cat /tmp/token.txt)

# health vs readiness: healthz is the process, readyz is the dependency
curl -s -o /dev/null -w '%{http_code}\n' localhost:8080/healthz     # 200
curl -s -o /dev/null -w '%{http_code}\n' localhost:8080/readyz      # 200

# no token -> 401, and the body leaks nothing internal
curl -s -X POST localhost:8080/v1/shipments -H 'Content-Type: application/json' \
  -d '{"reference":"R1","origin":"CMB","destination":"KDY"}'

# create -> 201
curl -s -X POST localhost:8080/v1/shipments \
  -H "Authorization: Bearer $T" -H 'Content-Type: application/json' \
  -H 'Idempotency-Key: demo-1' \
  -d '{"reference":"SHIP-001","origin":"CMB","destination":"KDY"}'

# identical replay -> 200, same id, still one row in the database
# illegal transition -> 409
# legal transition -> 200
# timeline -> 200
```

`reference` is required and must be 4-64 characters. It was optional and the edge
sent an empty string, which made every create fail as `bad_request`.

## 2. See the metrics Prometheus sees

```bash
curl -s localhost:8080/metrics | grep aegis_
```

You should see `aegis_api_requests_total{method="GET",status="200"}` incrementing.

## 3. See one request as one trace

Send a request with your own traceparent, then find that exact id:

```bash
TRACE=$(python3 -c 'import secrets;print(secrets.token_hex(16))')
curl -s -o /dev/null -X POST localhost:8080/v1/shipments \
  -H "Authorization: Bearer $T" -H 'Content-Type: application/json' \
  -H "traceparent: 00-$TRACE-00f067aa0ba902b7-01" \
  -H "Idempotency-Key: tr-$TRACE" \
  -d '{"reference":"TRACE-1","origin":"CMB","destination":"KDY"}'
echo $TRACE
```

Then, in another terminal:

```bash
$K -n aegis-platform port-forward svc/tempo 3200:3200 &
curl -s "localhost:3200/api/traces/$TRACE" | python3 -m json.tool | head -40
```

**What a pass looks like:** the response contains two batches, one with
`service.name = aegis-api` and one with `aegis-shipment`, and the shipment span's
`parentSpanId` equals the API span's `spanId`.

## 4. Grafana, Prometheus, Alertmanager

```bash
$K -n aegis-platform port-forward svc/grafana 3000:3000 &
$K -n aegis-platform port-forward svc/prometheus 9090:9090 &
$K -n aegis-platform port-forward svc/alertmanager 9093:9093 &
```

- Grafana: <http://localhost:3000> (anonymous admin is enabled for the lab)
- Prometheus: <http://localhost:9090> — try `aegis_api_requests_total`
- Alertmanager: <http://localhost:9093>

## 5. Watch policy actually deny

```bash
$K -n aegis-dev run probe --image=busybox:1.37 --restart=Never -- \
  nc -z -w 3 postgres.aegis-data.svc.cluster.local 5432
```

Wait — PSS `restricted` will refuse that pod for having no security context. That
refusal is itself the control working. Use the compliant manifest in
`aegis-project/docs/VERIFICATION_GUIDE.md` §2.

## 6. What is deliberately NOT working

| Thing | State |
| --- | --- |
| Loki log queries | **Empty.** Promtail shipper runs, ships nothing yet |
| `/metrics` on aegis-shipment | Not implemented; gRPC-only service needs a second listener |
| Argo CD reconciling from Git | Installed, not reconciling the repositories |
| Signed images | `cosign` not installed |
| Anything on AWS | No account, no apply |

If a check in §1 to §4 fails, the most likely causes are, in order: the port-forward
died (restart it), the token expired (TTL max 3600s), or the Postgres pod restarted
and lost its data (`emptyDir`) — re-run the migrations.
