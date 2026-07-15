# Changelog

## Unreleased (proposed v0.2.1)

- Align the REST client with straw-oss's restored routing JSON contract for typed tags, country, region, IP type, and
  sticky-session hints.
- Preserve omitted versus explicit `replayable` values, including safe-method defaults and concurrent client use.
- Add client-side type checks, Control-error coverage, serialization/omission tests, and concurrency tests.

## v0.2.0

- Restore typed per-request routing hints for tags, country, region, IP type, and sticky sessions.

## v0.1.0 - pre-1.0 release

- Extract the Control REST client and common Python Egress worker machinery with preserved history.
- Consume exact `straw-protos v0.3.0` bindings without duplicating generated code.
