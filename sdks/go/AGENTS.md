# Repository Guidelines

## Project Structure & Module Organization

This directory is a Go module (`git.kwilabs.net/straw/straw-monorepo/sdks/go`). The root package contains the public Control REST client and shared request, response, receipt, and error types (`client.go`, `types.go`). The `egress/` package contains public worker protocol machinery, including registration, sessions, heartbeats, assignment admission, streams, flow control, cancellation, and body-reference resolution. Package tests are colocated with implementation files. `examples/` contains runnable usage examples: `examples/client/` for the REST client and `examples/egress-worker/` for a minimal custom worker. `API.md` and `README.md` document the SDK; release history lives in the root `CHANGELOG.md`, and shared compatibility and security policies live in the repository root.

Keep the SDK independent of `server/internal/...`. The workspace builds it against `../../bindings/go`. Pin `go.mod` only to a `bindings/go` version that is already tagged.

## Build, Test, and Development Commands

Run commands from the repository root:

```sh
make check       # go vet, golangci-lint, and all tests
go test ./...    # run the complete test suite
go vet ./...     # run static analysis
gofmt -w <files> # format changed Go files
```

The `sdks/go` and `bindings/go` modules support Go 1.25.0 as their verified minimum, as declared by their `go.mod` files. Development and CI use Go 1.26.5, pinned in the root `.tool-versions`. The CI libraries job runs root `make check-libraries`, which runs this module's `make check`.

The egress runtime retries every failed registration, including a rejected registration acknowledgment. The delay doubles from 1 second to a 30-second cap. Registration retries stop when the context is canceled.

## Coding Style & Naming Conventions

Use standard, uncompromised `gofmt` output and idiomatic Go naming: exported identifiers use PascalCase, unexported identifiers use camelCase, and initialisms remain capitalized (`HTTP`, `ID`, `URL`). Add or update documentation comments for exported API. Prefer small focused functions, explicit error handling, and context-aware operations. Preserve the public package boundary and avoid private runtime dependencies.

## Testing Guidelines

Write focused `*_test.go` tests next to the code they cover, naming them `Test<Type><Behavior>` (for example, `TestClientDo`). Test public behavior, error mapping, protocol sequencing, and wire compatibility. Existing tests use `httptest` servers, package-local fakes (including an embedded in-process NATS server that plays the Control role in the egress conformance test), and fuzz targets; follow those patterns rather than requiring external services. No SDK test reads the `proto/conformance` fixtures — those belong to the protocol bindings and server. No numeric coverage threshold is configured, but every public behavior change should include regression coverage.

## Commit & Pull Request Guidelines

Use a short, imperative commit subject, such as `Restore per-request routing hints` or `Update the Go bindings dependency`; include an issue or PR reference when relevant. Pull requests should explain the change and its compatibility impact, identify tests run (normally `make check`), and update public documentation or the root `CHANGELOG.md` when behavior changes. Keep unrelated refactors out of focused changes. Report vulnerabilities through the root `SECURITY.md`, not a public issue.
