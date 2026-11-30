# Changelog

## Unreleased

- Export `egress.IngressModeREST`, `egress.IngressModeFromREST`, `egress.ExecutorTypeREST`, and
  `egress.ExecutorTypeFromREST`: bidirectional projections between the protocol's `IngressMode`/`ExecutorType`
  enums and their REST string form, derived from the generated enum maps. The SDK's registration parsing now reads
  its accepted vocabulary from them, so the REST strings have a single source shared with the server.
- Export `egress.RuntimeConfigStatusApplied`, the canonical status value a worker acknowledges with after applying
  a runtime config snapshot. Control's rollout projection now derives from it, so the lifecycle channel's status
  vocabulary has one source; the acknowledgement's protojson form is pinned by the `runtime_config` conformance
  fixture.
- Remove `Capabilities.SoftwareVersion` and stop stamping worker timestamps on heartbeats and tunnel outbound-start
  frames: the matching wire fields had no consumer and were removed from the protocol. Source-breaking pre-1.0 for
  workers built against the previous bindings.
- Add a `WithTimeout` functional option for the REST client. It sets the overall request deadline on the client's
  internal `*http.Client`; a client supplied through `WithHTTPClient` takes precedence and is used unchanged.
- Add `examples/egress-worker`, a minimal custom worker that registers with one pool, performs plain outbound HTTP
  requests through the public `egress.Executor` seam, and runs `egress.Run` until its context is canceled.
- Move assignment mode validation out of generated protocol bindings and into the Go egress SDK.

## v0.5.0

- Move the module to `git.kwilabs.net/straw/straw-monorepo/sdks/go`. Update imports from
  `github.com/beremaran/straw-sdk-go`.

## v0.4.0

- Type the REST body mode and receipt fields with string-backed `BodyMode`, `ReceiptDirection`, and `ReceiptState` values. JSON stays unchanged. Callers using plain string variables must convert them to the named types, and unknown response values fail to decode.
- Change `Request.Replayable` from `bool` to `*bool` to represent unset and explicit false values directly.
- Group Go worker heartbeat fields in `HeartbeatArgs` and reuse registration pool references without copying.
- Consume oneof registration and heartbeat results, and emit empty terminal frames under the new protocol contract.
- Build registration with typed executor and ingress values, and consume typed fingerprint and error facts.
- Remove unused worker registration signing and its identity key fields.
- Decode worker lifecycle snapshots and acknowledgements with generated protobuf types.
- Stop NATS stream callbacks from blocking after their readers exit.
- Cancel registration and heartbeat requests when their context is cancelled.
- Escape receipt IDs in status, upload, completion, and download URL paths.
- Include Control's rejection reason in Go registration and heartbeat errors.
- Export shared stream validation types and methods for server-side protocol validation.
- Reject whitespace-only NATS server entries, matching existing server configuration validation.
- Upgrade to protocol minor 2 and exact `straw-protos-go v0.4.0` bindings.
- Send minor 2 on registration and heartbeat envelopes, and preserve the negotiated assignment minor on acknowledgements and response streams.
- Preserve `upstream_proxy_id` pool claims and propagate raw-tunnel proxy identity in `OutboundStartFrame`.
- Add presence-preserving `ErrorResponse.UpstreamStatus` support and replace raw tunnel write details with a fixed safe reset fact.

## v0.3.0

- Fix a download stall that lost large decoded-HTTP responses. `grant` published
  credit onto a bounded channel that `takeAvailable` only drained while the
  balance was exactly zero, so an initial grant covering the whole body meant
  nothing ever drained it. Once the buffer filled, the grant blocked the
  goroutine that also carries Cancel frames and the executor's terminal frames,
  so every response byte reached Control but the `End` frame never did and the
  request died on Control's 15s frame idle timeout. The balance is now a
  mutex-guarded counter with a separate wake signal, so a grant cannot block.
  Responses past a few hundred KB failed intermittently and larger ones almost
  always; the same gate backs raw tunnels, which were affected too.
- `takeAvailable` now reserves whatever credit is available up to the requested
  limit. It previously fell back to a single byte per frame whenever the balance
  was below the limit, turning the tail of a transfer into one byte per
  round trip.
- Stop ignoring the `egress/` package directory. `.gitignore` carried straw-oss's
  `/egress` build-output rule, which matched this module's package directory, so
  new files in it never showed up as untracked.
- Default safe methods to replayable without mutating requests, while preserving explicit false through `*bool`.
- Apply GET, HEAD, and OPTIONS replayability defaults during JSON serialization without mutating caller-owned requests.
- Add serialization, defaulting, explicit-false, concurrency, and API-error coverage for the restored REST contract.
- Document straw-oss integration and keep the worker protocol and generated protobuf bindings unchanged.

## v0.2.0

- Restore typed per-request routing hints for tags, country, region, IP type, and sticky sessions.

## v0.1.0 - pre-1.0 release

- Extract the Control REST client and common Egress worker machinery from `straw-oss` with preserved history.
- Consume exact `straw-protos-go v0.3.0` bindings.
