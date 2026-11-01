# Changelog

## Unreleased (proposed v0.2.1)

- Encode worker executor and ingress capabilities as protocol enums, and emit error facts in the typed field.
- Remove unused worker registration signing helpers and identity key fields.
- Escape receipt IDs in status, upload, completion, and download URL paths.
- Pin exact `straw-protos v0.4.0` bindings so minor-2 upstream-proxy fields can be decoded while this direct-only worker runtime continues to advertise protocol minor 1.
- Pin exact `straw-protos v0.4.0` bindings so minor-2 upstream-proxy fields can be decoded while this direct-only worker runtime advertises protocol minor 1.
- Document that upstream-proxy pools are not supported by the Python Egress worker.
- Add presence-preserving `ErrorResponse.upstream_status` support for public REST proxy diagnostics.
- Align the REST client with straw-oss's restored routing JSON contract for typed tags, country, region, IP type, and
  sticky-session hints.
- Preserve omitted versus explicit `replayable` values, including safe-method defaults and concurrent client use.
- Add client-side type checks, Control-error coverage, serialization/omission tests, and concurrency tests.

## v0.2.0

- Restore typed per-request routing hints for tags, country, region, IP type, and sticky sessions.

## v0.1.0 - pre-1.0 release

- Extract the Control REST client and common Python Egress worker machinery with preserved history.
- Consume exact `straw-protos v0.3.0` bindings without duplicating generated code.
