# Straw

[![CI](https://git.kwilabs.net/straw/straw-monorepo/actions/workflows/ci.yml/badge.svg)](https://git.kwilabs.net/straw/straw-monorepo/actions?workflow=ci.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

Straw is a small, self-hosted HTTP/HTTPS egress proxy. Your application sends a request to Control, Control assigns
it over NATS to an Egress worker, and the worker makes the outbound request.

```mermaid
flowchart LR
  App["Application"] -->|REST or forward-proxy request| Control
  Control -->|assignment over NATS| Egress["Egress worker"]
  Egress -->|outbound HTTP/HTTPS| Dest["Destination"]
  Dest -->|response| Egress
  Egress -->|response frames| Control
  Control -->|HTTP response, JSON, receipt, or tunnel bytes| App
```

One deployment is one trust boundary. Straw has no tenants, accounts, RBAC, billing, quotas, or analytics database.
NATS is the only required backing service; optional JetStream and object-storage profiles provide durable runtime
configuration, multi-Control coordination, and large-body receipts respectively.

## Quickstart

Requirements: Git, Docker with Compose v2, `make`, Bash, and `curl`.

```sh
git clone https://git.kwilabs.net/straw/straw-monorepo.git
cd straw-monorepo/server
make dev
```

Then send a request:

```sh
curl -sS \
  -H 'Content-Type: application/json' \
  -d '{"method":"GET","url":"https://example.com"}' \
  http://localhost:8080/api/v1/requests
```

Or use Control as an HTTP/HTTPS forward proxy:

```sh
curl --proxy http://localhost:8080 https://example.com
```

The CLI and tagged SDKs expose the same per-request routing hints. For example:

```sh
straw request --url https://example.com --route-country AU --route-tag residential --sticky-session-id checkout-42
```

The local stack contains exactly NATS, Control, and one Egress worker. It needs no credentials or provisioning.

## Why Straw

- separate the application-facing API from the network that performs egress;
- scale outbound workers independently;
- preserve ordered and duplicate headers;
- bound request bodies, response bodies, and deadlines;
- apply the same routing rules, pool constraints, sticky-session behavior, and destination policy from REST, forward-proxy, and CONNECT ingress;
- optionally move large request and response bodies through verified expiring receipts;
- select any of 76 pinned `tls-client` v1.15.1 TLS/HTTP/2 fingerprint profiles without a runtime dependency on
  `tls-client` or `fhttp`;
- operate with Prometheus metrics, health endpoints, and JSON logs;
- deploy without an application database.

## Documentation

- [Full documentation](../docs/index.md) and [quickstart](../docs/end-users/quickstart.md)
- [Request API](../docs/end-users/request-api.md), [proxy ingress](../docs/end-users/proxy-ingress.md), [Go SDK](../docs/end-users/sdk-go.md), and [Python SDK](../docs/end-users/sdk-python.md)
- [Install and release](../docs/operators/installation.md)
- [Deployment and operations](../docs/operators/operations.md)
- [Security and threat model](../docs/operators/security.md)
- [Development and contribution guide](../docs/developers/development.md)
- [Compatibility](../COMPATIBILITY.md) and [security reporting](../SECURITY.md)

## Development

```sh
make check
make production-deploy-check
```

The supported development stack is in `deploy/local`; `deploy/production` is an adaptable example. See the
[Development and contribution guide](../docs/developers/development.md) for setup and contribution conventions.

## Project status

Straw is pre-1.0. The REST request API and HTTP/HTTPS proxy ingress are the primary supported surfaces; custom-worker
protocol packages are more likely to change between minor releases. See [ROADMAP.md](ROADMAP.md) and the
root [CHANGELOG.md](../CHANGELOG.md).

## License

[MIT](LICENSE) © 2026 Berke Arslan. Adapted third-party profile data is covered by
[THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).
