# Development and contribution guide

This page is the contributor handbook for the Straw server. The root [SECURITY.md](../../../SECURITY.md) describes
private vulnerability reporting. Follow the root [Code of Conduct](../../../CODE_OF_CONDUCT.md) when contributing.

## Set up

Required for all changes: Go at the exact version declared by `go.mod`, Docker with Compose v2, `make`, and
`golangci-lint`. Python changes also require Python 3.13 and uv.

```sh
git clone https://git.kwilabs.net/straw/straw-monorepo.git
cd straw-monorepo/server
make dev
make check
```

Use `make help` to list maintained commands. The default stack uses ports 4222, 8222, 8080, and 9090. See the
[deployment guide](operations.md#local-development) for host port overrides.

## Repository map

- `cmd/control`, `cmd/egress`, `cmd/straw`: process composition, flags, lifecycle, and health for the three binaries.
- `internal/control`, `internal/egress`: request pipeline and worker executor; runtime behavior belongs here, not in
  `cmd`.
- `internal/config`, `internal/natsx`, `internal/receipt`, `internal/objectstore`: configuration, NATS transport,
  receipt lifecycle, and object storage.
- `deploy/local`, `deploy/production`: supported development stack and the adaptable production example.
- `docs/public`: the shipped manual.
- Protocol source, generated bindings, and the Go/Python SDKs live under the repository root. See the
  [repository workspace and toolchain table](../../../COMPATIBILITY.md#repository-workspaces-and-toolchains); never copy
  or hand-edit generated bindings.

`make lint` runs depguard rules from the root `.golangci.yml` to enforce internal package direction.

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

Choose broader evidence by risk — race, fuzz, conformance, profile, or HA drills — using the
[verification strategy](test-strategy.md). Python SDK checks run from the sibling SDK project:

```sh
make -C ../sdks/python check
```

Python SDK development and tests happen in `sdks/python` of the monorepo, which shares the root `uv.lock`.

## Change a public contract

Public contracts include static config, runtime snapshots, REST routes and JSON, stable errors, CLI flags and output,
metrics, protobuf/NATS messages, SDK behavior, container behavior, and compatibility guarantees. For a contract change,
add positive and negative tests, update the normative page under `docs/public`, classify the change in `CHANGELOG.md`,
run `make public-surface-check`, and exercise a representative request or maintained example. When protocol fixtures
change, run `make check` from the repository root to validate fixture JSON and confirm that each consumer has the same
fixtures. Follow the root [compatibility guide](../../../COMPATIBILITY.md) for release guarantees.

## Pull requests and releases

Explain the problem, the chosen boundary, verification, and compatibility or operational effects. Add screenshots only
when they clarify a documentation or UI change. Use imperative commit summaries. Never bypass hooks with `--no-verify`.

CI runs on pushes to `main` and pull requests. Fast public CI does not receive release credentials. Push a
`server/v<version>` tag on `main` to run the server release workflow. See the root
[release guide](../../../README.md#releases).
Documentation changes follow the [documentation policy](documentation-policy.md).
