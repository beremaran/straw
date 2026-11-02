# Straw protocols

`straw-protos` is the canonical language-neutral protocol for Straw. It owns the Protobuf
schema, Buf policy, and fixtures shared by Go and Python bindings.

`make generate` from the monorepo root writes the generated code into `../bindings/go` and `../bindings/python`.
Runtime and product documentation live in `../server`.

```sh
make check
```

`v0.x` tags are reproducible source snapshots; compatibility rules and the supported matrix are documented in
`v0.x` tags are reproducible source snapshots; compatibility rules and the supported matrix are documented in
[root compatibility policy](../COMPATIBILITY.md).

Protocol and generated Go and Python binding release history is in [`CHANGELOG.md`](CHANGELOG.md).
