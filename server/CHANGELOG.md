# Changelog

All notable changes are documented here. The project follows [Semantic Versioning](https://semver.org/) once releases
are tagged.

## Unreleased

## 0.4.0 - 2026-12-03

### Changed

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

### Fixed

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

## 0.3.1 - 2026-10-31

### Changed

- Move the Go module to `git.kwilabs.net/straw/straw-monorepo/server`.
- Build against `bindings/go` and `sdks/go` v0.5.0 from `git.kwilabs.net/straw/straw-monorepo`.
- Remove the documentation website. The Markdown manual in `docs/public` stays.

## 0.3.0 - 2026-10-30

### Added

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

### Compatibility

- Direct-local configuration and DNS/CIDR/CNAME enforcement remain the default. New Control accepts older direct
  minor-0/minor-1 workers, including published minor-1 runtimes that omitted the reply-envelope minor; proxy pools
  require fresh IDs, exact minor-2 claims, and a Control-first rollout before minor-2 workers and canary routes.

### Protocol minor-2 rollout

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

See [Operations](../docs/operators/operations.md#roll-out-upstream-proxy-pools) for validation details. Roll back by disabling
proxy routes and pools, then selecting an existing or fresh direct pool. Never change a proxy pool to direct execution
under the same ID. Back up JetStream runtime configuration and receipt records or objects before stateful upgrades.
Use immutable binary or image digests. Restore state only when release notes require a data-format rollback. A failed
post-publish smoke test triggers rollback.

## 0.2.1 - 2026-07-27

### Fixed

- Large responses no longer stall and time out. `straw-sdk-go` v0.3.0 fixes the
  egress worker's download credit gate: granting credit could block the
  goroutine that carries the executor's terminal frames, so every response byte
  reached Control but the `End` frame never did and the request died on the 15s
  frame idle timeout. Whether it hit depended on the number of data frames, and
  so on socket segmentation rather than a byte threshold -- responses around
  475 KB failed intermittently and 800 KB ones almost always. Decoded HTTP
  requests failed outright; raw tunnels shared the gate but stream to the client
  as bytes arrive, so they logged the cancellation without failing the fetch.

## 0.2.0 - 2026-07-27

### Added

- Egress workers now serve Prometheus metrics on their existing health port (default `8090`), alongside `/healthz`
  and `/readyz`. The new `straw_egress_*` series cover readiness, session saturation against the negotiated
  concurrency limit, assignment outcomes, request duration, body bytes by direction, upstream failures by canonical
  error code, and asynchronous NATS failures. Starter saturation, upstream-error and readiness alerts were added to
  `deploy/monitoring/prometheus-alerts.yml`.

## 0.1.0 - 2026-07-26

First tagged release. Install Egress before Control, then the CLI and application SDKs, per
[Compatibility and versioning](../COMPATIBILITY.md). No migration applies: there is no earlier release to
upgrade from.

### Added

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

### Security

- Bounded configuration, receipt-record, object-storage listing, request, response, and streaming parsers against
  malformed or hostile input.
- Pinned toolchains, dependencies, container builders, and GitHub Actions; release artifacts include checksums,
  inventories, attestations, signatures, and software bills of materials.
- Gated container publication on the release verification job: a tag that fails the checks, the clean-room build, the
  race suite, or the license inventory publishes no Control or Egress image.
- Pinned `golang.org/x/text` to v0.39.0 and the documentation site's transitive `minimatch` to a release carrying a
  patched `brace-expansion`, so the release-blocking vulnerability and dependency-audit gates start clean.
