# Deployment and operations

Use this guide to [deploy](#deploy), [operate](#operate-straw), and [troubleshoot](#troubleshoot) Straw.

## Deploy

### Choose a profile

| Profile | Required services/state | Choose when |
| --- | --- | --- |
| default | NATS only; no durable application state | one Control is sufficient and bodies fit inline limits |
| runtime administration | NATS + JetStream storage | runtime snapshots/history must survive Control restarts |
| receipts | NATS + shared object/record storage | request or response bodies exceed inline transport limits |
| HA Control | NATS + JetStream KV | multiple interchangeable Controls and failure fencing are required |

```mermaid
flowchart LR
  D["default<br/>NATS only"]
  D -->|+ JetStream storage| RA["runtime administration<br/>durable snapshots and history"]
  D -->|+ object/record storage| RC["receipts<br/>large request/response bodies"]
  D -->|+ JetStream KV| HA["HA Control<br/>interchangeable Controls"]
```

These are manual configuration choices applied to the single local or production Compose stack. Edit the one mounted
Control configuration and the relevant service settings together. Back up JetStream before admin-profile changes and
receipt records/objects before receipt-profile changes. HA coordination is expiring state and is not a backup authority.

### Local development

`make dev` is the supported starting point. It uses `deploy/local/docker-compose.yml` and starts exactly NATS,
Control, and one Egress worker.

Override occupied host ports without editing files:

```sh
STRAW_NATS_PORT=14222 \
STRAW_NATS_MONITOR_PORT=18222 \
STRAW_CONTROL_API_PORT=18080 \
STRAW_CONTROL_METRICS_PORT=19090 \
make dev
```

These variables affect host mappings only.

### Production pattern

`deploy/production` is an example to adapt, not a turnkey platform. It demonstrates authenticated NATS, a required
Control token, internal backend networking, loopback-bound public ports, health checks, read-only containers, and
independently scalable workers.

For runtime administration, set `runtime_admin.enabled` in `deploy/production/control.json`, set `STRAW_ADMIN_TOKEN`,
and enable JetStream with persistent storage in the production NATS service. Adapt NATS replication, snapshots,
storage, and secret delivery before production use.

For receipt transport, set `object_storage` in `control.json` using the S3 backend, shared S3-compatible storage,
and a receipt signing key. The local backend requires a private persistent filesystem volume mounted into Control.
See [Object storage and receipts](object-storage-receipts.md).

#### Compose commands

Run `config` before `up` so missing environment values and the final Compose configuration are visible. Each environment
has one supported Compose file and one Control/Egress JSON pair.

```sh
cp deploy/production/.env.example deploy/production/.env
$EDITOR deploy/production/.env
docker compose --env-file deploy/production/.env \
  -f deploy/production/compose.yml config
docker compose --env-file deploy/production/.env \
  -f deploy/production/compose.yml up -d --build
```

Before real use:

- terminate TLS in a reverse proxy or load balancer in front of Control;
- move secrets into your secret manager;
- pin reviewed images by immutable tag or digest;
- choose a NATS availability model appropriate to your environment;
- restrict NATS, metrics, and worker health ports to trusted networks;
- set resource, file-descriptor, and log-retention limits;
- run separate Straw deployments for separate trust or policy boundaries.

#### Adaptable TLS reverse proxy

To add TLS termination, manually compose an HAProxy service on the production `edge` network. Its listener can default
to `0.0.0.0:8443`; use `STRAW_TLS_BIND` and `STRAW_TLS_PORT` for host bind and port. Mount a managed certificate followed
by its private key from `deploy/production/secrets/straw.pem` with owner-only permissions. Never commit the private key
or use an ephemeral QA certificate in production.

```sh
install -m 600 /path/to/managed-certificate-and-key.pem deploy/production/secrets/straw.pem
```

Preserve TLS 1.2+, `X-Forwarded-Proto: https`, Control readiness checks, and a public listener that excludes metrics and NATS.
Adapt hostname, managed certificate delivery, client/body/time limits, access logging, and firewall before use. Harden the
HAProxy service and certificate mount for your environment.
A minimal HAProxy frontend can terminate TLS and route to Control while checking readiness on its metrics port:

```text
frontend straw_tls
  bind :8443 ssl crt /run/secrets/straw.pem ssl-min-ver TLSv1.2
  http-request set-header X-Forwarded-Proto https
  default_backend straw_control

backend straw_control
  option httpchk GET /readyz
  http-check expect status 200
  server control control:8080 check port 9090 init-addr libc,none
```


After any profile starts, verify the merged configuration, service health, and request path from the same network as
your client:

```sh
docker compose --env-file deploy/production/.env \
  -f deploy/production/compose.yml ps
curl -fsS http://127.0.0.1:8080/readyz
```

For a manually composed TLS listener, use `https://127.0.0.1:${STRAW_TLS_PORT:-8443}/readyz` with the managed CA or certificate. Do not
disable certificate verification merely to make a smoke request pass.

### Capacity and host requirements

Start from measured peak concurrency and response sizes. Worker count is at least peak concurrent outbound requests
divided by each worker's `max_concurrency`, plus failure headroom. Size Control for active request state and streaming
buffers; size NATS bandwidth for request/response frames and keep its `max_payload` above Straw's frame envelope but
below an intentionally reviewed bound. Size JetStream storage and operation capacity for worker/request keys rather
than durable application data. Size receipt storage for ingress plus response volume multiplied by retention and retry headroom.

Containers run as non-root and support read-only root filesystems. Mount configuration read-only and grant writable
access only to JetStream or local receipt volumes used by the selected profile. Set CPU/memory, process/file-descriptor
limits, log retention, and graceful-stop time greater than the maximum request deadline plus the documented drain
margin. Control uses API `8080` and metrics `9090`; Egress health and metrics both use `8090`; NATS uses `4222` and monitoring `8222`
in examples. Restrict all but the TLS reverse-proxy listener. Outbound DNS, IPv4/IPv6, proxy, CA, and network policy
must work from Egress—not merely from Control.

### Upgrade order

Pull and verify immutable digests and take profile backups. Protocol-minor-2 upstream-proxy deployments are a
Control-first exception to the ordinary component rollout: upgrade every Control while pools remain direct, remove old
Control instances and shared worker rows, then deploy minor-2 Egress workers before enabling fresh proxy pool IDs.
Watch readiness, rollout acknowledgement, error ratio, and latency between stages. Roll back using
the prior digest; restore durable state only when release notes identify a format change.

The default profile has no application database to migrate or back up. Back up the JetStream bucket and storage when
the runtime-administration profile is enabled, and back up or lifecycle-manage the object bucket when receipts are
enabled.

Validate the example with `make production-deploy-check`.

For multiple interchangeable Controls, follow [Highly available Control](operations.md#highly-available-control) and manually
compose the HA topology with JetStream, unique Control instance IDs, and a readiness-aware load balancer.

### Highly available Control

The optional HA profile lets a readiness-aware load balancer send requests to any Control instance. Controls share
worker sessions, sticky pins, request ownership, cooldowns, and instance leases in a JetStream KV bucket. The default
`make dev` stack remains unchanged and uses Core NATS only.

```mermaid
flowchart TB
  LB["Readiness-aware load balancer"]
  LB --> C1["Control 1"]
  LB --> C2["Control 2"]
  C1 <--> N[("NATS + JetStream KV<br/>transport and shared state")]
  C2 <--> N
  N <--> W1["Egress worker"]
  N <--> W2["Egress worker"]
```

An HA deployment needs JetStream and a runtime-state KV bucket. Use a clustered JetStream deployment with availability
appropriate to your recovery needs. Protect NATS with authentication, TLS, and network controls.

Redis state is not imported. Restart all Controls together when moving an existing HA deployment to JetStream; workers
register again, and active request ownership records do not transfer.

#### Compose an HA topology manually

The supported production Compose file remains a single-Control example. For HA, manually adapt that file into one
Compose project with authenticated JetStream NATS, two or more Control services, a readiness-aware load balancer, and
Egress workers. Preserve the monorepo build context (`../../..`), internal backend network, read-only containers,
`/tmp` tmpfs, `no-new-privileges`, health checks, and loopback binding for Control metrics. Give every Control a unique
`STRAW_CONTROL_INSTANCE_ID`. HA requires TLS or an equivalent private encrypted network for NATS.

Add this `runtime_state` object to the one Control JSON configuration used by all instances, and enable runtime
administration as described in [Runtime administration](runtime-administration.md):

```json
{
  "config_version": "v1",
  "control": {
    "runtime_state": {
      "backend": "jetstream",
      "bucket": "STRAW_RUNTIME_STATE",
      "prefix": "straw",
      "instance_id_env": "STRAW_CONTROL_INSTANCE_ID",
      "worker_ttl_ms": 30000,
      "request_ttl_ms": 130000,
      "instance_ttl_ms": 15000,
      "operation_timeout_ms": 1000
    }
  }
}
```

Enable JetStream and persistent storage on NATS. The NATS server configuration requires a payload limit above Straw's configured frame limit, as well as monitoring and a writable JetStream directory. For example:

```text
port: 4222
http: 8222
max_payload: 2MB
jetstream {
  store_dir: "/data"
}
```

Configure the load balancer to route requests to healthy Controls and expose only its intended listener. A readiness-aware HAProxy backend can use the Control metrics port for health checks:

```text
backend controls
  balance roundrobin
  option httpchk GET /readyz
  server control-1 control-1:8080 check port 9090
  server control-2 control-2:8080 check port 9090
```

Compose this topology for the target environment; the supported production Compose file is a single-Control example.

#### Shared state and expiry

JetStream KV keys use the configured prefix and individual expiration times:

| State | Ownership and fencing | Expiry |
| --- | --- | --- |
| Worker session, heartbeat, health, and capacity | Registration replaces the session ID; updates use the KV revision | `worker_ttl_ms`, refreshed by heartbeats |
| Worker failure cooldown | Scoped to worker and session ID | Failure window and cooldown durations |
| Sticky route | Deployment and sticky-session ID | Routing rule TTL, refreshed on use |
| In-flight request | Unique Control instance ID | `request_ttl_ms`, refreshed while the request is active |
| Control instance | Unique Control instance ID and `active` or `draining` state | `instance_ttl_ms`, refreshed every third of the TTL |

Per-key expiry requires NATS Server 2.11 or newer. The bucket must enable delete markers for expired keys. Straw
creates its runtime-state bucket with that setting and fails startup if an existing bucket lacks per-key TTL support.
Configured key TTLs must be at least one second.

Assignment messages and request streams remain fenced by request, worker, and session IDs. The worker's assignment
acknowledgement remains the final admission authority when Controls race for the last capacity slot. Administrative
cancellation looks up the request owner and publishes to that instance's NATS cancellation subject. Request payloads
never enter the runtime-state bucket.

Runtime configuration requires `runtime_admin.enabled`. Every Control loads the JetStream KV record before serving,
subscribes to fast snapshot invalidation, and polls the durable record. A missed notification therefore converges
without mixing coordination records with durable configuration.

#### Failure behavior

- **Control stops:** the load balancer removes it after readiness fails. Other Controls keep using the shared worker
  fleet. Client connections held by the failed process are lost; replay only requests that are safe to replay.
- **Control drains:** SIGTERM fails readiness first, marks the instance `draining`, and waits through the configured
  request deadline plus five seconds for its active requests.
- **JetStream KV is unavailable:** `/healthz` stays `200`, `/readyz` becomes `503`, and shared-state routing fails
  closed. Existing streams continue until an ownership renewal fails, at which point Control cancels them.
- **JetStream KV returns:** readiness recovers after the bucket status probe succeeds. Worker heartbeats refresh their
  expiring sessions, and routing resumes without a Control restart.
- **NATS is unavailable:** request transport and worker coordination cannot proceed. Use NATS availability and
  monitoring appropriate to the deployment.

Monitor NATS JetStream health, worker heartbeat age, and the number of ready Control targets. Control redundancy
depends on resilient NATS and JetStream deployments.


## Operate Straw

### Health and readiness

Control exposes these endpoints on its metrics port (default `9090`):

- `/healthz`: process liveness;
- `/readyz`: service readiness, including JetStream KV reachability in HA mode;
- `/metrics`: Prometheus text format.

Egress exposes `/healthz`, `/readyz` and `/metrics` on its health port (default `8090`). A worker has one listener;
there is no separate egress metrics port.

### Metrics

Prometheus metrics use bounded labels. Counters are cumulative process-lifetime values; gauges are instantaneous.
`none` means the metric has no variable labels.

| Metric | Type | Labels | Unit | Profile | Interpretation |
| --- | --- | --- | --- | --- | --- |
| `straw_requests_total` | counter | `error_code` | requests | all | completed Control requests; empty code is success |
| `straw_request_duration_seconds` | histogram | none | seconds | all | end-to-end Control request latency |
| `straw_active_requests` | gauge | none | requests | all | requests currently executing in this Control |
| `straw_routing_duration_seconds` | histogram | none | seconds | all | worker-selection latency |
| `straw_assignment_duration_seconds` | histogram | none | seconds | all | assignment request/ack latency |
| `straw_nats_request_duration_seconds` | histogram | none | seconds | all | NATS request/reply latency |
| `straw_nats_errors_total` | counter | `error_code` | errors | all | NATS transport failures by stable error code |
| `straw_worker_sessions` | gauge | none | sessions | all | registered live worker sessions |
| `straw_workers_available` | gauge | none | workers | all | workers currently eligible for assignment |
| `straw_worker_heartbeat_age_seconds` | gauge | none | seconds | all | age of the stalest registered heartbeat; rising age indicates worker/NATS trouble |
| `straw_receipts_created_total` | counter | none | receipts | receipts | durable receipts created |
| `straw_receipt_parts_uploaded_total` | counter | none | parts | receipts | parts uploaded or replaced |
| `straw_receipts_verified_total` | counter | none | receipts | receipts | receipts passing size and checksum verification |
| `straw_receipts_rejected_total` | counter | none | receipts | receipts | receipts rejected for size or checksum mismatch |
| `straw_receipt_assignments_total` | counter | none | assignments | receipts | assignment-scoped receipt references issued |
| `straw_receipts_consumed_total` | counter | none | receipts | receipts | request receipts consumed successfully |
| `straw_receipts_expired_total` | counter | none | receipts | receipts | expired receipts removed by cleanup |

Egress workers publish their own series. They are prefixed `straw_egress_` because both services are usually scraped
into one Prometheus, and a worker measures a different thing from Control even where the name would be the same.

| Metric | Type | Labels | Unit | Profile | Interpretation |
| --- | --- | --- | --- | --- | --- |
| `straw_egress_ready` | gauge | none | boolean (`0`/`1`) | all | the same readiness `/readyz` reports for this worker |
| `straw_egress_sessions_active` | gauge | none | sessions | all | `1` while a registered session is being served; a worker serves one at a time |
| `straw_egress_active_requests` | gauge | none | requests | all | assignments currently executing on this worker |
| `straw_egress_concurrency_limit` | gauge | none | requests | all | admission ceiling for the live session; compare active requests against it for saturation |
| `straw_egress_assignments_total` | counter | `outcome` | assignments | all | assignments this worker finished, `success` or `error` |
| `straw_egress_request_duration_seconds` | histogram | none | seconds | all | worker-side duration of decoded outbound requests |
| `straw_egress_bytes_total` | counter | `direction` | bytes | all | decoded body bytes `out` to the upstream and `in` from it; raw tunnel traffic is not included |
| `straw_egress_upstream_errors_total` | counter | `code` | errors | all | failed assignments by the same canonical error code Control reports |
| `straw_egress_nats_errors_total` | counter | `code` | errors | all | asynchronous NATS failures seen by the worker's client |

A worker cannot see what it never receives: assignments rejected for capacity or draining are counted by Control as
`straw_requests_total{error_code="executor_capacity_exhausted"}`, and raw CONNECT tunnel volume is streamed by the
worker SDK and is absent from `straw_egress_bytes_total`.

Upstream CONNECT failures use the existing implemented worker series
`straw_egress_upstream_errors_total{code="upstream_proxy_failure"}`; the corresponding Control series is
`straw_requests_total{error_code="upstream_proxy_failure"}`. Do not query
`straw_egress_requests_total{error_code="upstream_proxy_failure"}`: that metric name is not exported by this runtime.
Neither upstream proxy profile IDs nor provider session IDs are metric labels, and they must not be added as labels in
deployment recording rules.

Expose metrics only to your monitoring network. No telemetry database is required.

#### Scrape and alert examples

Scrape the Control metrics port (`9090` by default) from the monitoring network. For HA, add one target per Control
instance; the load balancer's API listener is not the metrics endpoint:

```text
scrape_configs:
  - job_name: straw-control
    metrics_path: /metrics
    static_configs:
      - targets: ["control.example.internal:9090"]
  - job_name: straw-egress
    metrics_path: /metrics
    static_configs:
      - targets: ["egress.example.internal:8090"]
```

The checked-in starter rules are deliberately small. Their PromQL and windows are:

| Alert | Expression | For | Suggested response |
| --- | --- | --- | --- |
| `StrawNoAvailableWorkers` | `straw_workers_available == 0` | 2m | Check worker readiness, pool eligibility, and NATS before adding capacity. |
| `StrawNATSErrors` | `rate(straw_nats_errors_total[5m]) > 0` | 5m | Inspect NATS health, credentials, reconnects, and payload limits. |
| `StrawReceiptRejections` | `increase(straw_receipts_rejected_total[15m]) > 0` | none | Inspect declared size/checksum, part uploads, storage, and clock/credential errors. |
| `StrawEgressSaturated` | `straw_egress_active_requests / straw_egress_concurrency_limit > 0.9 and straw_egress_concurrency_limit > 0` | 5m | Add workers or raise `egress.capabilities.max_concurrency` once upstream latency is ruled out. |
| `StrawEgressUpstreamErrors` | ratio of `straw_egress_upstream_errors_total` to `straw_egress_assignments_total` over 5m `> 0.25` | 10m | Split by `code` to separate DNS, TLS, reset, and policy denials from upstream outages. |
| `StrawEgressNotReady` | `straw_egress_ready == 0` | 5m | Check the worker's NATS reachability, credentials, and registration rejections. |

Copy and adapt `deploy/monitoring/prometheus-alerts.yml`; choose notification routing and objective thresholds in
your monitoring system. These rules do not replace a production alert policy.

### Logs

Control and Egress write structured JSON to stdout. Collect container stdout with the logging system already used by
your environment. Request IDs connect client errors, Control logs, and worker activity. Common fields are
`timestamp`, `level`, `msg`, and `service`; event-specific bounded fields include `request_id`, `worker_id`, `addr`,
and durations. The startup NATS `url` field is credential-redacted. Never emit bearer tokens, service credentials,
upstream or signed receipt URLs, headers, or bodies. A safe escalation bundle contains versions, profile, redacted
config shape, health/readiness, metric names/values, and request IDs only.

For upstream proxies, safe event fields are the bounded profile ID, fixed failure fact, numeric CONNECT status, phase,
and bounded duration. Startup validation may include endpoint host and port. Never log a rendered provider username,
password, `Proxy-Authorization`, provider session ID, raw sticky ID, full destination URL/query, or proxy response header
value. Do not enable credential/session debug logging while troubleshooting; use the fixed facts and status described in
[upstream proxy failures](operations.md#upstream-proxy-failures).

A representative startup event is:

```json
{"timestamp":"2026-07-14T00:00:00Z","level":"INFO","msg":"listening","service":"control","addr":"0.0.0.0:8080"}
```

Treat event-specific fields and messages as diagnostic context rather than a stable machine API; use metric names and
documented error codes for automation.

### Suggested service indicators and alerts

Track successful request ratio, p95/p99 latency, assignment availability, worker saturation, NATS and JetStream
health, and receipt rejection/expiry. Choose objectives from your traffic and upstreams; 99.9% success
for eligible requests is an example, not a promise. Starter alerts live in
`deploy/monitoring/prometheus-alerts.yml` and are intentionally not a universal production policy.

### Scaling and shutdown

Scale Egress workers for outbound concurrency. A single Control is the simplest deployment. For Control HA, place at
least two JetStream-backed Controls behind a readiness-aware load balancer. On SIGTERM, Control fails readiness and gives
active HTTP requests up to the configured maximum request timeout plus five seconds to finish before draining NATS.

### Operate executor pools

Create or update pools in the runtime snapshot before adding workers that claim them. Verify that each worker's
`pools`, executor type, tags, countries, regions, and IP types match the intended pool. A disabled pool is a safe
cutover control: it stops new assignments without cancelling requests already running. Re-enable it only after the
worker rollout and capability claims are verified. If a pool has no eligible worker, requests matching its rule return
`route_unavailable`; a full eligible fleet returns `executor_capacity_exhausted`.

Verify a routing rollout through all enabled ingress modes: send one REST request, one absolute-form proxy request,
and one CONNECT request with equivalent hints and confirm they select the intended pool/capabilities. For sticky
sessions, repeat through the same Control and through each HA Control instance; the selected worker should remain
pinned until the rule TTL expires or the configured sticky fallback is exercised. Destination-policy denials must
remain consistent across all three modes.

Keep pool definitions and official-worker `allowed_pools` in the same deployment trust boundary. Pool membership is
not tenant authorization, and Straw does not provide cross-deployment or per-user pool permissions; run a separate
deployment when isolation is required.

### Roll out upstream proxy pools

Protocol minor 2 requires a Control-first rollout because an old Control rejects minor-2 workers, silently drops the
new pool object while decoding snapshots, and can strip proxy capability from shared worker rows. Keep all active pools
direct throughout the version transition:

1. Release the canonical protocol and `v0.4.0` Go/Python bindings, then the protocol-coupled SDKs.
2. Deploy the new Control binary first while existing minor-0/minor-1 direct workers continue serving direct pools.
3. Remove every old Control instance. After the last old shared-state writer stops, expire/delete shared worker rows and
   force workers to register again.
4. Deploy protocol-minor-2 official workers against direct pools and verify fresh registration with the upgraded
   Controls.
5. Add fresh disabled proxy pools, roll the intended workers with worker-local `upstream_proxies` and exact claims,
   verify registry eligibility/profile parity, then add and enable one canary route.

Canary REST, absolute-form HTTP proxy, and raw CONNECT paths. Validate exit country/type, same-pool worker fallback,
provider session retention, proxy error rate, and direct-pool regressions without logging session or credential values.
Do not claim exact-IP persistence; effective affinity remains bounded by both the active Straw route pin and provider
retention.

Rollback by disabling proxy routes or pools and selecting an existing/fresh direct pool. Never mutate a proxy pool into
a direct pool under the same ID, because that obscures resolution and affinity semantics and can make stale claims
unsafe. Worker-local profiles may remain during a coordinated rollback window, but ordinary startup validation rejects
unused profiles.

### Upgrades

Read `CHANGELOG.md`, test the new version against a staging deployment, and keep protocol-coupled custom workers pinned
until verified. For protocol minor 2, follow the Control-first sequence above; do not apply the older generic
Egress-first sequence.

When the runtime-administration profile is enabled, include the NATS JetStream configuration bucket in backup and
recovery drills. Inspect rollout status after upgrades; an official worker reports `applied` after receiving the
current snapshot. See [Runtime administration](runtime-administration.md#back-up-and-recover).

When receipt storage is enabled, back up durable receipt records and verified bodies according to their explicit
retention, monitor rejection/expiry counters, and test cleanup plus interrupted-upload recovery. The S3 bucket or
local volume is optional application data; NATS and JetStream never contain receipt bodies.

Test backup and restore procedures against an isolated staging deployment before relying on them in production.
Production backup tooling must provide application-consistent snapshots, encryption, retention, and restore
verification. To validate HA recovery, exercise readiness through Control loss, JetStream outages and recovery, and
worker loss in staging.

## Troubleshoot

### `make dev` does not become ready

Run:

```sh
docker compose -f deploy/local/docker-compose.yml ps
docker compose -f deploy/local/docker-compose.yml logs
```

Check for occupied ports, Docker build failures, and NATS health. Use the port overrides in the
[deployment guide](operations.md#local-development) when another service owns 4222, 8222, 8080, or 9090.

### `auth_failure`

The deployment has `STRAW_AUTH_TOKEN` set and the request omitted or supplied the wrong bearer token. Send exactly:

```text
Authorization: Bearer <STRAW_AUTH_TOKEN>
```

### Ingress `407 Proxy Authentication Required`

Forward-proxy ingress authenticates with `Proxy-Authorization`; do not put the proxy credential in the destination's
ordinary `Authorization` header:

```sh
curl --proxy http://localhost:8080 \
  --proxy-header "Proxy-Authorization: Bearer $STRAW_AUTH_TOKEN" \
  https://example.com
```

The proxy credential is stripped before a decoded request reaches the destination. A destination `Authorization`
header is end-to-end application data and is a separate secret.

### Upstream proxy failures

An ingress `407` happens before routing and means the client did not authenticate to Control. By contrast, a public
`upstream_proxy_failure` with `upstream_status: 407` means Egress reached the configured provider gateway and the
provider rejected its worker-local Basic authentication. Use the fixed `details.fact` and optional status without
collecting credentials:

| Safe fact | `upstream_status` | Check |
| --- | --- | --- |
| `upstream_proxy_connect_failed` | absent | Gateway DNS, route, firewall, explicit host/port, and provider reachability from Egress. |
| `upstream_proxy_tls_failed` | absent | Outer HTTPS-proxy certificate, SNI, trust roots, and clock. This is distinct from `upstream_tls_failure` after CONNECT to the target. |
| `upstream_proxy_protocol_error` | absent | Malformed, oversized, folded, or body-bearing CONNECT response; confirm gateway protocol/mode rather than relaxing parsing. |
| `upstream_proxy_authentication_failed` | `407` | Named credential variables exist, the account/zone is enabled, and the bounded `username_template` matches current provider syntax. |
| `upstream_proxy_connect_rejected` | returned non-2xx status | Provider destination ACL, account policy, quota, target port, and approved status-specific provider guidance. |

For `authentication_failed`/407 and `connect_rejected`/status incidents, record only the profile ID, fixed fact, numeric
status, phase duration, and request ID. Never print or attach the environment value, rendered username, password,
`Proxy-Authorization`, provider session ID, raw sticky ID, full destination URL/query, or proxy response headers.

Pool/profile inconsistencies fail closed rather than dialing direct. Check both sides exactly:

- Control pool `upstream_proxy.id` equals worker `capabilities.allowed_pools[].upstream_proxy_id`;
- that worker ID references one configured `upstream_proxies[].id`;
- `trusted_remote_resolution` is true, the pool uses a fresh ID, and the worker negotiated protocol minor 2;
- all old Controls have stopped and shared worker rows were expired before workers re-registered.

A stale or missing registration claim normally makes the route `route_unavailable`. Invalid/unused profiles fail worker
startup. A selected-pool/instruction mismatch returns `executor_internal_error` with safe fact
`upstream_proxy_instruction_invalid`; an executed frame identity mismatch returns `protocol_error`. Do not repair either
case by changing the proxy pool to direct under the same ID.

### `if_match_required` or `revision_conflict`

Admin mutations use compare-and-swap. Read the current config, copy its `ETag`, send that value as `If-Match`, and
refresh it after every successful mutation. A `428 if_match_required` means the header is absent; `409
revision_conflict` means another operator already changed the record.

```sh
curl -fsS -D headers.txt -o record.json \
  -H "Authorization: Bearer $STRAW_ADMIN_TOKEN" \
  http://localhost:8080/api/v1/admin/config
revision=$(awk 'tolower($1)=="etag:" {gsub("\r", "", $2); print $2}' headers.txt)
curl -fsS -X PUT \
  -H "Authorization: Bearer $STRAW_ADMIN_TOKEN" \
  -H "If-Match: $revision" \
  -H 'Content-Type: application/json' \
  --data-binary @snapshot.json \
  http://localhost:8080/api/v1/admin/config
```

### `body_too_large` or `header_injection_failed`

`body_too_large` identifies the request or response direction and may include `limit_bytes`. Reduce the inline body,
raise the reviewed static limit, or use a request/response receipt where the selected profile supports it. A response
receipt requires object storage; it does not make an inline request body unlimited.

`header_injection_failed` means a runtime injection operation produced a reserved, malformed, CR/LF-containing, or
oversized header. Check the complete snapshot's base64 values and the reserved-header list in
[Configuration](configuration.md#runtime-header-injection); do not bypass the rejection by allowing hop-by-hop or
`X-Straw-*` headers.

### TLS proxy failures

For a manually composed production TLS proxy, check the retained production Compose configuration, certificate/key file
permissions and order, and the Control readiness path:

```sh
docker compose --env-file deploy/production/.env -f deploy/production/compose.yml config
curl --fail-with-body --cacert /path/to/managed-ca.pem \
  "https://127.0.0.1:${STRAW_TLS_PORT:-8443}/readyz"
```

`make production-deploy-check` validates the retained local and production Compose configurations. Keep certificate
verification enabled when reproducing a client failure.

### `route_unavailable` or assignment errors

No worker is currently ready or it has no capacity. Check Egress logs/readiness and NATS connectivity. Start or scale
workers, then retry only replayable requests.

### `invalid_request`

Confirm that the body is JSON, `method` and an absolute HTTP/HTTPS `url` are present, headers and bodies are base64,
the timeout is within configured limits, and no unknown fields are present.

### Response body appears unreadable

`body.data_base64` is base64, not text. Decode it with `base64 --decode` or your language's base64 library. A
`body_too_large` error means the configured response limit was exceeded; increase it deliberately or fetch a smaller
resource.

### `body_ref_unavailable` or a receipt conflict

Check `GET /api/v1/receipts/{id}`. Only a `verified` request receipt can be assigned. `uploading` needs remaining
parts and completion; `rejected` means the final size or checksum did not match; `assigned` is already in use; and
`cancelled` or `expired` cannot be revived. Confirm `download_base_url` is reachable from Egress and that every
Control shares the same signing key and durable object store.

For S3 errors, verify endpoint/bucket/region, path-style compatibility, credentials, clock synchronization, and the
configured server-side-encryption permissions. Interrupted uploads remain resumable until retention cleanup.

### NATS payload errors

Keep NATS `max_payload`, Control/Egress `max_payload_bytes`, and Control `max_frame_data_bytes` compatible. The
production example provides a known-good 2 MB setup.

### Diagnostic runbook matrix

Use this sequence for every incident: identify the symptom, run the non-destructive fast check, confirm one cause,
apply the narrow fix, then collect only sanitized escalation data.

| Symptom | Fast check | Likely causes and confirmation | Fix |
| --- | --- | --- | --- |
| health is up but readiness is down | `curl -fsS localhost:9090/readyz`; inspect component JSON logs | NATS or JetStream KV unavailable, startup snapshot missing, draining shutdown; confirm NATS and bucket health | restore the dependency or configuration; never bypass readiness in the load balancer |
| worker absent/saturated | inspect `straw_worker_sessions`, `straw_workers_available`, heartbeat age and `/api/v1/admin/workers` | NATS credentials, protocol/tag mismatch, capacity exhausted, disabled/draining worker | correct compatible tag/credentials or add capacity; undrain only after work is safe |
| high latency/timeouts | compare request, routing, assignment, and NATS histograms | no capacity, slow DNS/TLS/upstream, deadline too small, NATS delay | isolate the stage, scale or repair it, then adjust a documented limit deliberately |
| DNS/TLS/redirect failure | reproduce with the same destination mode and policy from Egress network | direct denied IP/CNAME, remote provider DNS/ACL, missing CA, SNI/certificate, redirect, proxy mismatch | fix DNS/cert/policy or provider ACL; do not pretend local DNS preflight enforces a provider-owned result |
| HTTP/2/fingerprint failure | inspect error code and executed profile evidence | unsupported worker profile, peer HTTP/2 incompatibility, fallback cache | use a supported compatible profile or ordinary TLS; preserve fallback evidence |
| JetStream HA degradation | check NATS JetStream health and the runtime-state bucket | NATS connectivity, bucket configuration, expired ownership, or slow operation | restore JetStream before admitting HA traffic; allow session TTLs to converge |
| JetStream rollout stalls | inspect `/api/v1/admin/rollouts` and NATS JetStream health | worker offline/incompatible, bucket unavailable, invalid snapshot acknowledgement | restore bucket/worker and roll back through the Admin API if required |
| receipt/S3 failure | inspect receipt state and receipt counters | credentials/permissions, clock skew, retention, missing part, checksum/size mismatch | repair storage/time/config; retry resumable parts or create a new rejected receipt |
| disk pressure | inspect JetStream and receipt volume usage | retention/history too large, cleanup stopped, log growth | preserve required backup, restore cleanup, then resize or shorten reviewed retention |
| shutdown hangs | inspect readiness and active request count after SIGTERM | upstream ignores deadline, unavailable NATS, tunnel still active | wait for documented grace period; terminate only after accepting request loss |
| partial upgrade/protocol mismatch | compare Control/Egress/protocol/SDK versions with compatibility matrix | old Control still writing shared rows, stale registrations, or a proxy claim below minor 2 | keep pools direct, finish the Control-first upgrade, expire shared worker rows, then register minor-2 workers |
| CLI/SDK error | run equivalent documented curl request | base URL/token, serialization, timeout, incompatible SDK tag | correct environment/tag and handle typed API errors; do not blindly retry writes |
| Docker platform startup failure | `docker compose config`; inspect image architecture and volume ownership | unsupported architecture, occupied port, read-only path, Docker DNS | use supported image/platform, port overrides, and documented UID/volume permissions |

### Safe escalation bundle

Run `make diagnostic-bundle PROFILE=default` (or `admin`, `receipts`, or `ha`) and redirect its output to a file if
needed. The collector emits only an allowlist of tool/revision versions, the selected profile, and numeric local
health/readiness status. It never reads raw environment, configuration, metrics, logs, request data, or command
arguments. `make diagnostic-bundle-check` injects synthetic token, URL, header, body, and backend-credential values
and proves none can enter the output.

Provide the exact Straw/component versions and digests, deployment profile, OS/architecture, timestamps, request IDs,
health/readiness results, relevant metric values, and a redacted configuration **shape**. Replace every token, URL,
hostname, IP, header, body, signed receipt URL, and backend credential before sharing. Do not attach raw environment
variables, object data, packet captures, or production logs. If redaction cannot be verified, describe the observation
instead of uploading the artifact.
