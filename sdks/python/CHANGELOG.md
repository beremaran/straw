# Changelog

## Unreleased (proposed v0.3.0)

- Remove the incomplete Python Egress worker SDK. Use the Go SDK for custom workers.
- Keep the Python package focused on the REST client and remove its protobuf dependency.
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
