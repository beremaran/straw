# Deployment

## Choose a profile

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

## Local development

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

## Production pattern

`deploy/production` is an example to adapt, not a turnkey platform. It demonstrates authenticated NATS, a required
Control token, internal backend networking, loopback-bound public ports, health checks, read-only containers, and
independently scalable workers.

For runtime administration, set `runtime_admin.enabled` in `deploy/production/control.json`, set `STRAW_ADMIN_TOKEN`,
and enable JetStream with persistent storage in the production NATS service. Adapt NATS replication, snapshots,
storage, and secret delivery before production use.

For receipt transport, set `object_storage` in `control.json` using the S3 backend, shared S3-compatible storage,
and a receipt signing key. The local backend requires a private persistent filesystem volume mounted into Control.
See [Object storage and receipts](object-storage-receipts.md).

### Compose commands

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

### Adaptable TLS reverse proxy

To add TLS termination, manually compose an HAProxy service on the production `edge` network. Its listener can default
to `0.0.0.0:8443`; use `STRAW_TLS_BIND` and `STRAW_TLS_PORT` for host bind and port. Mount a managed certificate followed
by its private key from `deploy/production/secrets/straw.pem` with owner-only permissions. Never commit the private key
or use an ephemeral QA certificate in production.

```sh
install -m 600 /path/to/managed-certificate-and-key.pem deploy/production/secrets/straw.pem
```

Preserve TLS 1.2+, `X-Forwarded-Proto: https`, Control readiness checks, and a public listener that excludes metrics and NATS.
Adapt hostname, managed certificate delivery, client/body/time limits, access logging, and firewall before use. The previous
HAProxy service used a pinned image, read-only root, `/tmp` tmpfs, and `no-new-privileges`; apply equivalent hardening manually.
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

## Capacity and host requirements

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

## Upgrade order

Pull and verify immutable digests and take profile backups. Protocol-minor-2 upstream-proxy deployments are a
Control-first exception to the ordinary component rollout: upgrade every Control while pools remain direct, remove old
Control instances and shared worker rows, then deploy minor-2 Egress workers before enabling fresh proxy pool IDs.
Watch readiness, rollout acknowledgement, error ratio, and latency between stages. Roll back using
the prior digest; restore durable state only when release notes identify a format change.

The default profile has no application database to migrate or back up. Back up the JetStream bucket and storage when
the runtime-administration profile is enabled, and back up or lifecycle-manage the object bucket when receipts are
enabled.

Validate the example with `make production-deploy-check`.

For multiple interchangeable Controls, follow [Highly available Control](highly-available-control.md) and manually
compose the HA topology with JetStream, unique Control instance IDs, and a readiness-aware load balancer.
