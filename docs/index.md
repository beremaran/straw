---
slug: /
---

# Straw documentation

Straw is a self-hosted HTTP/HTTPS egress proxy. Applications send an HTTP request to Control, Control assigns it to
an Egress worker over NATS, and that worker makes the outbound request. Clients can use the REST request API or
Control's standard HTTP/HTTPS forward-proxy ingress.

```mermaid
flowchart LR
  App["Application"] -->|REST or forward-proxy request| Control
  Control -->|assignment over NATS| Egress["Egress worker"]
  Egress -->|outbound HTTP/HTTPS| Dest["Destination"]
  Dest -->|response| Egress
  Egress -->|response frames| Control
  Control -->|HTTP response, JSON, receipt, or tunnel bytes| App
```

## What Straw does

- forwards HTTP and HTTPS requests through independently scalable workers;
- accepts standard absolute-form HTTP proxy requests and HTTP/1.1 CONNECT tunnels;
- keeps workers off the public API network;
- preserves duplicate and ordered request/response headers;
- enforces request size and timeout limits;
- supports an optional deployment-wide bearer token;
- exposes Prometheus metrics, health endpoints, and structured JSON logs;
- supports selectable outbound TLS fingerprint profiles;
- optionally provides a durable Config/Admin API and API-parity dashboard;
- optionally stores verified request and response bodies as expiring receipts in local or S3-compatible object
  storage.

## What Straw does not do

Straw is not a browser automation system, hosted proxy network, tenant management platform, SOCKS proxy, TLS
interception service, or indefinite traffic archive. Its request interfaces are `POST /api/v1/requests` and the
forward-proxy behavior on Control's API listener; optional administration remains deployment-scoped and belongs to
the operator.

## Start here

1. **End user** — you are routing HTTP or HTTPS traffic through Straw: [end users](end-users/index.md) — choose an
   interface and send a first request.
2. **Operator** — you are deploying and running Straw: [operators](operators/index.md) — take a stack from install to
   deployed, monitored, and secured.
3. **Developer** — you are contributing to Straw: [developers](developers/index.md) — go from clone to your first
   change on `main`.

## Manual map

### Shared

- [Architecture](architecture.md) — runtime design: Control, NATS, Egress, request lifecycle, and the trust boundary

### End users

- [End users](end-users/index.md) — choose an interface, then reach first success
- [Quickstart](end-users/quickstart.md) — local stack and first request
- [Request API](end-users/request-api.md) — the REST request contract and error envelope
- [HTTP and HTTPS proxy ingress](end-users/proxy-ingress.md) — absolute-form requests and CONNECT tunnels
- [Go SDK](end-users/sdk-go.md) — Go client for the request API
- [Python SDK](end-users/sdk-python.md) — Python client for the request API
- [CLI](end-users/cli.md) — one-off requests from the terminal
- [Egress workers](end-users/egress-worker.md) — pools, upstream proxies, and custom workers
- [Receipt API reference](end-users/receipts.md) — receipt endpoints and contracts

### Operators

- [Operators](operators/index.md) — install, deploy, configure, secure, monitor, and upgrade
- [Installation](operators/installation.md) — released binaries and images
- [Configuration](operators/configuration.md) — versioned JSON and environment secrets
- [Deployment and operations](operators/operations.md) — profiles, monitoring, HA, and troubleshooting
- [Security](operators/security.md) — required production controls and threat model
- [Runtime administration](operators/runtime-administration.md) — policy changes without restarts
- [Admin API reference](operators/admin-api.md) — Config/Admin endpoints
- [Object storage and receipts](operators/object-storage-receipts.md) — receipt lifecycle and storage

### Developers

- [Developers](developers/index.md) — toolchain, checks, first change, and release
- [Development and contribution guide](developers/development.md) — setup, workflow, and cross-project flow
- [Verification strategy](developers/test-strategy.md) — what the CI checks prove
- [Documentation policy](developers/documentation-policy.md) — reporting documentation issues
- [ADR 0001: one deployment is one trust boundary](developers/decisions/0001-deployment-trust-boundary.md)
- [ADR 0002: NATS is the only required service](developers/decisions/0002-required-and-optional-services.md)
- [ADR 0003: ordered headers and bounded protocol streams](developers/decisions/0003-protocol-and-stream-invariants.md)
- [ADR 0004: JetStream runtime state and receipt verification](developers/decisions/0004-runtime-state-and-receipts.md)

The source is available under the [MIT License](../LICENSE).
