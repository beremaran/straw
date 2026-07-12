# Straw protocols

`straw-protos` is the canonical language-neutral protocol for the private Straw pre-release. It owns the Protobuf
schema, Buf policy, compatibility notes, and fixtures shared by Go and Python bindings.

Generated code belongs in [`straw-protos-go`](https://github.com/beremaran/straw-protos-go) and
[`straw-protos-python`](https://github.com/beremaran/straw-protos-python). Runtime and product documentation remain in
[`straw-oss`](https://github.com/beremaran/straw-oss).

```sh
make check
```

Private `v0.x` tags are reproducible source snapshots, not compatibility promises. See [COMPATIBILITY.md](COMPATIBILITY.md).
