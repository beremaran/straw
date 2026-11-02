# Highly available Control

The optional HA profile lets a readiness-aware load balancer send requests to any Control instance. Controls share
worker sessions, sticky pins, request ownership, cooldowns, and instance leases in a JetStream KV bucket. The default
`make dev` stack remains unchanged and uses Core NATS only.

```mermaid
flowchart TB
  LB["Readiness-aware load balancer<br/>(HAProxy in the example)"]
  LB --> C1["Control 1"]
  LB --> C2["Control 2"]
  C1 <--> N[("NATS + JetStream KV<br/>transport and shared state")]
  C2 <--> N
  N <--> W1["Egress worker"]
  N <--> W2["Egress worker"]
```

The standalone example enables JetStream on its NATS server and creates a file-backed KV bucket for coordination.
Use a clustered JetStream deployment with appropriate availability for production. Protect NATS with authentication,
TLS, and network controls.

Redis state is not imported. Restart all Controls together when moving an existing HA deployment to JetStream; workers
register again, and active request ownership records do not transfer.

## Compose an HA topology manually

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

The former standalone Compose and NATS HA files have been removed; compose this topology for the target environment.

## Shared state and expiry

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

## Failure behavior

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
