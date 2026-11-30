# Changelog

## Unreleased

- Add a `runtime_config` conformance fixture pinning the protojson form of the runtime-config lifecycle channel
  (`RuntimeConfigSnapshot`, `RuntimeWorkerSetting`, `RuntimeConfigAck`) in both directions: Control's published
  snapshot JSON (default protojson names) and the SDK's published acknowledgement JSON (proto field names). The
  fixture is consumed by tests in `server/internal/control` and `sdks/go/egress`. Document the channel as
  protojson over NATS outside the Envelope binary contract, and the closed `RuntimeConfigAck.status` vocabulary
  (`applied`, exported as `egress.RuntimeConfigStatusApplied`) on the schema. No wire change: field numbers,
  types, and reservations are untouched.
- Remove eleven wire fields with no consumer, plus the single-value `PayloadCaptureDecision` enum and its
  `RequestStart.payload_capture_decision` field: `Envelope.trace_context` (8), `RegisterRequest.software_version` (7),
  `AssignRequest.selected_executor_id` (6), `AssignRequest.max_inflight_upload_bytes` (13),
  `AssignRequest.max_inflight_download_bytes` (14), `HeartbeatRequest.reason` (4), `HeartbeatRequest.worker_timestamp_ms`
  (10), `OutboundStartFrame.worker_timestamp_ms` (5), `RequestStart.routing_metadata` (5), `RequestStart.selected_route_id`
  (6), and `DestinationPolicy.policy_version` (12). Every removed field number and name is reserved. This is a pre-1.0
  wire change and is source-breaking for workers built against `bindings/go/v0.6.0`: the generated fields and enum
  constants are gone, although old encodings still decode with the removed bytes retained as unknown fields. The
  `RequestStart` conformance fixtures no longer carry `selected_route_id` or `policy_version`.
- Restructure the streaming conformance fixture: `valid_stream` and `invalid_streams` now carry protojson-encoded
  `StreamFrame` sequences instead of kind-based pseudo-frames, and each invalid case gains a `frames` array plus an
  optional `initial_credit_bytes`. The SDK validator tests parse every frame into a real message and replay it through
  a fresh validator. The previously unread fixture keys (`assignment_acknowledgement`, `envelope_attempt`, `error`,
  and `body_reference` in the streaming fixture, `assign_ack` in the envelope fixture) are now consumed by tests in
  both language bindings, the Go SDK, and the server.

## bindings/go/v0.6.0

- Remove `DestinationPolicy.sni_host_mismatch_policy` (field 10) and `DestinationPolicy.redirect_policy` (field 11)
  along with the `SniHostMismatchPolicy` and `RedirectPolicy` enums. Reserve the removed field numbers and names.
  Both values were never enforced: Control always sent `UNSPECIFIED`, and Egress rejected anything else. This is a
  pre-1.0 wire change.
- Remove handwritten validation from the Go bindings so they contain generated protocol code only.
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

## bindings/go/v0.5.1

- Re-release after the `bindings/go/v0.5.0` workflow failed at its last step. This release has no code changes.

## bindings/go/v0.5.0

- Move the Go module to `git.kwilabs.net/straw/straw-monorepo/bindings/go` and update imports from
  `github.com/beremaran/straw-protos-go`.

## straw-protos/v0.4.0

- Add `RegisterRequest.PoolRef.upstream_proxy_id` (field 3) for trusted upstream-proxy pool claims.
- Add `UpstreamProxyInstruction` and `RequestStart.upstream_proxy` (field 16) for per-request upstream-proxy
  execution. `DESTINATION_RESOLUTION_UPSTREAM_PROXY_REMOTE` requests must carry a non-empty instruction ID; direct
  requests must not carry an instruction.
- Bump the supported protocol minor from 1 to 2. Same-major minors 0 and 1 are accepted as older; minor 3 is
  rejected. A non-empty pool `upstream_proxy_id` claim requires minor 2.
- Update envelope, registration-signing, negotiation, and streaming fixtures for minor 2, including one direct and
  one upstream-proxy `RequestStart` wire example.

Generated bindings for this protocol are tagged `straw-protos-go/v0.4.0`, `straw-protos-python/v0.4.0`,
`bindings/go/v0.5.0`, `bindings/go/v0.5.1`, and `bindings/python/v0.4.0`. The Go v0.5.0 release moved the module
path. The v0.5.1 release repeated that release after a workflow failure, without code changes.

## straw-protos/v0.3.0 - pre-1.0 release

- Establish the cleaned deployment-scoped `straw.v1` schema.
- Reserve removed tenant, permission, quota, rate-limit, and auth-scope concepts.
- Add language-neutral signing, envelope, negotiation, streaming, cancellation, error, credit, and body-reference fixtures.
