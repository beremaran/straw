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

Straw is designed for one trusted deployment boundary. It does not include tenants, accounts, billing, quotas, or an
analytics database. NATS is the only required backing service. Optional JetStream and object-storage profiles add
durable runtime policy, shared Control coordination, and large-body receipts.

## Start here

1. Follow the [quickstart](end-users/quickstart.md) to run Straw locally and send a request.
2. Choose [a released build](operators/installation.md) or run the local Compose stack.
3. Read the [architecture](architecture.md) and [request API](end-users/request-api.md).
4. Review [configuration](operators/configuration.md), [deployment and operations](operators/operations.md), and [security](operators/security.md)
   before exposing Control outside a development machine.
5. Use [runtime administration](operators/runtime-administration.md) when policy must change without restarts.
6. Use the [development and contribution guide](developers/development.md) to change the server.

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

The source is available under the [MIT License](../LICENSE).
