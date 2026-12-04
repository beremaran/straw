# Straw protocols

`straw-protos` is the canonical language-neutral protocol for Straw. It owns the Protobuf
schema, Buf policy, and fixtures shared by Go and Python bindings.

`make generate` from the monorepo root writes the generated code into `../bindings/go` and `../bindings/python`.
Runtime and product documentation live in `../server`.

```sh
make check
```

`make breaking [BASE=<git-ref>]` enforces the declared FILE breaking rules (`buf.yaml`) against a base state
of `proto/`; it defaults to `HEAD^`. No proto tags exist by design — proto ships inside bindings — so the gate
is always a per-push regression check against a git ref, never a tag. It fails with a clear message naming the
violation (pass an explicit `BASE=` to pin a different base); the CI `libraries` job runs it on every push and
pull request, comparing against the event before-sha (or `HEAD^` when it is unavailable) and, for pull
requests, the merge-base with the target branch. When the base ref is unavailable — e.g. the first push — the
gate skips with a message instead of failing.

`v0.x` tags are reproducible source snapshots; compatibility rules and the supported matrix are documented in
[root compatibility policy](../COMPATIBILITY.md).

Protocol and generated Go and Python binding release history is in the root [`CHANGELOG.md`](../CHANGELOG.md).
