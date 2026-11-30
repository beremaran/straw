# Straw Python SDK

The `straw-sdk` distribution provides a client for the Control REST API under the `straw` import package. The Python
SDK is REST-only: it does not implement the worker protocol. Use the Go SDK for custom egress workers.

```python
from straw import Client, Request
```

The REST client has no runtime dependencies and does not contain generated protocol bindings. The Python bindings
remain available as a separate distribution. Install this package from its public source repository until a registry
distribution is published.

Per-request routing constraints and affinity are available through `Request.routing` and `RoutingHints`.

```python
from straw import Client, Request, RoutingHints

response = Client("http://localhost:8080").do(Request(
    method="GET",
    url="https://example.com",
    routing=RoutingHints(
        tags=["datacenter"],
        country="AU",
        region="ap-southeast-2",
        ip_type="residential",
        sticky_session_id="checkout-session-42",
    ),
))
```

The routing fields serialize as the REST `routing` object using the Control contract. Empty routing members are
omitted, and Control remains authoritative for value limits and validity. `Request.replayable=None` serializes as
`true` for `GET`, `HEAD`, and `OPTIONS` (matching the Go SDK) and omits the JSON field otherwise, while an explicit
`False` is preserved.

`BodyMode`, `ReceiptDirection`, and `ReceiptState` are exported string enums. Request constructors also accept their
string values, and response parsing rejects unknown values.

See the [root compatibility policy](../../COMPATIBILITY.md) for supported Straw API, SDK, and worker versions.

```sh
uv sync --frozen
make check
```
