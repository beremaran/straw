# Straw monorepo

This repository holds the Straw egress proxy, its protocol, and SDKs. Each
directory was a separate repository. Its full
history and tags came along, with tags renamed to `<old-repo>/<tag>`.

| Path | Former repository | What it is |
| --- | --- | --- |
| `server/` | straw-oss | Control plane and egress worker (Go) |
| `proto/` | straw-protos | Protocol definitions and conformance fixtures |
| `bindings/go/` | straw-protos-go | Go bindings generated from `proto/` |
| `bindings/python/` | straw-protos-python | Python bindings generated from `proto/` |
| `sdks/go/` | straw-sdk-go | Go client and egress SDK |
| `sdks/python/` | straw-sdk-python | Python REST client |

The Swift bindings, the iOS SDK, and the macOS and iPad egress apps moved on to
[straw-apple](https://git.kwilabs.net/straw/straw-apple) with their history.
Their Swift code still generates from `proto/` here.

The import scripts, `repos.tsv`, and `branches.tsv` live in the history before
they were removed. Imported tags keep the `<old-repo>/<tag>` names. Imported
branches are named `<old-repo>/<branch>`.

## Documentation

The Straw manual — end-user, operator, and developer paths, plus the full page
map — starts at [docs/index.md](docs/index.md).

## How the parts connect

Workspace builds use local sources from this checkout. Go uses the modules in
`go.work`, and Python uses the uv workspace in the root `pyproject.toml` with
one `uv.lock`. The server's Go builds, including Docker and release builds,
use `go.work`. Its `check` target syntax-checks the Python SDK example
through the root uv workspace. The server's `go.mod` has no released-version
pins for in-repo Go modules.

The Go SDK manifest keeps a released-version pin for its in-repo binding
dependency, and the workspace maps it to the local source for monorepo
builds. The Python SDK has no in-repo dependencies.
`scripts/check-published-deps.sh` checks the SDKs outside the workspaces
against the released pins, so standalone SDK installs remain compatible with
published libraries.

A change to `proto/` reaches every consumer in the same commit.

The protocol and generated Go and Python binding release history is in
[`proto/CHANGELOG.md`](proto/CHANGELOG.md). Binding packages do not ship separate changelogs.

Compatibility rules for protocol, SDK, and runtime releases live in [COMPATIBILITY.md](COMPATIBILITY.md).

## Common tasks

Regenerate the bindings after you edit `proto/`:

```sh
make generate
```

Check generated bindings, then run the checks for `proto/`, the bindings, the
SDKs, and `server/`. Conformance tests read the shared fixtures from
`proto/conformance/fixtures`:

```sh
make check
```

Each project keeps its own `Makefile` and README. Run its targets from its
directory.

## Go versions

The `bindings/go` and `sdks/go` modules require Go 1.25.0 or newer. Their
`go.mod` files declare this minimum. The repository pins Go 1.26.5 as its
development and CI toolchain in `.tool-versions`; `go.work` and `server/go.mod`
also declare Go 1.26.5 for the workspace and server.

## CI

Forgejo Actions runs `.forgejo/workflows/ci.yml` on every push to `main` and
every pull request (plus manual dispatch). All three check jobs run on every
change: the `libraries` job runs `make check-libraries` and the supported
Python version checks, and the `server` job runs the server checks. The
`stack` job builds the local Compose stack, then runs one request through the
REST API, one CONNECT through the forward-proxy ingress, and the shipped
curl and CLI examples against the stack. The `ok` job aggregates only the
`libraries` and `server` jobs and fails if either of them failed, so make
`CI / ok` the one required check. The `stack` job is advisory: until it
proves stable on the live runner it is not aggregated into `ok`, so a stack
failure does not fail the required check. Check runner state with
`scripts/ci/runner-status.sh` (anonymous read API, no token needed).

Tool versions live in `.tool-versions` and `.python-version`.

`scripts/ci/install-tools.sh` provisions every tool (uv, buf, protoc,
protoc-gen-go, golangci-lint, and the pinned Go) for local development and CI:
per-platform asset URLs for Linux x86_64, macOS arm64/amd64, the pinned
Linux URLs unchanged, and a Go bootstrap that runs only when setup-go has
not already provided the pinned toolchain (no download in CI).

## Releases

Push a tag named `<project-path>/v<version>`, such as `server/v0.3.1` or
`sdks/python/v0.2.1`, on a commit in `main`. `.forgejo/workflows/release.yml`
runs `scripts/ci/release.sh`. It runs the project's checks, then publishes to
the straw package registry at https://git.kwilabs.net/straw/-/packages:

| Tag prefix | Publishes |
| --- | --- |
| `server/v` | `straw-control` and `straw-egress` images, plus binaries in the generic package `straw` |
| `bindings/go/v`, `sdks/go/v` | Nothing to upload. The tag is the Go module version |
| `bindings/python/v`, `sdks/python/v` | Python packages |

A release fails if the tag disagrees with the version in the project's
manifest. The server release runs `make -C server check` before it builds and
publishes its artifacts. The Go and Python SDK releases check their released
dependency pins with `scripts/check-published-deps.sh`. Release bindings before
an SDK when its pinned dependency changes. Cutting a project's tag updates the
supported matrix in [COMPATIBILITY.md](COMPATIBILITY.md) in the same commit. The
server release uses workspace
sources, so it does not depend on released SDK or bindings tags. Record protocol
and binding release notes in [`proto/CHANGELOG.md`](proto/CHANGELOG.md).

To install:

- Go: `GOPRIVATE=git.kwilabs.net go get git.kwilabs.net/straw/straw-monorepo/sdks/go@v0.5.0`.
  `git.kwilabs.net` has no public DNS record, so the public Go proxy and
  checksum database cannot reach it. `GOPRIVATE` makes Go fetch from the forge
  directly. Versions before v0.5.0 use the former `github.com/beremaran/straw-*`
  module paths.
- Python: add the index `https://git.kwilabs.net/api/packages/straw/pypi/simple`
  next to PyPI.
- Swift: see [straw-apple](https://git.kwilabs.net/straw/straw-apple).
