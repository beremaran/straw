# Straw Python SDK

The private `straw-sdk` distribution provides the Control REST client and common custom-worker machinery under the
`straw` import package.

```python
from straw import Client, Request
```

It installs `straw-protos` from an exact private Git tag and does not contain generated bindings. During stealth,
nothing is published to PyPI or another external registry.

Per-request worker constraints and affinity are available through `Request.routing` and `RoutingHints`.

```sh
uv sync --frozen
make check
```
