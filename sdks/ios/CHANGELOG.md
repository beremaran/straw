# Changelog

## v0.2.0 - 2026-07-29

- Add the separate `StrawEgress` product with protocol 1.2 decoded-HTTP worker support.
- Pin the public `straw-protos-swift v0.4.1` bindings.
- Add signed registration, retry, heartbeats, session replacement, assignment admission, stream validation, bidirectional credit, response streaming, cancellation, and draining.
- Add signed HTTP body-reference resolution with scope, expiry, size, and SHA-256 validation.
- Add end-to-end worker tests with an actor-backed fake NATS transport.

## v0.1.0 - 2026-07-28

- Add a Swift Package supporting iOS 15+ and macOS 12+.
- Add the async Control REST client, typed request and response models, routing hints, replayability defaults, and structured API errors.
- Add durable receipt create, upload, completion, status, and download operations.
- Add standalone tests and macOS/iOS CI validation.
