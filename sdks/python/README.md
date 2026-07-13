# Straw Python SDK

The private `straw-sdk` distribution provides the Control REST client and common custom-worker machinery under the
`straw` import package.

```python
from straw import Client, Request
```

It installs `straw-protos` from an exact private Git tag and does not contain generated bindings. During stealth,
nothing is published to PyPI or another external registry.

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

```sh
uv sync --frozen
make check
```
