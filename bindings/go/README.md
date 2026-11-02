# Straw Go protocol bindings

This module provides generated Go bindings and protocol helpers for Straw.

```go
import strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
```

Protocol and generated binding release history is in [the protocol changelog](../../proto/CHANGELOG.md).

`make generate` from the repository root writes the bindings from `proto/`. Generated files are never edited
manually.

The fixture-based tests read `proto/conformance/fixtures` from the monorepo. Standalone Go module copies do not
include those fixtures, so that test reports an explicit skip outside the monorepo checkout.

```sh
make check
```

Compatibility guidance for the protocol and supported SDKs is in the [root compatibility policy](../../COMPATIBILITY.md).
