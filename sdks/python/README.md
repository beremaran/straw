# Straw Python SDK

Standard-library-only client for Straw's REST API. No third-party dependencies.

## Scope decision

The Python SDK is REST-only. It talks to Control over HTTP and exposes no
egress worker. Running an egress worker is a Go concern (`server/`); the
Python package intentionally ships no `straw.egress` module, pinned by
`tests/test_public_surface.py`. Revisit only if a Python egress runtime is
explicitly requested.

## Transport, timeout, and cancellation

The default transport is `urllib.request.urlopen`. Inject a replacement to
stub or proxy HTTP:

```python
from straw import Client, Request

def transport(request, timeout):
    return urlopen(request, timeout=timeout)  # or any read/close response

client = Client("http://localhost:8080", transport=transport)
```

Every method accepts a per-request `timeout` (overriding the constructor
default) and a `cancel` handle, either a `CancelToken` or a
`threading.Event`. A cancelled request raises `APIError` with
`category="transport"` and `code="cancelled"`. Transport failures (connection
errors, timeouts) likewise raise `APIError` with `category="transport"`
instead of leaking `urllib` or `socket` exceptions.

## Streaming receipt uploads

`upload_receipt_part` accepts `bytes` or a file-like object. File-like
objects are read in bounded chunks and need no whole-part buffering; pass
`size` for non-seekable streams and `sha256_hex` for the checksum header:

```python
with open("part.bin", "rb") as part:
    client.upload_receipt_part("rcpt_1", 1, part, sha256_hex="…", size=part_size)
```
