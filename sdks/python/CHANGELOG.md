# Changelog

## Unreleased (proposed v0.3.0)

- **Breaking:** `Request.to_json` now applies the safe-method `replayable` default at serialization: GET, HEAD, and OPTIONS requests serialize `replayable: true` unless the caller set it explicitly, matching Go's `MarshalJSON`. The `default_replayable` keyword argument is removed.
- **Breaking:** Remove the exported `REQUESTS_PATH` and `RECEIPTS_PATH` constants; they are now module-private.
- `RoutingHints.to_json` no longer serializes empty or non-list `tags`; tags are emitted only as a non-empty list, matching Go's omitempty slice.
- Fix `ReceiptDownload.read(size=-1)` raising `ValueError: negative count` on Python 3.9, where `http.client` rejects a negative size instead of reading the remainder. The documented read-the-remainder behavior now works on every supported Python version.

- **Breaking:** `Client.download_receipt` now streams the body instead of buffering it. It returns a file-like `ReceiptDownload` (supports `read(size=-1)`, `close()`, and use as a context manager) that wraps the open HTTP response, rather than the full body as `bytes`.
- Export string-backed `BodyMode`, `ReceiptDirection`, and `ReceiptState` enums. JSON keeps the same values, and unknown response values fail to parse.
- Remove unused worker registration signing helpers and identity key fields.
- Remove the incomplete Python Egress worker SDK. Use the Go SDK for custom workers.
- Drop the `straw-protos` runtime dependency together with the worker. The pin to `straw-protos v0.4.0` (later served from the in-repo uv workspace) existed only to decode worker protocol frames; the REST client has no runtime dependencies.
- Reject malformed success, receipt, and error responses instead of filling missing fields with defaults.
- Let Control validate routing-hint values instead of duplicating those checks in Python.
- Escape receipt IDs in status, upload, completion, and download URL paths.
- Add presence-preserving `ErrorResponse.upstream_status` support for public REST proxy diagnostics.
- Align the REST client with Straw Control's restored routing JSON contract for typed tags, country, region, IP type, and
  sticky-session hints.
- Preserve omitted versus explicit `replayable` values, including safe-method defaults and concurrent client use.
- Preserve replayable type checks, Control-error coverage, serialization/omission tests, and concurrency tests.

## v0.2.0

- Restore typed per-request routing hints for tags, country, region, IP type, and sticky sessions.

## v0.1.0 - pre-1.0 release

- Extract the Control REST client and common Python Egress worker machinery with preserved history.
- Consume exact `straw-protos v0.3.0` bindings without duplicating generated code.
