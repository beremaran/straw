# API boundary

`straw.Client` sends request and receipt operations to Control's REST API. `Request`, `Response`, `Receipt`, and
`ErrorResponse` are the Python data shapes for that boundary. The SDK does not implement the worker protocol.

`Request.routing` accepts optional `tags`, `country`, `region`, `ip_type`, and `sticky_session_id` fields. The client
serializes the supplied values and Control validates their types, limits, characters, country codes, and routing
behavior. Empty routing members are omitted, and an explicitly supplied empty `RoutingHints` object is emitted as
`{}`.

`Request.replayable` is tri-state. `None` serializes as `true` for `GET`, `HEAD`, and `OPTIONS` (the safe-method
default, matching the Go SDK) and is omitted otherwise; `True` and `False` serialize explicitly. The default is applied
at serialization, so every `to_json` of a safe-method request carries it. This preserves an explicit `false` and keeps
request serialization safe when a client is shared across concurrent calls.

`Client.download_receipt` streams the stored body: it returns a `ReceiptDownload` file-like object wrapping the open
HTTP response. Read it with `read(size=-1)` (a negative size reads the remainder) and close it with `close()` or by
using it as a context manager. The body is not buffered in memory, and the connection stays open until the download
is closed. This is a breaking change from 0.2.x, which returned the full body as `bytes`.

`Client.upload_receipt_part` takes the whole part as an in-memory `bytes` buffer, because the standard-library
`urllib` has no streaming request-body API and the Content-Length is derived from it. Use the Go SDK for large or
streaming uploads: its `UploadReceiptPart` accepts an `io.Reader` plus an explicit size.

Response parsers reject missing required fields and values with the wrong JSON type. Optional fields retain their
documented defaults. HTTP error responses raise `APIError` with the parsed `ErrorResponse`.
