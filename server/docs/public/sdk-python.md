# Python SDK

The REST API has a small Python client. It accepts a base URL and an optional deployment token. For the Go client,
see [Go SDK](sdk-go.md).

## Install

Install the exact release from the straw package index. Tagged `v0.2.1` includes a dependency on `straw-protos` and
`protobuf` because it predates the REST-only source package:

```sh
uv add straw-sdk==0.2.1 --index straw=https://git.kwilabs.net/api/packages/straw/pypi/simple
```

## Send a request

```python
import os

from straw import APIError, Client, Header, Request, RoutingHints

client = Client("http://localhost:8080", os.getenv("STRAW_AUTH_TOKEN", ""), timeout=30.0)
try:
    response = client.do(Request(
        method="GET",
        url="https://example.com",
        routing=RoutingHints(tags=["residential"], country="AU", sticky_session_id="checkout-42"),
        headers=[Header(name="X-Request-Source", value_base64="YXBw")],
    ))
    print(response.status, response.request_id)
except APIError as exc:
    print(exc.http_status, exc.response.code, exc.response.retryable, exc.response.request_id)
```

Pass a token as the second `Client` argument. The exact `v0.2.1` package exposes `Client`, `Request`, `Header`,
`RequestBody`, `Response`, `Receipt`, and `APIError` as used above. Non-2xx Straw responses raise `straw.APIError`;
inspect `exc.http_status` and the typed `exc.response` envelope. `exc.response.upstream_status` is `None` when absent
and an integer when Control reports a CONNECT response status.

The package exports `BodyMode`, `ReceiptDirection`, and `ReceiptState` string enums. Request constructors still accept
their string values, and response parsing rejects unknown values.

Reuse a client rather than creating one per request. Supply explicit request timeouts and let cancellation/errors
propagate; there is no automatic retry. A shared client may be used by concurrent application tasks according to the
tagged package API, while callers remain responsible for their own mutable request data. Log request IDs and stable
codes only. Tests can point the client at an `httptest`/local fake implementing the documented REST contract.

The Python client provides matching `create_receipt`, `upload_receipt_part`, `complete_receipt`, `get_receipt`, and
`download_receipt` methods. `RequestBody(mode="receipt", receipt_id=...)` and
`Request(response_body_mode="receipt", ...)` select the receipt paths.

Use `RoutingHints(tags=["residential"], country="AU", sticky_session_id="checkout-42")` on `Request.routing` for
the same routing contract as REST, proxy, CONNECT, and the Go SDK. GET, HEAD, and OPTIONS default to replayable; set
`replayable=True` for another method only when the operation is safe to retry.

Example request-body upload:

```python
import hashlib

body = b"request body"
digest = hashlib.sha256(body).hexdigest()
receipt = client.create_receipt("request", len(body), digest, "upload-42")
client.upload_receipt_part(receipt.receipt_id, 1, body, digest)
client.complete_receipt(receipt.receipt_id)
response = client.do(Request(
    method="POST",
    url="https://example.com/upload",
    body=RequestBody(mode="receipt", receipt_id=receipt.receipt_id),
))
print(response.status, response.request_id)
```

The supported Python SDK contract is REST only. The tagged `v0.2.1` artifact contains incomplete, unsupported worker
code; use that release only for REST requests. Current source removes the worker package and its protobuf dependency.
Use the [Go worker SDK](egress_worker.md#custom-workers) to build a custom Egress worker.

The REST client is the supported application SDK surface. Generated package documentation and source are linked from
the public tagged repositories; use only versions listed in [Compatibility and versioning](../../../COMPATIBILITY.md).

This client defaults `GET`, `HEAD`, and `OPTIONS` to replayable; other methods remain non-replayable unless the
tagged client request type permits an explicit override. It does not automatically retry a failed request.
