# Changelog

## Unreleased

- Rename enum values to satisfy Buf's standard prefix and zero-value lint rules. Keep every wire number and zero-value
  behavior: strict SNI mismatch, no-follow redirects, and no payload capture. Generated constant names and protobuf JSON
  enum strings change.
- Make registration and heartbeat acknowledgements choose a success or error result. Make `EndFrame` represent normal
  completion by its presence. Replace `ErrorFrame.retryable` and `retry_after_ms` with an optional `RetryInfo` message.
  Reserve the removed field numbers and names. This is a pre-1.0 wire change.
- Replace live operation, executor, ingress, and payload-capture strings with enums. Represent fingerprint instructions
  as a typed profile-name message, and move error facts and timeout types to dedicated `ErrorFrame` fields. Control
  continues to expose the fact as HTTP `details.fact`. This is a pre-1.0 wire change.
- Remove unused `LogEvent`, `ErrorResponse`, `DirectStreamRef`, and `ErrorCategory` protocol types, along with
  `ErrorFrame.category`, unused identity, queue-depth, assignment-error, SNI-policy, and worker-health fields or
  values. Reserve removed field numbers and names. This follows the pre-1.0 no-backwards-compatibility policy.
- Remove unused worker registration signing fields and reserve their field numbers and names.
- Define generated `RuntimeConfigSnapshot`, `RuntimeWorkerSetting`, and `RuntimeConfigAck` messages for worker lifecycle updates.
- Add `RegisterRequest.PoolRef.upstream_proxy_id` (field 3) for trusted upstream-proxy pool claims.
- Add `UpstreamProxyInstruction` and `RequestStart.upstream_proxy` (field 16) for per-request upstream-proxy
  execution. `DESTINATION_RESOLUTION_MODE_UPSTREAM_PROXY_REMOTE` requests must carry a non-empty instruction ID; direct
  requests must not carry an instruction.
- Bump the supported protocol minor from 1 to 2. Same-major minors 0 and 1 are accepted as older; minor 3 is
  rejected. A non-empty pool `upstream_proxy_id` claim requires minor 2.
- Update envelope, negotiation, and streaming fixtures for minor 2, including one direct and
  one upstream-proxy `RequestStart` wire example.

## v0.3.0 - pre-1.0 release

- Establish the cleaned deployment-scoped `straw.v1` schema.
- Reserve removed tenant, permission, quota, rate-limit, and auth-scope concepts.
- Add language-neutral signing, envelope, negotiation, streaming, cancellation, error, credit, and body-reference fixtures.
