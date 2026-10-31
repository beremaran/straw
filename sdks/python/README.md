# Straw Python SDK

The `straw-sdk` distribution provides the Control REST client and common custom-worker machinery under the `straw`
import package.

```python
from straw import Client, Request
```

It installs `straw-protos` from an exact Git tag and does not contain generated bindings. The package is intended for
installation from its public source repository until a registry distribution is published.

Per-request worker constraints and affinity are available through `Request.routing` and `RoutingHints`.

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
omitted, and Control remains authoritative for value limits and validity. `Request.replayable=None` omits the JSON
field; `Client.do` sends `true` by default for `GET`, `HEAD`, and `OPTIONS`, while an explicit `False` is preserved.

`BodyMode`, `ReceiptDirection`, and `ReceiptState` are exported string enums. Request constructors also accept their
string values, and response parsing rejects unknown values.

```sh
uv sync --frozen
make check
```
