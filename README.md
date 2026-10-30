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

Projects use each other from this checkout, not from published releases:

- Go uses the workspace in `go.work`.
- Python uses the uv workspace in the root `pyproject.toml`, with one `uv.lock`.

A change to `proto/` reaches every consumer in the same commit.

## Common tasks

Regenerate the bindings after you edit `proto/`:

```sh
make generate
```

Check that the bindings and fixture copies match `proto/`, then run the checks
that work on Linux:

```sh
make check
```

Each project keeps its own `Makefile` and README. Run its targets from its
directory.

## CI

Forgejo Actions runs the workflows in `.forgejo/workflows/`. Each one runs only
when its folders change:

- `straw.yml` covers `proto/`, the Go and Python bindings and SDKs, and `server/`.
- `harvester.yml` covers `tools/harvester/`.
- `playwright-stealth.yml` covers `tools/playwright_stealth/`.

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
manifest. It also fails if the project does not build and pass its tests
against the in-repo versions it pins, as a user would install it.
`scripts/check-published-deps.sh` runs that check. So release in dependency
order: `bindings/*`, then `sdks/*`, then `server`. Bump a pin only to a
version that is already tagged.

To install:

- Go: `go get git.kwilabs.net/straw/straw-monorepo/sdks/go@v0.5.0`. The
  default proxy works. Versions before v0.5.0 use the old
  `github.com/beremaran/straw-*` module paths.
- Python: add the index `https://git.kwilabs.net/api/packages/straw/pypi/simple`
  next to PyPI.
- Swift: see [straw-apple](https://git.kwilabs.net/straw/straw-apple).
