# Changelog

All release history lives here, one section per project. Releases are tagged `<project>/v<version>`.

## Server

All notable changes are documented here. The project follows [Semantic Versioning](https://semver.org/) once releases
are tagged.

### Unreleased

### v0.4.0 - 2026-12-03

#### Changed

- Unify header-deny handling in `netpolicy` for inbound requests: the REST path and the Egress wire
  boundary now reject the canonical deny set (`host`, `content-length`, `transfer-encoding`, `connection`,
  `proxy-authorization`, `keep-alive`, `proxy-authenticate`, `proxy-connection`, `te`, `trailer`, `upgrade`, and
  any `x-straw-*` header) instead of letting hop-by-hop headers flow through. The `Host` rejection in the REST
  path is unchanged; ordinary headers are still accepted.
- Remove the dormant `DestinationPolicy.sni_host_mismatch_policy` and `redirect_policy` wire fields, their enums,
  the Egress validation that rejected non-`UNSPECIFIED` values, and the Control assignments that always sent
  `UNSPECIFIED`. Straw still never follows HTTP redirects.
- Remove the remaining consumer-less wire fields from Control's outbound messages and Egress frames: envelope trace
  context, registration software version, selected executor ID, per-request max-inflight credit caps, heartbeat reason
  and worker timestamp, request routing metadata and selected route ID, destination policy version, and the
  single-value payload-capture decision. Egress workers no longer report their build version in registration
  capabilities.
- Use typed body modes, rollout states, worker actions, and receipt states and directions. REST and receipt JSON values stay the same, and configuration audit actions keep their existing string values while parsing into structured kinds and data.
- Keep one local and one production Compose stack with one Control/Egress JSON pair per environment. Move optional HA, TLS, runtime-administration, and receipt setup to manual documentation snippets.
- Keep protocol validation at the Go SDK and server boundaries after removing handwritten validation from generated bindings.
- Store each destination rule's derived value in one `normalized` field selected by `rule_type`. Snapshots now require
  `raw_pattern`; normalized-only legacy snapshots are rejected.
- Replace Redis coordination with expiring JetStream KV records and remove the RESP client and Redis deployment setup.
- Require JetStream per-key TTL support in the HA profile. Runtime-state TTLs must be at least one second.
- Use success-or-error acknowledgement results, empty terminal frames, and optional retry metadata in protocol frames.
- Use typed protocol fields for worker capabilities, request policy, injection operations, and Egress error facts.
- Admin and receipt API errors now use the common error envelope. Strict request decoding rejects trailing JSON values.
- Remove unused worker registration signing fields and the per-start Ed25519 key. NATS credentials remain the worker identity layer.
- Egress workers report their Go build version in registration capabilities.
- Remove the duplicate `mms_ios_1`, `mesh_ios_1`, and `mesh_android_1` fingerprint aliases from the advertised
  catalogue.
- Syntactically invalid request JSON returns the standard `invalid_request` message instead of `invalid request JSON`. The
  status and error code are unchanged.
- Accept only the remaining `UNSPECIFIED` and `READY` worker-health protocol values.
- Unexport the executor's `InsecureSkipVerify` option, a test-only knob with no configuration path.

#### Fixed

- Control caps request deadlines at Go's maximum representable duration, so large millisecond values cannot wrap into the past.
- Runtime constructors use validated configuration defaults for connection pools, HTTP/2 fallback, NATS, receipts, and
  worker capabilities.
- Reject HTTP header values with control bytes other than horizontal tab.
- Egress denies hostname requests when a configured CNAME suffix policy cannot be checked because DNS lookup failed.
- Publish worker lifecycle snapshots with the generated ProtoJSON contract and move Control config invalidation to its own subject.
- Stop NATS stream callbacks from blocking after their readers exit.
- Egress CNAME checks now use the system Go resolver, matching address lookups and avoiding
  hard-coded public DNS servers.
- Control request IDs use 128 bits of cryptographically secure randomness. This makes them unpredictable across
  restarts and Control instances.
- Control fallback no longer mutates the candidate slice returned by the worker source when it excludes a failed
  worker.
- Runtime administration records the authenticated admin principal instead of trusting `X-Straw-Actor`, applies audit
  defaults at the HTTP boundary, and copies worker settings before updating them.
- Bound the HTTP/1.1 fallback cache to 1,024 hosts to keep memory use predictable.
- Control removes expired sticky session pins on lookup and periodically sweeps unused entries, so unique session IDs do not
  accumulate in memory.
- Upstream proxy profile errors now carry a typed reason, include the profile ID when available, and preserve underlying
  causes.
- Egress no longer warns when an upstream username template omits `.Session`. The worker applies the configured
  template to each request.
- Control keeps one round-robin cursor for the life of a dispatcher. Tied workers now receive a fair share of requests
  instead of every request going to the lowest worker ID.
- Reject request timeout caps that exceed the range supported by `time.Duration` during config loading.
- Control logs a prominent startup warning when `STRAW_AUTH_TOKEN` is empty, so an unauthenticated request API is no
  longer silent.
- Fix the production example's NATS startup: `max_payload` is only settable in the nats-server config file, so the
  `--max_payload=2MB` flag made the server exit immediately. The port, monitor port, and payload limit now come from a
  mounted `nats-server.conf`, matching the local stack; credentials stay command-line flags.

### v0.3.1 - 2026-10-31

#### Changed

- Move the Go module to `git.kwilabs.net/straw/straw-monorepo/server`.
- Build against `bindings/go` and `sdks/go` v0.5.0 from `git.kwilabs.net/straw/straw-monorepo`.
- Remove the documentation website. The Markdown manual in `docs/public` stays.

### v0.3.0 - 2026-10-30

#### Added

- Added protocol minor 2 upstream-proxy Egress: Control executor pools can select trusted remote resolution and route
  by existing hints/`target_host`, workers claim the pool's exact profile ID, and worker-local `upstream_proxies`
  provide environment-backed HTTP/HTTPS gateway and Basic-auth configuration.
- Added one shared always-CONNECT path for decoded HTTP/HTTPS, named fingerprints, HTTP/2 targets, and raw CONNECT
  chaining. Proxy requests bypass application connection pooling; decoded and raw outbound-start frames report the
  executed profile identity for Control validation.
- Added two-layer worker/provider stickiness with deterministic pseudonymous provider sessions, same-pool fallback
  preservation, different-pool reset, and no exact-exit-IP guarantee beyond provider retention.
- Added safe upstream-proxy failure facts and optional CONNECT `upstream_status`, including distinct connect, outer TLS,
  protocol, 407 authentication, and non-2xx rejection diagnostics without credential or session disclosure.

#### Compatibility

- Direct-local configuration and DNS/CIDR/CNAME enforcement remain the default. New Control accepts older direct
  minor-0/minor-1 workers, including published minor-1 runtimes that omitted the reply-envelope minor; proxy pools
  require fresh IDs, exact minor-2 claims, and a Control-first rollout before minor-2 workers and canary routes.

#### Protocol minor-2 rollout

The `0.3.0` release added protocol minor 2 upstream-proxy support. For this one-time rollout, decoder compatibility
evidence must cover all four cases against the canonical `v0.4.0` `streaming.json` fixture:

| Decoder | Input | Required assertion |
| --- | --- | --- |
| Go binding `straw-protos-go/v0.3.0` | New proxy `RequestStart` with field 16 | Decoding succeeds, fields 1-15 retain their values, and field 16 remains unknown to the old generated type. |
| Python binding `straw-protos-python/v0.3.0` | New proxy `RequestStart` with field 16 | Decoding succeeds, fields 1-15 retain their values, and field 16 remains unknown to the old generated type. |
| Go binding `straw-protos-go/v0.4.0` | Old wire form without field 16 | Decoding succeeds and known fields retain their values. |
| Python binding `straw-protos-python/v0.4.0` | Old wire form without field 16 | Decoding succeeds and known fields retain their values. |

Roll out the runtime in this order:

1. After publishing the protocol, bindings, and SDKs, deploy the new Control while all pools remain direct.
2. Remove every old Control. Then expire or delete shared worker rows after the final old writer stops.
3. Deploy minor-2 workers against direct pools and force fresh registration.
4. Create fresh disabled proxy pool IDs, roll the intended workers with exact profile claims, and enable a canary route.
5. Upgrade the CLI and application clients after the runtime.

See [Operations](docs/operators/operations.md#roll-out-upstream-proxy-pools) for validation details. Roll back by disabling
proxy routes and pools, then selecting an existing or fresh direct pool. Never change a proxy pool to direct execution
under the same ID. Back up JetStream runtime configuration and receipt records or objects before stateful upgrades.
Use immutable binary or image digests. Restore state only when release notes require a data-format rollback. A failed
post-publish smoke test triggers rollback.

### v0.2.1 - 2026-07-27

#### Fixed

- Large responses no longer stall and time out. `straw-sdk-go` v0.3.0 fixes the
  egress worker's download credit gate: granting credit could block the
  goroutine that carries the executor's terminal frames, so every response byte
  reached Control but the `End` frame never did and the request died on the 15s
  frame idle timeout. Whether it hit depended on the number of data frames, and
  so on socket segmentation rather than a byte threshold -- responses around
  475 KB failed intermittently and 800 KB ones almost always. Decoded HTTP
  requests failed outright; raw tunnels shared the gate but stream to the client
  as bytes arrive, so they logged the cancellation without failing the fetch.

### v0.2.0 - 2026-07-27

#### Added

- Egress workers now serve Prometheus metrics on their existing health port (default `8090`), alongside `/healthz`
  and `/readyz`. The new `straw_egress_*` series cover readiness, session saturation against the negotiated
  concurrency limit, assignment outcomes, request duration, body bytes by direction, upstream failures by canonical
  error code, and asynchronous NATS failures. Starter saturation, upstream-error and readiness alerts were added to
  `deploy/monitoring/prometheus-alerts.yml`.

### v0.1.0 - 2026-07-26

First tagged release. Install Egress before Control, then the CLI and application SDKs, per
[Compatibility and versioning](COMPATIBILITY.md). No migration applies: there is no earlier release to
upgrade from.

#### Added

- Completed routing integration: the CLI and public Go/Python SDK tags expose typed routing hints and explicit
  replayability, and REST, absolute-form proxy, and CONNECT ingress share acceptance coverage for routing, pool
  eligibility, sticky behavior, destination policy, assignment fallback boundaries, and complete control-header
  stripping. The final public dependency order is `straw-protos`/bindings `v0.3.0`, SDKs `v0.2.0`, then Straw.
- Completed runtime-admin snapshot preparation: full pre-activation validation now covers routing conditions, sticky
  coherence, executor pools, destination rules, injections, fingerprint profiles, and worker settings; destination
  rules accept raw patterns and persist deterministic normalized fields without retaining stale derived values.
- Restored the backward-compatible `routing` object on `POST /api/v1/requests`, including validated tags, country,
  region, IP type, sticky-session hints, hard worker capability constraints, and routing coverage tests.
- Made executor pools enforceable across registration and routing: disabled pools receive no new assignments, pool
  executor types/tags/capabilities and degraded-worker policy are applied, and invalid or duplicate worker pool claims
  are rejected. Added `egress.capabilities.allowed_pools` to the official worker with default/default compatibility.
- Added a standard HTTP/HTTPS forward-proxy ingress to Control, including absolute-form HTTP requests,
  policy-checked HTTP/1.1 CONNECT tunnels, proxy authentication, and bounded bidirectional NATS flow control.
- Added authenticated `X-Straw-Route-*` proxy headers for bounded tags, country, region, IP type, and sticky-session
  routing hints. Control strips the entire `X-Straw-*` namespace before decoded forwarding or CONNECT establishment,
  and proxy assignment failures can safely fall back before the first client-visible response without replay after the
  raw response or `200 Connection Established` boundary.
- Added the Control API, NATS request transport, official Egress worker, CLI, and maintained Go and Python clients.
- Added deployment-wide authentication, destination policy, worker capacity and health tracking, cancellation,
  retries for replayable requests, phase timings, and Prometheus metrics.
- Added opt-in runtime administration backed by JetStream KV, including validated snapshots, audit history, rollback,
  rollout status, worker lifecycle controls, and an API-parity dashboard.
- Added opt-in highly available Control backed by Redis, including fenced worker sessions, shared routing state,
  request ownership, remote cancellation, readiness metrics, and failure drills.
- Added opt-in receipt transport with local and S3-compatible storage, resumable uploads, SHA-256 verification,
  assignment-scoped references, stored responses, retention cleanup, and lifecycle metrics.
- Added HTTP/1.1 and HTTP/2 fingerprint profiles from the attributed `tls-client` v1.15.1 catalogue, with isolated
  session caches for PSK profiles and local-wire conformance tests.
- Added independently versioned protocol, generated binding, and SDK repositories pinned by immutable tags.
- Added local Compose profiles, adaptable production examples, operational guidance, contract references, maintained
  examples, compatibility checks, and release automation for signed multi-architecture artifacts.
- Added dependency, license, secret, conformance, race, package-graph, documentation, clean-room, image-content,
  diagnostic-redaction, SBOM, provenance, and vulnerability verification gates.

#### Security

- Bounded configuration, receipt-record, object-storage listing, request, response, and streaming parsers against
  malformed or hostile input.
- Pinned toolchains, dependencies, container builders, and GitHub Actions; release artifacts include checksums,
  inventories, attestations, signatures, and software bills of materials.
- Gated container publication on the release verification job: a tag that fails the checks, the clean-room build, the
  race suite, or the license inventory publishes no Control or Egress image.
- Pinned `golang.org/x/text` to v0.39.0 and the documentation site's transitive `minimatch` to a release carrying a
  patched `brace-expansion`, so the release-blocking vulnerability and dependency-audit gates start clean.

## Protocol and bindings

### Unreleased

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

### bindings/go/v0.6.0 - 2026-11-30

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

### bindings/go/v0.5.1 - 2026-10-31

- Re-release after the `bindings/go/v0.5.0` workflow failed at its last step. This release has no code changes.

### bindings/go/v0.5.0 - 2026-10-30

- Move the Go module to `git.kwilabs.net/straw/straw-monorepo/bindings/go` and update imports from
  `github.com/beremaran/straw-protos-go`.

### bindings/python/v0.4.0 - 2026-10-30

- Generated Python bindings for the `straw-protos/v0.4.0` protocol: minor-2 upstream-proxy support. Tagged
  `straw-protos-python/v0.4.0` on 2026-07-28 and re-tagged under the monorepo convention on 2026-10-30.

### straw-protos/v0.4.0 - 2026-07-28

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

### straw-protos/v0.3.0 - pre-1.0 release

- Establish the cleaned deployment-scoped `straw.v1` schema.
- Reserve removed tenant, permission, quota, rate-limit, and auth-scope concepts.
- Add language-neutral signing, envelope, negotiation, streaming, cancellation, error, credit, and body-reference fixtures.

## Go SDK

### Unreleased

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

### v0.5.0 - 2026-10-31

- Move the module to `git.kwilabs.net/straw/straw-monorepo/sdks/go`. Update imports from
  `github.com/beremaran/straw-sdk-go`.

### v0.4.0 - 2026-07-28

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

### v0.3.0 - 2026-07-27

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

### v0.2.0 - 2026-07-13

- Restore typed per-request routing hints for tags, country, region, IP type, and sticky sessions.

### v0.1.0 - pre-1.0 release

- Extract the Control REST client and common Egress worker machinery from `straw-oss` with preserved history.
- Consume exact `straw-protos-go v0.3.0` bindings.

## Python SDK

### Unreleased (proposed v0.3.0)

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

### v0.2.1 - 2026-10-30

- Pin exact `straw-protos v0.4.0` bindings so minor-2 upstream-proxy fields can be decoded while this direct-only worker runtime continues to advertise protocol minor 1.
- Add presence-preserving `ErrorResponse.upstream_status` support for public REST proxy diagnostics.
- Align the REST client with straw-oss's restored routing JSON contract for typed tags, country, region, IP type, and
  sticky-session hints.
- Preserve omitted versus explicit `replayable` values, including safe-method defaults and concurrent client use.
- Add client-side type checks, Control-error coverage, serialization/omission tests, and concurrency tests.

### v0.2.0 - 2026-07-13

- Restore typed per-request routing hints for tags, country, region, IP type, and sticky sessions.

### v0.1.0 - pre-1.0 release

- Extract the Control REST client and common Python Egress worker machinery with preserved history.
- Consume exact `straw-protos v0.3.0` bindings without duplicating generated code.
