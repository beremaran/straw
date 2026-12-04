# Development and contribution guide

This page is the contributor handbook for the Straw monorepo. The root
[SECURITY.md](../../SECURITY.md) describes private vulnerability reporting. Follow the root
[Code of Conduct](../../CODE_OF_CONDUCT.md) when contributing.

## Set up

The canonical toolchain pin is [`.tool-versions`](../../.tool-versions) at the repository
root:

| Tool | Version |
| --- | --- |
| Go | 1.26.5 |
| uv | 0.9.26 |
| buf | 1.50.0 |
| protoc | 33.5 |
| protoc-gen-go | 1.36.10 |
| golangci-lint | 2.12.2 |

Python is pinned separately in [`.python-version`](../../.python-version) (3.13). You also
need Docker with Compose v2 and `make`.

The module-level `go` directives differ: `server/go.mod` declares `go 1.26.5`, while
`bindings/go/go.mod` and `sdks/go/go.mod` declare `go 1.25.0` as their minimums. Install the
`.tool-versions` toolchain (Go 1.26.5) and build through the workspace; the workspace
toolchain satisfies every module minimum.

Make targets assume the pinned tools are on your `PATH`; local installs land in `~/.local/bin` —
add it to your `PATH` if missing.

```sh
git clone https://git.kwilabs.net/straw/straw-monorepo.git
cd straw-monorepo
pre-commit install
cd server
make dev
make check
```

Run `pre-commit install` once per checkout (install pre-commit with `uv tool install pre-commit`
if missing): it enables the Go format, Python format, and docs-links hooks that run on every commit.

Use `make help` to list maintained commands. The default stack uses ports 4222, 8222, 8080,
and 9090. See the [deployment guide](../operators/operations.md#local-development) for host port overrides.

## Repository map

- `cmd/control`, `cmd/egress`, `cmd/straw`: process composition, flags, lifecycle, and health for the three binaries.
- `internal/control`, `internal/egress`: request pipeline and worker executor; runtime behavior belongs here, not in
  `cmd`.
- `internal/config`, `internal/natsx`, `internal/receipt`, `internal/objectstore`: configuration, NATS transport,
  receipt lifecycle, and object storage.
- `deploy/local`, `deploy/production`: supported development stack and the adaptable production example.
- `docs`: the shipped manual.
- Protocol source, generated bindings, and the Go/Python SDKs live under the repository root. See the
  [repository workspace and toolchain table](../../COMPATIBILITY.md#repository-workspaces-and-toolchains); never copy
  or hand-edit generated bindings.

`make lint` runs depguard rules from the root `.golangci.yml` to enforce internal package direction.

## Trunk-based workflow

The repository uses trunk-based development: commit and push directly to `main`. Do not create
feature branches or pull requests; the root [agent guide](../../AGENTS.md) is canonical.
Pull requests remain an optional mechanism for out-of-tree changes, such as contributions from
a fork without push access.

Make each change:

1. Keep it inside one project unless it changes a contract between projects.
2. Add the smallest test that demonstrates the behavior.
3. Keep changes within existing package boundaries where possible.
4. Update `docs` and `CHANGELOG.md` when public behavior changes.
5. Never include credentials, production traffic, or customer data.

Run the checks for your change before you push:

```sh
make check                    # from the repository root
make production-deploy-check  # from server/ when deployment or configuration changed
uv run ruff format .          # from the repository root for Python changes
```

Choose broader evidence by risk — race, fuzz, conformance, profile, or HA drills — using the
[verification strategy](test-strategy.md). Python SDK checks run from the sibling SDK project:

```sh
make -C ../sdks/python check
```

Python SDK development and tests happen in `sdks/python` of the monorepo, which shares the
root `uv.lock`.

Write commit summaries in the imperative and state the problem, the chosen boundary, the
verification, and the compatibility or operational effects. Never bypass hooks with
`--no-verify`.

## Cross-project contract changes

A change to `proto/` reaches every consumer in the same commit:

1. Edit the protocol in `proto/` — schema, conformance fixtures, and the root `CHANGELOG.md`
   together.
2. Regenerate the bindings from the repository root: `make generate`.
3. Commit the regenerated bindings in the same commit. Never edit generated files
   (`*.pb.go`, `*_pb2.py`, `*_pb2.pyi`).
4. Update [COMPATIBILITY.md](../../COMPATIBILITY.md) when the change alters supported
   versions or compatibility guarantees.
5. Before releasing, run `make published-deps-check` from the repository root. It builds the
   public SDKs against their released dependency pins outside the workspaces, so standalone
   installs keep working.

Release order is `bindings/*`, then `sdks/*`, then `server`; release a binding before the SDK
that pins it when its pinned dependency changes. Tags are pushed on `main` as
`<project-path>/v<version>`, such as `bindings/go/v0.5.1` or `server/v0.3.1`. The server
release uses workspace sources, so it does not depend on released SDK or binding tags. See the
root [release guide](../../README.md#releases).

## Change a public contract

Public contracts include static config, runtime snapshots, REST routes and JSON, stable errors, CLI flags and output,
metrics, protobuf/NATS messages, SDK behavior, container behavior, and compatibility guarantees. For a contract change,
add positive and negative tests, update the normative page under `docs`, classify the change in `CHANGELOG.md`,
run `make public-surface-check`, and exercise a representative request or maintained example. When protocol fixtures
change, run `make check` from the repository root to validate fixture JSON and confirm that each consumer has the same
fixtures. Follow the root [compatibility guide](../../COMPATIBILITY.md) for release guarantees.

## Releases

CI runs on pushes to `main` and on pull requests to it. Fast public CI does not receive release
credentials. Push a `<project-path>/v<version>` tag on `main` to run the release workflow for
that project. See the root [release guide](../../README.md#releases). Documentation changes
follow the [documentation policy](documentation-policy.md).
