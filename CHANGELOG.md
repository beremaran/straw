# Changelog

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project
adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

This monorepo publishes several independently versioned components. Each is
tagged as `<component>/v<version>` (for example `server/v0.4.0`); the version
numbers below are the components' own versions, not the repository's.

## [Unreleased]

### Changed

- Stopped publishing the Python bindings (`straw-protos`). They are now
  generated in CI only to verify that the protos generate cleanly and to run
  the Python contract and conformance tests; the generated files are not
  committed, and no `bindings/python/v*` release is cut.
- Aligned the Go version across `server`, `sdks/go`, and `bindings/go` on
  the single `golang` pin in `.tool-versions` (1.26.5), with a `make check`
  guard against drift. Documented Python package versioning and the
  `bindings/go` → `sdks/go` → `server` publish order.

### Added

- Initial public release. The project was developed privately before this point;
  this is the first published snapshot of the monorepo.
- Documentation baseline: `docs/architecture.md` (components, NATS and
  JetStream, runtime state, receipts), trust-boundary and authentication
  sections in `SECURITY.md`, and a Configuration section in `README.md`.

### Components at publication

| Component         | Version | Path              |
| ----------------- | ------- | ----------------- |
| Server            | v0.4.0  | `server/`         |
| Go bindings       | v0.7.0  | `bindings/go/`    |
| Python bindings   | v0.4.0  | `bindings/python/`|
| Go SDK            | v0.5.0  | `sdks/go/`        |
| Python SDK        | v0.3.0  | `sdks/python/`    |

[Unreleased]: https://github.com/beremaran/straw/compare/server/v0.4.0...HEAD