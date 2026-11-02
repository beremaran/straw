# Straw Python protocol bindings

The `straw-protos` distribution provides generated bindings under `straw_protos`.

```python
from straw_protos.straw.v1 import straw_pb2
```

Every release matches the same immutable `straw-protos` tag and records exact provenance. Install from an exact public
Git tag; the package is intended for source-repository installation until a registry distribution is published.

```sh
uv sync --frozen
make check
```

The fixture-based tests read `proto/conformance/fixtures` from the monorepo. Published Python distributions do not
include those fixtures; fixture-dependent tests report an explicit skip outside the monorepo checkout.

Protocol and generated binding release history is in [the protocol changelog](../../proto/CHANGELOG.md).
Compatibility guidance for the protocol and supported SDKs is in the
[root compatibility policy](../../COMPATIBILITY.md).
