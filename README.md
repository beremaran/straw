# Straw monorepo

This repository holds the Straw egress proxy, its protocol, SDKs, egress apps,
and the tools around them. Each directory was a separate repository. Its full
history and tags came along, with tags renamed to `<old-repo>/<tag>`.

| Path | Former repository | What it is |
| --- | --- | --- |
| `server/` | straw-oss | Control plane and egress worker (Go) |
| `proto/` | straw-protos | Protocol definitions and conformance fixtures |
| `bindings/go/` | straw-protos-go | Go bindings generated from `proto/` |
| `bindings/python/` | straw-protos-python | Python bindings generated from `proto/` |
| `bindings/swift/` | straw-protos-swift | Swift bindings generated from `proto/` |
| `sdks/go/` | straw-sdk-go | Go client and egress SDK |
| `sdks/python/` | straw-sdk-python | Python client and egress SDK |
| `sdks/ios/` | straw-sdk-ios | Swift client and egress SDK |
| `egress/macos/` | straw-egress-macos | macOS egress app |
| `egress/ios/` | straw-egress-ios | iPad egress app |
| `libs/impersonator/` | straw-impersonator | Go wrapper over libcurl-impersonate |
| `docs/research/` | straw-metadocs | Research notes |
| `tools/harvester/` | harvester | Browser rendering worker |
| `tools/playwright_stealth/` | playwright_stealth | Playwright stealth fork |

`repos.tsv` holds the same mapping. `scripts/import-repos.sh` built this
history from it, and `make verify-import` checks every import against its
source repository.

Unmerged branches listed in `branches.tsv` came over as `<old-repo>/<branch>`,
with files under the same folder. `scripts/import-branches.sh` brought them
over and checks them against their source.

## How the parts connect

Projects use each other from this checkout, not from published releases:

- Go uses the workspace in `go.work`.
- Python uses `[tool.uv.sources]` path entries in `sdks/python` and `server`.
- Swift uses `.package(path:)` in `sdks/ios`.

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
directory. The Swift packages and the macOS app need macOS to build.

## CI

Forgejo Actions runs the workflows in `.forgejo/workflows/`. Each one runs only
when its folders change:

- `straw.yml` covers `proto/`, the Go and Python bindings and SDKs, and `server/`.
- `harvester.yml` covers `tools/harvester/`.
- `playwright-stealth.yml` covers `tools/playwright_stealth/`.

No runner has macOS, so nothing checks the Swift packages or the macOS app.

## Releases

Push a tag named `<project-path>/v<version>`, such as `server/v0.3.1` or
`sdks/python/v0.2.2`. `.forgejo/workflows/release.yml` runs
`scripts/ci/release.sh`, which publishes to the straw package registry at
https://git.kwilabs.net/straw/-/packages:

| Tag prefix | Publishes |
| --- | --- |
| `server/v` | `straw-control` and `straw-egress` images, plus binaries in the generic package `straw` |
| `tools/harvester/v` | `harvester` image. Pushes to `main` also publish `harvester:edge` |
| `bindings/go/v`, `sdks/go/v` | Go modules |
| `bindings/python/v`, `sdks/python/v`, `tools/playwright_stealth/v` | Python packages |
| `bindings/swift/v`, `sdks/ios/v` | Swift packages `straw.straw-protos-swift` and `straw.straw-sdk-ios` |

Python and Swift releases fail if the tag disagrees with the version in the
project's manifest.

To use the registry:

- Go: `GOPROXY=https://git.kwilabs.net/api/packages/straw/go,direct`. Versions
  that also exist on GitHub match `sum.golang.org`. Newer ones need
  `GONOSUMDB=github.com/beremaran/*`.
- Python: add the index `https://git.kwilabs.net/api/packages/straw/pypi/simple`
  next to PyPI.
- Swift: `swift package-registry set https://git.kwilabs.net/api/packages/straw/swift`.
