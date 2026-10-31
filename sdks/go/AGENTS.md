# Repository Guidelines

## Project Structure & Module Organization

This directory is a Go module (`git.kwilabs.net/straw/straw-monorepo/sdks/go`). The root package contains the public Control REST client and shared request, response, receipt, and retry types (`client.go`, `types.go`). The `egress/` package contains public worker protocol machinery, including registration, sessions, heartbeats, assignment admission, streams, flow control, cancellation, and body-reference resolution. Package tests are colocated with implementation files. `examples/client/` contains runnable usage examples. `API.md`, `README.md`, and `CHANGELOG.md` document the SDK; shared compatibility and security policies live in the repository root.

Keep the SDK independent of `server/internal/...`. The workspace builds it against `../../bindings/go`. Pin `go.mod` only to a `bindings/go` version that is already tagged.

## Build, Test, and Development Commands

Run commands from the repository root:

```sh
make check       # gofmt check, go vet, and all tests
go test ./...    # run the complete test suite
go vet ./...     # run static analysis
gofmt -w <files> # format changed Go files
```

Use the Go library minimum documented in the root README. The repository's Go 1.26.5 development and CI toolchain is pinned separately in `.tool-versions`. CI runs `make check` on pushes to `main` and pull requests.

## Coding Style & Naming Conventions

Use standard, uncompromised `gofmt` output and idiomatic Go naming: exported identifiers use PascalCase, unexported identifiers use camelCase, and initialisms remain capitalized (`HTTP`, `ID`, `URL`). Add or update documentation comments for exported API. Prefer small focused functions, explicit error handling, and context-aware operations. Preserve the public package boundary and avoid private runtime dependencies.

## Testing Guidelines

Write focused `*_test.go` tests next to the code they cover, naming them `Test<Type><Behavior>` (for example, `TestClientDo`). Test public behavior, error mapping, protocol sequencing, and wire compatibility. Existing tests use `httptest`, package-local fakes, and conformance fixtures; follow those patterns rather than requiring external services. No numeric coverage threshold is configured, but every public behavior change should include regression coverage.

## Commit & Pull Request Guidelines

Use a short, imperative commit subject, such as `Restore per-request routing hints` or `Update the Go bindings dependency`; include an issue or PR reference when relevant. Pull requests should explain the change and its compatibility impact, identify tests run (normally `make check`), and update public documentation or `CHANGELOG.md` when behavior changes. Keep unrelated refactors out of focused changes. Report vulnerabilities through the root `SECURITY.md`, not a public issue.
