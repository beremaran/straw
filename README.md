# Straw

Straw is a self-hosted egress proxy. Your applications send their outbound
HTTP and HTTPS traffic to a Straw control plane, which authenticates and
validates each request, applies your deployment policy, and hands it to an
egress worker that makes the real call to the destination. One place to put
authentication, allow/deny policy, timeouts, and observability in front of
everything leaving your network.

## How it works

```mermaid
flowchart LR
  App["Your application"] -->|"REST or HTTP/HTTPS proxy"| Control["Control"]
  Control <-->|"NATS request/reply"| NATS[("NATS")]
  NATS <--> Egress["Egress worker"]
  Egress -->|"HTTP/HTTPS"| Dest["Destination"]
  Control -.-> Obs["health, readiness, Prometheus metrics"]
```

**Control** exposes the REST request API and an HTTP/HTTPS proxy ingress. It
validates authentication and input, applies the deployment policy, selects a
healthy worker, and relays request, response, and tunnel frames. **Egress
workers** carry out the outbound calls and register with Control over NATS.
A deployment can add JetStream for shared runtime configuration and
high-availability coordination, and object storage for response receipts.

## Repository layout

This monorepo holds the server, the protocol it speaks, the generated
bindings, and the client SDKs.

| Path                | What it is                                          |
| ------------------- | --------------------------------------------------- |
| `server/`           | Control plane and egress worker (Go)                |
| `proto/`            | Protocol definitions and conformance fixtures       |
| `bindings/go/`      | Go bindings generated from `proto/`                 |
| `bindings/python/`  | Python bindings, generated in CI only, not published |
| `sdks/go/`          | Go client and egress SDK                            |
| `sdks/python/`      | Python REST client (`straw-sdk`)                    |

The Swift bindings and the macOS and iOS egress apps are maintained separately.

## Quickstart

Bring up a local stack — Control, an egress worker, and NATS — with:

```sh
make -C server dev
```

Send your first request through the REST API. The local stack sets the
development token `local-dev-token`, so send it as a bearer token:

```sh
curl -sS -H "Content-Type: application/json" \
  -H "Authorization: Bearer local-dev-token" \
  -d '{"method":"GET","url":"https://example.com"}' \
  http://localhost:8080/api/v1/requests
```

The same request from the bundled CLI:

```sh
go build -o straw ./server/cmd/straw
STRAW_AUTH_TOKEN=local-dev-token ./straw request --url https://example.com --timeout-ms 15000
```

The same request through the forward proxy with `curl`, using the
proxy userinfo form. The username is ignored; the password is the
deployment token:

```sh
curl -sS --proxy "http://user:local-dev-token@localhost:8080" https://example.com/
```

Control listens on `:8080` for the request API and `:9090` for health,
readiness, and Prometheus metrics. When you are done, `make -C server down`
takes the stack back down. The `server/deploy/` tree holds the local, CI,
production, and monitoring configurations; `server/examples/` holds runnable
curl, CLI, and Go examples.

Control requires a deployment token at startup and has no unauthenticated
mode. See [SECURITY.md](SECURITY.md) for the identity and scope model.

## Configuration

Each process reads one JSON config file (`config_version: "v1"`), passed
with `-config` and mounted at `/etc/straw/control.json` or
`/etc/straw/egress.json` in the Compose stacks:

- Local: `server/deploy/local/control.json` and
  `server/deploy/local/egress.json`.
- Production: `server/deploy/production/control.json` and
  `server/deploy/production/egress.json`.

Secrets are referenced by environment variable name, never stored in the
config file: `STRAW_AUTH_TOKEN` for the request API and proxy ingress,
`STRAW_ADMIN_TOKEN` when runtime administration is enabled, and
`STRAW_NATS_USER` / `STRAW_NATS_PASSWORD` for NATS. See
[docs/architecture.md](docs/architecture.md) for what each section does,
and the wire contract in [`proto/`](proto/).

## Client SDKs

### Go

```go
import straw "github.com/beremaran/straw/sdks/go"

client := straw.NewClient("http://localhost:8080", os.Getenv("STRAW_AUTH_TOKEN"))
response, err := client.Do(ctx, straw.Request{
    Method:    "GET",
    URL:       "https://example.com",
    TimeoutMs: 15_000,
})
```

```sh
go get github.com/beremaran/straw/sdks/go
```

### Python

The client ships as the `straw-sdk` distribution and imports as `straw`.

```python
from straw import Client, Request

client = Client("http://localhost:8080", os.getenv("STRAW_AUTH_TOKEN", ""))
response = client.do(Request(method="GET", url="https://example.com", timeout_ms=15_000))
```

```sh
pip install straw-sdk
```

## Development

The toolchain is pinned in `.tool-versions` (Go, Python, `uv`, `buf`,
`protoc`, `protoc-gen-go`, `golangci-lint`); `scripts/ci/install-tools.sh`
installs the pinned set.

```sh
make check            # generated-code drift, lint, tests across every library and the server
make generate         # regenerate bindings from proto/ after editing proto/
```

## Versions

Go has one toolchain pin: `golang` in `.tool-versions`. `go.work`, every
`go.mod`, and both Dockerfiles must declare that same version;
`scripts/check-go-versions.py`, run by `make check`, fails on any drift.
Bump all of them together.

The Python SDK is versioned in `sdks/python/pyproject.toml`; that `version`
is the source of truth for `straw-sdk`, and `uv.lock` must be regenerated
when it changes. `bindings/python` is a CI-only workspace member
(`package = false`), not a published package. `scripts/ci/release.sh`
refuses a tag whose version differs from the package's `pyproject.toml`.

Go releases publish in dependency order: `bindings/go` first, then
`sdks/go`, then `server`. `sdks/go` and `server` require a tagged
`bindings/go` release; the workspace overrides that pin with the local
checkout for development and Docker builds, while a `GOWORK=off` build
needs the published tag. `make published-deps-check` verifies the tags
exist before a dependent module is published.

Never edit generated files (`*.pb.go`, `*_pb2.py`, `*_pb2.pyi`) by hand —
change `proto/` and run `make generate`. See [CONTRIBUTING.md](CONTRIBUTING.md)
for the working agreement and [SECURITY.md](SECURITY.md) for reporting
vulnerabilities.

## License

Straw is released under the MIT License. See [LICENSE](LICENSE). The server
bundles third-party components; see [server/THIRD_PARTY_NOTICES.md](server/THIRD_PARTY_NOTICES.md).