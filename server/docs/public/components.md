# Components and provenance

Straw's six independently versioned MIT-licensed projects now live in this monorepo. The table records their
directories, release commits, and historical tags from before consolidation. Current Go and Python dependencies use
the monorepo module paths in `go.mod`, `pyproject.toml`, and `uv.lock`.

| Component | Repository / immutable tag | Release commit | Purpose and provenance |
| --- | --- | --- | --- |
| Straw runtime | [`server/`](https://git.kwilabs.net/straw/straw-monorepo/src/branch/main/server) / `server/v*` tag | release commit | Control, official Egress, CLI, deployment and manual |
| protocol source | [`proto/`](https://git.kwilabs.net/straw/straw-monorepo/src/commit/05a20233880f272f135849a178754ea7439e9b10/proto) / `straw-protos/v0.4.0` | `05a20233880f272f135849a178754ea7439e9b10` | canonical protocol 1.2 protobuf and conformance producer |
| Go binding | [`bindings/go/`](https://git.kwilabs.net/straw/straw-monorepo/src/commit/a24c19ea1e142bd6d9170d97f006862d3998edcb/bindings/go) / `straw-protos-go/v0.4.0` | `a24c19ea1e142bd6d9170d97f006862d3998edcb` | reproducibly generated from protocol `v0.4.0` |
| Go SDK | [`sdks/go/`](https://git.kwilabs.net/straw/straw-monorepo/src/commit/712c476ea1c93d6116791d1aa441b7e6d1b51831/sdks/go) / `straw-sdk-go/v0.4.0` | `712c476ea1c93d6116791d1aa441b7e6d1b51831` | REST client and protocol-minor-2 worker SDK |
| Python binding | [`bindings/python/`](https://git.kwilabs.net/straw/straw-monorepo/src/commit/1fc5e1f6aee4f696a705072d723d2887ba11b0a9/bindings/python) / `straw-protos-python/v0.4.0` | `1fc5e1f6aee4f696a705072d723d2887ba11b0a9` | reproducibly generated from protocol `v0.4.0` |
| Python SDK | [`sdks/python/`](https://git.kwilabs.net/straw/straw-monorepo/src/commit/f0570ffebde263d048135915ad16e0761757c88e/sdks/python) / `straw-sdk-python/v0.2.1` | `f0570ffebde263d048135915ad16e0761757c88e` | REST client; the tagged release also contains an unsupported worker package that current source removes |

Each project directory contains its own MIT `LICENSE`. Public SDK manifests pin released dependency tags. The server
builds against the Go workspace in the repository, including its Docker images; the conformance manifest names
protocol producers and consumers. A release changing protocol source publishes source, generated bindings, SDKs, then
Straw in that order. The release workflow publishes Straw binaries with checksums and an SBOM.
