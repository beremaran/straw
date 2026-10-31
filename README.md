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
| `sdks/python/` | straw-sdk-python | Python client and egress SDK |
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

The repository uses these dependency models:

- The server uses the Go workspace in `go.work` for in-repo bindings and SDKs. Its Docker and release builds use the
  repository root as the workspace, so they compile the same sources as local builds.
- Public Go SDKs keep released-version pins for their in-repo dependencies. `make published-deps-check` verifies those
  pins outside the workspace.
- Python uses the uv workspace in the root `pyproject.toml`, with one `uv.lock`.

A change to `proto/` reaches every consumer in the same commit.

Compatibility rules for protocol, SDK, and runtime releases live in [COMPATIBILITY.md](COMPATIBILITY.md).

## Common tasks

Regenerate the bindings after you edit `proto/`:

```sh
make generate
```

Check that the bindings and fixture copies match `proto/`, then run the checks
for `proto/`, the bindings, the SDKs, and `server/`:

```sh
make check
```

Each project keeps its own `Makefile` and README. Run its targets from its
directory.

## CI

Forgejo Actions runs `.forgejo/workflows/ci.yml` on every push to `main` and
every pull request. Its first job checks `.tool-versions` and action pins,
then `scripts/ci/changed.sh` picks the job groups the change touches:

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
manifest. The public Go and Python SDK releases also build and test against
their released-version pins. `scripts/check-published-deps.sh` runs those
checks. Release bindings before SDKs when an SDK pin changes. The server builds
against the checkout workspace, including in Docker, and does not pin released
versions of the in-repo Go modules.

To install:

- Go: `GOPRIVATE=git.kwilabs.net go get git.kwilabs.net/straw/straw-monorepo/sdks/go@v0.5.0`.
  `git.kwilabs.net` has no public DNS record, so the public Go proxy and
  checksum database cannot reach it. `GOPRIVATE` makes Go fetch from the forge
  directly. Versions before v0.5.0 use the old `github.com/beremaran/straw-*`
  module paths.
- Python: add the index `https://git.kwilabs.net/api/packages/straw/pypi/simple`
  next to PyPI.
- Swift: see [straw-apple](https://git.kwilabs.net/straw/straw-apple).
