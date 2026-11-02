# Straw Go SDK

This module provides the public Control REST client and common Egress worker machinery.

```go
import (
    straw "git.kwilabs.net/straw/straw-monorepo/sdks/go"
    "git.kwilabs.net/straw/straw-monorepo/sdks/go/egress"
)
```

It depends on the exact `bindings/go` module version recorded in `go.mod` and never imports runtime-internal packages.
The canonical HTTP Egress product implementation remains in `server/`.

Per-request worker constraints and affinity are available through `Request.Routing` and `RoutingHints`. The routing
object is serialized exactly as Straw's `POST /api/v1/requests` contract expects:
`tags`, `country`, `region`, `ip_type`, and `sticky_session_id`.

`GET`, `HEAD`, and `OPTIONS` requests serialize `replayable: true` by default. Set `Request.Replayable` to
`straw.BoolPtr(false)` to disable that default, or to `straw.BoolPtr(true)` to opt another method in. Nil uses the
method default.

`BodyMode`, `ReceiptDirection`, and `ReceiptState` are string-backed REST enums. Their JSON values stay unchanged,
and the client rejects unknown values when it decodes a response.

See the [root compatibility policy](../../COMPATIBILITY.md) for supported SDK and worker combinations.

```sh
make check
```
