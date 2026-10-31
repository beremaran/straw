# Development and contribution guide

This page is the contributor handbook for the Straw server. The root [SECURITY.md](../../../SECURITY.md) describes
private vulnerability reporting. Follow the root [Code of Conduct](../../../CODE_OF_CONDUCT.md) when contributing.

## Set up

Use the Go version declared by `go.mod`, Docker with Compose v2, `make`, and `golangci-lint`. Python changes also need
Python 3.13 and uv. Harvester changes need Node.js 22 and npm. The root `.tool-versions` and `.python-version` list the
versions used by CI.

```sh
git clone https://git.kwilabs.net/straw/straw-monorepo.git
cd straw-monorepo/server
make dev
make check
```

Use `make help` to list maintained commands. The default stack uses ports 4222, 8222, 8080, and 9090. See the
[deployment guide](operations.md#local-development) for host port overrides.

## Repository map

- `cmd/control`, `cmd/egress`, and `cmd/straw` contain process composition, flags, lifecycle, and health.
- `internal/control`, `internal/egress`, `internal/config`, `internal/natsx`, `internal/receipt`, and `internal/objectstore`
  contain request handling, worker execution, configuration, transport, receipt lifecycle, and object storage.
- `deploy/local` contains the supported development stack. `deploy/production` contains an adaptable example.
- `docs/public` contains the shipped manual. Protocol source, bindings, and Go/Python SDKs live in the repository root.
  See the root [workspace and toolchain table](../../../COMPATIBILITY.md#repository-workspaces-and-toolchains). Never copy or
  hand-edit generated bindings.

`make dependency-check` enforces the direct-import graph and exact external module pins. Stop before adding a dependency.
If a new boundary is required, explain it in an issue and update the relevant ADR and compatibility guide in the same change.

## Make a change

Search open issues and pull requests first. Open an issue before a large behavior change, a new dependency, or a protocol
change. Keep each pull request focused. Never include credentials, production traffic, or customer data.

1. Branch from the current default branch.
2. Add the smallest test that demonstrates the behavior.
3. Keep changes within existing package boundaries where possible.
4. Update `docs/public` and `CHANGELOG.md` when public behavior changes.
5. Run the checks below before opening a pull request.

```sh
make check
make production-deploy-check
```

For tagged Python SDK integration, use the root workspace and lockfile:

```sh
uv sync --frozen
uv run --frozen python -m unittest discover integration/python
```

Python SDK development happens in `../sdks/python`.

## Choose verification by risk

Start with a focused check, then add broader evidence when the affected claim needs it.

| Change | Focused evidence | Broader evidence |
| --- | --- | --- |
| Control, Egress, CLI, config, or receipt | `go test ./internal/<package> -run TestName` | `make check` |
| Concurrency, cancellation, streams, or shared state | focused Go test | `make race` |
| Parsers or state machines | unit test or fuzz seed | `make fuzz-smoke` |
| Protocol fixture or binding compatibility | producer/consumer test | `make conformance` |
| Default, admin, or receipt deployment | representative request and profile checks in isolated staging | `make production-deploy-check` |
| HA or recovery | failure and restore drills in isolated staging | `make production-deploy-check` for Compose validation |
| Production config or TLS | focused render check | `make production-deploy-check`; verify the managed certificate and readiness path in staging |
| Public docs or examples | focused command where applicable | `make docs-check` and `make check` |

Never run destructive profile or recovery checks against shared infrastructure. Use an isolated staging deployment for
profile and recovery verification.

## Change a public contract

Public contracts include static config, runtime snapshots, REST routes and JSON, stable errors, CLI flags and output,
metrics, protobuf/NATS messages, SDK behavior, container behavior, and compatibility guarantees. For a contract change,
add positive and negative tests, update the normative page under `docs/public`, classify the change in `CHANGELOG.md`,
run `make public-surface-check`, and exercise a representative request or maintained example. Update the conformance
manifest and run `make conformance` when protocol fixtures change. Follow the root
[compatibility guide](../../../COMPATIBILITY.md) for release guarantees.

## Pull requests and releases

Explain the problem, the chosen boundary, verification, and compatibility or operational effects. Add screenshots only
when they clarify a documentation or UI change. Use imperative commit summaries. Never bypass hooks with `--no-verify`.

CI runs on pushes to `main` and pull requests. Fast public CI does not receive release credentials. Push a
`server/v<version>` tag on `main` to run the server release workflow. See the root
[release guide](../../../README.md#releases).
Documentation changes follow the [documentation policy](documentation-policy.md).
