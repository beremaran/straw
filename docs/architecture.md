# Architecture

Straw is a self-hosted egress proxy. Applications send outbound HTTP and
HTTPS traffic to a Control process, which authenticates the request, applies
deployment policy, and hands the work to an egress worker over NATS. The
worker makes the real call to the destination and returns the response.

This document describes the components as they exist in this repository.
Security properties are documented in [SECURITY.md](../SECURITY.md); the wire
contract is the protobuf definitions under [`proto/`](../proto/).
Tracing, logging, metrics, and alerting are documented in
[`observability.md`](observability.md).

## Components

| Component | Role | Code |
| --- | --- | --- |
| Control | REST request API and HTTP/HTTPS proxy ingress. Validates input, authenticates, applies destination policy, selects a healthy worker, relays request and response frames. Serves health, readiness, and Prometheus metrics. | `server/cmd/control`, `server/internal/control` |
| Egress worker | Makes the outbound call to the destination. Registers with Control over NATS, reports health on `:8090` by default. | `server/cmd/egress`, `server/internal/egress` |
| NATS | Message bus between Control and egress workers. The only required backing service. | `server/deploy/*/nats-server.conf` |
| JetStream (optional) | Durable runtime state for Control when `control.runtime_state.backend` is `jetstream`. | NATS `jetstream {}` block in the shipped configs |
| Object storage (optional) | Response receipts, when `control.object_storage.enabled` is true. Local directory or S3-compatible backend. | `server/internal/objectstore`, `server/internal/receipt` |
| SDKs | Go and Python clients for the REST API. | `sdks/go`, `sdks/python` |

## Transport and wire contract

Control and egress workers communicate over NATS request/reply using
protobuf envelopes defined in `proto/straw/v1/`. The Go bindings are committed
in `bindings/go/`; the Python bindings are generated in CI only and are not
published. Change `proto/` and run `make generate` rather than editing
generated files.

`nats-server.conf` must set `max_payload` to at least
`control.transport.max_frame_data_bytes + 65536` (the protobuf Envelope
overhead budget), or Control fails startup validation. The shipped configs
use `2MB` against the default 1 MiB frame size.

## Profiled egress

Fingerprint profiles need byte-level control over the TLS ClientHello and
the HTTP/2 wire format that a stock client does not expose, so the
profiled HTTP/2 transport is hand-rolled on `http2.Framer`
(`server/internal/egress/profiled_http2*.go`) and kept for that reason.
Its invariants are:

- Wire order at connection start: client preface, then SETTINGS in the
  profile's `SettingsOrder` (values from the profile's settings map, looked
  up by ID), then the connection `WINDOW_UPDATE` carrying the profile's
  `ConnectionFlow`, then PRIORITY frames in profile order, and only then
  the request HEADERS.
- Pseudo-headers come first, in the profile's `PseudoHeaderOrder`, then
  regular headers in the request's header order (lowercased), then
  `Content-Length` last when the body length is positive. The request uses
  a single stream whose ID derives from the last priority, or 1 when the
  profile has none.
- Flow control: no DATA is sent before the peer's first SETTINGS.
  Connection and stream windows start at 65535; a peer
  `INITIAL_WINDOW_SIZE` adjusts the stream window by delta, `MAX_FRAME_SIZE`
  caps frame size, and each DATA frame is capped at the minimum of
  connection window, stream window, max frame size, and remaining body.
  `WINDOW_UPDATE` applies only to stream 0 (connection) or the request
  stream.
- Peer control frames: non-ACK SETTINGS are applied and ACKed, PINGs are
  ACKed, GOAWAY and a RST for the request stream are terminal errors, and
  response HEADERS with a final status (>= 200) end the header phase.
  Informational statuses are skipped.

TLS verification for the egress worker has one constructor for
`crypto/tls` (`Executor.tlsClientConfig` in
`server/internal/egress/executor_transport.go`). The profiled `utls`
config is derived from it, so the unexported, test-only
`insecureSkipVerify` flag is read in exactly one place and verification is
on by default in both stacks. The upstream-proxy tunnel TLS config never
skips verification.

## Configuration

Each process reads a single JSON file (`config_version: "v1"`):

- Control: `server/deploy/local/control.json` for development,
  `server/deploy/production/control.json` for the shipped stack. The
  binaries read it with `-config` (mounted at `/etc/straw/control.json` in
  the Compose stacks).
- Egress: `server/deploy/local/egress.json` and
  `server/deploy/production/egress.json`.

Secrets are referenced by environment variable name, not stored in the
config file: `STRAW_AUTH_TOKEN` for the request API and proxy ingress
(the `deployment` scope, required at startup), the variable named by
`control.runtime_admin.token_env` for the admin API when runtime
administration is enabled, `STRAW_NATS_USER` and
`STRAW_NATS_PASSWORD` for NATS, and the `*_env` fields under
`control.object_storage` (defaults `STRAW_S3_ACCESS_KEY`,
`STRAW_S3_SECRET_KEY`, `STRAW_S3_SESSION_TOKEN`, `STRAW_RECEIPT_SIGNING_KEY`)
for receipts. Defaults are applied by `server/internal/config`; see that
package for the full schema.

## Runtime state

Control keeps runtime state in memory by default
(`control.runtime_state.backend: "memory"`). The shipped local and
production stacks set the backend to `"jetstream"`, which stores worker
registrations, requests, and sticky-session state in JetStream KV buckets
(`STRAW_RUNTIME_STATE` by default), so multiple Control instances share one
view and state survives a single process restart. Per-process memory is
acceptable for a single Control instance; JetStream is the coordination path
for anything beyond that.

The built-in default policy snapshot has one routing rule and one executor
pool (`default`). Operators extend it through the runtime administration
surface when `control.runtime_admin` is enabled; destination rules,
injection policies, and fingerprint profiles are part of that snapshot
(`server/internal/config/snapshot.go`).

## Destination policy

Before dispatch, Control resolves destination policy against the request
URL. Rules match by host, host suffix, IP, CIDR, CNAME suffix, metadata IP,
or private range, with `deny` and `allow_override` actions
(`server/internal/control/destination_policy*.go`). Literal IP targets
against the built-in denied prefixes and cloud metadata addresses are
refused independently of the configured rules
(`server/internal/netpolicy`).

## Receipts

Receipts are opt-in. When `control.object_storage.enabled` is false,
requests that ask for a receipt are rejected. When enabled, response bodies
are stored in the configured backend (local directory or S3) under a signed
receipt record, with assignment TTLs, retention (24 hours by default), and
periodic cleanup. See `server/internal/receipt` and the
`control.object_storage` fields in `server/internal/config/config.go`.

The S3 backend is hand-rolled SigV4, not an AWS SDK. The surface is only
`Put`, `Open`, `Delete`, and `List` against S3-compatible endpoints (the
endpoint, bucket, and region are all configured, and the transport is
injectable). An SDK would add the aws-sdk-v2 and smithy dependency trees
to change signing that already uses `UNSIGNED-PAYLOAD`, so request bodies
are never hashed or buffered for the signature. List decoding is bounded
and fuzz-covered (`FuzzDecodeS3List`), and error and metadata mapping is
receipt-specific. Revisit an SDK only if multipart upload, presigned URLs,
or a second object operation is needed.

## Deployment shapes

- Local development: `make -C server dev` brings up Control, one egress
  worker, and NATS with JetStream via `server/deploy/local/`.
- Production example: `server/deploy/production/compose.yml`, with
  `STRAW_AUTH_TOKEN` and NATS credentials required and ports bound to
  loopback by default.
