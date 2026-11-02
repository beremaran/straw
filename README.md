# Straw monorepo

This repository holds the Straw egress proxy, its protocol, SDKs,
and the tools around them. Each directory was a separate repository. Its full
history and tags came along, with tags renamed to `<old-repo>/<tag>`.

| Path | Former repository | What it is |
| --- | --- | --- |
| `server/` | straw-oss | Control plane and egress worker (Go) |
| `proto/` | straw-protos | Protocol definitions and conformance fixtures |
| `bindings/go/` | straw-protos-go | Go bindings generated from `proto/` |
| `bindings/python/` | straw-protos-python | Python bindings generated from `proto/` |
| `sdks/go/` | straw-sdk-go | Go client and egress SDK |
| `sdks/python/` | straw-sdk-python | Python REST client |
| `docs/research/` | straw-metadocs | Research notes |
| `tools/harvester/` | harvester | Browser rendering worker |
| `tools/playwright_stealth/` | playwright_stealth | Playwright stealth fork |

The Swift bindings, the iOS SDK, and the macOS and iPad egress apps moved on to
[straw-apple](https://git.kwilabs.net/straw/straw-apple) with their history.
Their Swift code still generates from `proto/` here.

The import scripts, `repos.tsv`, and `branches.tsv` live in the history before
they were removed. Imported tags keep the `<old-repo>/<tag>` names. Imported
branches are named `<old-repo>/<branch>`.

## How the parts connect

Workspace builds use local sources from this checkout. Go uses the modules in
`go.work`, and Python uses the uv workspace in the root `pyproject.toml` with
one `uv.lock`. The server's Go builds, including Docker and release builds,
use `go.work`. Its Python runtime uses the root uv workspace, which maps the
`straw-sdk` dependency in `server/pyproject.toml` to the local SDK. The
server's `go.mod` has no released-version pins for in-repo Go modules.

The Go and Python SDK manifests keep released-version pins for their in-repo
library dependencies. The workspace maps those dependencies to local sources
for monorepo builds. `scripts/check-published-deps.sh` checks the SDKs outside
the workspaces against the released pins, so standalone SDK installs remain
compatible with published libraries.

A change to `proto/` reaches every consumer in the same commit.

The protocol and generated Go and Python binding release history is in
[`proto/CHANGELOG.md`](proto/CHANGELOG.md). Binding packages do not ship separate changelogs.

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

## CI

Forgejo Actions runs `.forgejo/workflows/ci.yml` on every push to `main` and
every pull request. Its first job runs `scripts/ci/changed.sh` to pick the job
groups the change touches:

- `straw` covers `proto/`, `bindings/`, `sdks/`, `server/`, and the root
  build files. It runs `make check-libraries` and `make -C server check`.
- `harvester` covers `tools/harvester/`.
- `playwright` covers `tools/playwright_stealth/`.

Changes to `scripts/ci/`, `.tool-versions`, or `ci.yml` run every group. The
`ok` job always runs and fails if any job failed, so make `CI / ok` the one
required check.

Tool versions live in `.tool-versions` and `.python-version`.

## Releases

Push a tag named `<project-path>/v<version>`, such as `server/v0.3.1` or
`sdks/python/v0.2.2`, on a commit in `main`. `.forgejo/workflows/release.yml`
runs `scripts/ci/release.sh`. It runs the project's checks, then publishes to
the straw package registry at https://git.kwilabs.net/straw/-/packages:

| Tag prefix | Publishes |
| --- | --- |
| `server/v` | `straw-control` and `straw-egress` images, plus binaries in the generic package `straw` |
| `tools/harvester/v` | `harvester` image. Pushes to `main` also publish `harvester:edge` |
| `bindings/go/v`, `sdks/go/v` | Nothing to upload. The tag is the Go module version |
| `bindings/python/v`, `sdks/python/v`, `tools/playwright_stealth/v` | Python packages |

A release fails if the tag disagrees with the version in the project's
manifest. The server release runs `make -C server check` before it builds and
publishes its artifacts. The Go and Python SDK releases check their released
dependency pins with `scripts/check-published-deps.sh`. Release bindings before
an SDK when its pinned dependency changes. The server release uses workspace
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
