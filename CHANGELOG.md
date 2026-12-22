# Changelog

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project
adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

This monorepo publishes several independently versioned components. Each is
tagged as `<component>/v<version>` (for example `server/v0.4.0`); the version
numbers below are the components' own versions, not the repository's.

The release recipes in `scripts/ci/release.sh` cover `server`, `bindings/go`,
`sdks/go`, and `sdks/python`. Every tag for those components, and the last
`bindings/python` tag, is listed under Tagged releases below.
`scripts/check-changelog.sh` fails when a new tag for those components is
missing here. Tags that predate the monorepo publication (`harvester/*`,
`playwright_stealth/*`, `straw-oss/*`, `straw-protos*/*`, and the bare
`v1.x` root tags) belong to earlier projects and are not listed.

See [docs/upgrade.md](docs/upgrade.md) for upgrade and rollback steps.

## [Unreleased]

No changes yet.

## Tagged releases

### [server/v0.6.0] - 2026-12-22

- The proxy ingress accepts Basic proxy authentication
  (`curl --proxy http://user:token@...`), where the password is the
  deployment token and the username is ignored. Bearer proxy
  authentication is unchanged, and the request API, receipts, and admin
  API remain Bearer-only.

### [server/v0.5.0] - 2026-12-22

Breaking changes since `server/v0.4.0` (2026-12-03):

- Control now requires scoped deployment and admin tokens and fails startup
  on an empty or blank required token. The previous mode that accepted
  anonymous requests when `STRAW_AUTH_TOKEN` was empty is removed. Set an
  explicit token (the local and CI stacks use `local-dev-token`) and restart.
- Shipped local and production configs now select the JetStream
  `runtime_state` backend and start JetStream in NATS. Deployments that
  keep the `memory` backend must keep JetStream off or accept the new
  default in the shipped configs.
- Config loading now rejects invalid tuning and payload limits, and
  normalizes country codes once at load. Configs that loaded before may
  now fail with an error naming the offending field.

Added and changed:

- Observability: `trace_id` propagation and structured logging for
  dispatch, assignment, and egress events.
- Config JSON schemas under `server/deploy/schemas/` and named field paths
  in config errors.
- End-to-end coverage and hot-path benchmarks.
- Egress profiled address fallback, streaming response bodies, and shared
  HTTP/2 control handling; single TLS config constructor; control routing
  and worker runtime state derived from one model and one transition table.
- Go toolchain aligned on the single `golang` pin in `.tool-versions`
  (1.26.5), guarded by `make check`.
- Release checksums are written inside the per-run build directory, not a
  shared `/tmp` file.

### [sdks/go/v0.6.0] - 2026-12-22

Breaking changes since `sdks/go/v0.5.0` (2026-10-30):

- REST enum fields are typed (`BodyMode`, `ReceiptDirection`,
  `ReceiptState`, and related types) instead of `string`.
- `Request.Replayable` is `*bool`; the `ReplayableOverride` field is
  removed. Use `BoolPtr(false)` to disable replayability explicitly.

Added and changed:

- New exported `egressproto` package shared by the egress worker and
  server, with stream validation, envelope helpers, and credit handling.
- Pins `bindings/go/v0.7.0` and the `RuntimeConfigAckStatus` enum.
- Public surface pinned by `public_surface_test.go`.

### [sdks/python/v0.3.0] - 2026-12-22

- Transport, cancellation, and streaming upload support with error parity
  with the Go SDK.
- The Python packages require Python 3.14 or newer. Python 3.10 through
  3.13 support is dropped.
- Negative read sizes are not forwarded to the response body.
- The Python bindings (`bindings/python`) are no longer published. They
  are generated in CI only; use `sdks/python` for the Python client.

### [server/v0.4.0] - 2026-12-03

Last server release before the Unreleased changes above. Includes the
profilecatalog generation tooling and the profilecatalog upstream
provenance guard.

### [bindings/go/v0.7.0] - 2026-12-14

`RuntimeConfigAck.status` typed as a `RuntimeConfigAckStatus` enum;
`sdks/go` and `server` pin this release.

### [server/v0.3.1] - 2026-10-30

Release preparation for the monorepo publication: server built against
released Go modules, and release claims not backed by the workflow
removed. `bindings/go/v0.5.1` was cut from the same commit.

### [bindings/go/v0.6.0] - 2026-11-30

Pre-1.0 wire changes; shared timeout, IDNA, and auth-token handling
(SSoT cluster) and the bidirectional public-surface check.

### [server/v0.3.0] - 2026-10-30

First server release in this repository layout.

### [bindings/go/v0.5.0] - 2026-10-30

First Go bindings release in this repository layout; `sdks/go/v0.5.0`
was built against it.

### [sdks/go/v0.5.0] - 2026-10-30

First Go SDK release in this repository layout.

### [sdks/python/v0.2.1] - 2026-10-30

First Python SDK release in this repository layout.

### [bindings/python/v0.4.0] - 2026-10-30

Last published Python bindings release. Superseded by the decision to
generate the bindings in CI only; do not cut new `bindings/python` tags.

[Unreleased]: https://git.kwilabs.net/straw/straw-monorepo/compare/server/v0.6.0...HEAD
[server/v0.6.0]: https://git.kwilabs.net/straw/straw-monorepo/releases/tag/server%2Fv0.6.0
[server/v0.5.0]: https://git.kwilabs.net/straw/straw-monorepo/releases/tag/server%2Fv0.5.0
[sdks/go/v0.6.0]: https://git.kwilabs.net/straw/straw-monorepo/releases/tag/sdks%2Fgo%2Fv0.6.0
[sdks/python/v0.3.0]: https://git.kwilabs.net/straw/straw-monorepo/releases/tag/sdks%2Fpython%2Fv0.3.0
[server/v0.4.0]: https://git.kwilabs.net/straw/straw-monorepo/releases/tag/server%2Fv0.4.0
[bindings/go/v0.7.0]: https://git.kwilabs.net/straw/straw-monorepo/releases/tag/bindings%2Fgo%2Fv0.7.0
