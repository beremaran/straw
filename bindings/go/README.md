# Straw Go protocol bindings

This module provides generated Go bindings and protocol helpers for Straw.

```go
import strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
```

Protocol and generated binding release history is in [the protocol changelog](../../proto/CHANGELOG.md).

`make generate` from the repository root writes the bindings from `proto/`. Generated files are never edited
manually.

```sh
make check
```
