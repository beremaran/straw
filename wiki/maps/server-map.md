# Server map — `server/` architecture survey

Read-only architecture survey of `server/` (Go) at baseline **`ae0032a`** (main, 2026-11-28), one commit
ahead of the workstream's `f01f15e` pointer; the delta (`sdks/python: raise test-server accept backlog`)
touches no server code. Method: per-file import scan of `cmd/` + `internal/`, direct reads of every state,
policy, config, and error-handling file, cross-check against `.golangci.yml` depguard rules and
`docs/architecture.md`. No code was executed; no files were modified. Prior context: [review 2026-11-27](../review-2026-11-27.md),
[repo overview](../repo-overview.md).

Scale at `ae0032a`: 163 `.go` files under `cmd/` + `internal/`, ~36k lines including tests; largest non-test
files are the vendored fingerprint catalogue (`internal/egress/profilecatalog/*_profiles.go`, ~5.9k lines)
and `internal/config/config.go` (725).

## 1. Package dependency graph

Actual non-test import edges at `ae0032a` (import scan; test-only edges noted separately):

```text
cmd/control ──> internal/{config, control, fingerprint, logging, natsx, objectstore, receipt}
cmd/egress  ──> internal/{config, egress, logging, natsx, upstreamproxy}
cmd/straw   ──> internal/cli
internal/cli          ──> (no server-internal imports; uses stdlib + sdks/go)
internal/config       ──> internal/{netpolicy, upstreamproxy}
internal/control      ──> internal/{config, fingerprint, natsx, netpolicy, receipt}
internal/egress       ──> internal/{egress/profilecatalog, fingerprint, natsx, netpolicy, upstreamproxy}
internal/egress/profilecatalog ──> (none)
internal/fingerprint  ──> internal/egress/profilecatalog
internal/logging      ──> (none)
internal/natsx        ──> (none non-test)
internal/netpolicy    ──> (none)
internal/objectstore  ──> (none)
internal/proxytemplate ──> (none)
internal/receipt      ──> internal/objectstore
internal/upstreamproxy ──> internal/proxytemplate
```

Test-only edges (excluded from depguard by the `!**/*_test.go` file patterns): `internal/control` tests
import `egress`, `objectstore`, `testutil`, `upstreamproxy`; `internal/natsx` tests import `testutil`;
`internal/egress` tests import `egress/testsupport/wiretest`.

### depguard: enforced vs actual

As of `ae0032a`, the root `.golangci.yml` (rules `control-command` … `objectstore`, lines 44–146) has a rule
for every package directory in `cmd/` and `internal/`. **The actual non-test graph matches the allow-lists
exactly: zero violations, no edge needs an exception.** Notable design points, all verified at `ae0032a`:

- `internal/control` may not import `internal/egress` (and does not); control↔egress share semantics only
  through `internal/netpolicy`, the proto bindings, and `sdks/go`.
- `internal/fingerprint` is an intentional **seam**: a ~40-line façade (`Names`, `Contains`,
  `ContractRevision`) over `egress/profilecatalog` so that `control` (allowed to import `fingerprint` but not
  `profilecatalog`) and `egress` both reach the catalogue through one narrow door. Deletion Test: deleting it
  would spread a direct `control → egress/profilecatalog` edge against the depguard direction — do not treat
  it as a shallow module.
- The `egress` rule's self-allow (`internal/egress` in its own allow-list, `.golangci.yml:104`) is a no-op.

### Edges depguard does NOT govern (coverage gaps)

1. **Cross-module edges are unregulated.** 15 non-test `server/` files import the public
   `git.kwilabs.net/straw/straw-monorepo/sdks/go` module (`cmd/control/{main,runtime}.go`,
   `cmd/egress/main.go`, `internal/{cli/cli,control/assignment,control/protocol_convert,control/request_stream,
   control/response_stream,control/runtime_snapshot,control/worker_nats,control/worker_registry,
   egress/{executor,registration,worker},natsx/connection}.go`). `internal/control` in particular consumes the
   public SDK for subject grammar and validation (`sdkegress.AssignmentSubject`, `ValidateSubjectToken` at
   `internal/control/worker_registry.go:452,670`) and stream mechanics (`sdkegress.NewStreamValidator`,
   `UnmarshalEnvelope`). depguard's deny anchor is only `server/internal`, so any future
   `control → sdks/go → (anything)` drift is unenforced.
2. **Test files are outside all rules** (every rule excludes `*_test.go`), so test code may import any
   internal package — currently used for `egress`/`objectstore`/`testutil` from control tests.
3. `internal/logging`, `internal/testutil`, and `internal/egress/testsupport/wiretest` have no rule of their
   own; they are only reachable from files that do carry rules (or from excluded test files), so this is
   latent, not active.

## 2. State ownership

All rows verified against code at `ae0032a`.

| State | Owner | Storage / sync |
| --- | --- | --- |
| Request lifecycle (validated request, deadline, cancel) | `control.DefaultRequestDispatcher` per call (`internal/control/dispatch.go:175-220`) | per-request `context.WithCancel`; no cross-request mutation except the metrics counters |
| In-flight requests + cancellation | `control.InFlightRegistry` (`internal/control/inflight.go:16-37`) | local `map[string]inFlightEntry` under `sync.Mutex`; HA adds KV owner record (`claimRequest`/`renewRequest`, `runtime_state.go:418-497`) + one renew goroutine per request (`inflight.go:136-158`) + per-instance NATS cancel subscription |
| Worker sessions (registry) | `control.WorkerRegistry` (`internal/control/worker_registry.go:130-139`) | `mu` guards only `settings`/`pools`; sessions live in a `workerStore`: `memoryWorkerStore` (mutex, TTL map, `worker_store.go:9-152`) or `JetStreamRuntimeState` (KV, optimistic-concurrency retry loops, `runtime_state.go:46-305`). HA heartbeats carry a session-ID fence (`heartbeatWorker`, `runtime_state.go:209-241`) |
| Worker failure cooldown | same two stores, **two shapes** | memory: fields inside `workerSession` (`failures`, `cooldownUntil`, `worker_registry.go:108-109`); HA: separate KV keys `failure.*`/`cooldown.*` (`runtime_state.go:277-305`). See finding 6 |
| Sticky session pins | `control.StickyBackend` | in-process `StickyStore` (mutex+TTL, `routing.go:560ff`) or `sharedStickyBackend` → KV (`runtime_state.go:386-412`) |
| Deployment config (durable) | `control.RuntimeConfigStore` / `NATSConfigStore` (`config_store.go:29-142`) | single KV key `deployment`, optimistic-concurrency `Update` with revision; history retained per `history_limit` |
| Deployment config (active) | `control.ConfigCache` (`config_cache.go:10-62`) | `atomic.Pointer[cachedSnapshot]`; snapshots are immutable, read via `Clone()` |
| Static service config | `internal/config` structs | one JSON file per service (`LoadControl`/`LoadEgress`, `config.go:199-254`); defaults applied in `applyDefaults`; secrets referenced by env-var **name** in the file, resolved at the cmd boundary |
| Egress HTTP/1.1 fallback cache | `Executor.http11Cache` (`http11_cache.go:16-69`) | mutex + LRU list, hard cap 1024 hosts |
| Egress upstream connection pool | `upstreamConnectionPool` (`connection_pool.go:26-56`) | mutex; one `*http.Transport` per exact key (deployment, mode, scheme, host, port, dialIP, profile, h2) |
| TLS session caches (fingerprinted) | `Executor.profileSessionCaches` (`profile_registry.go:14-30`) | per-profile uTLS LRU, capacity 32, only for PSK-capable profiles |
| NATS connections | `natsx.Connection` (`internal/natsx/connection.go:16-58`) | created once in each cmd `main`, passed by reference to registry/dispatcher/admin (control) or SDK run loop (egress); no global state |
| Egress worker session runtime | **SDK-owned**: `sdks/go/egress.Worker` via type alias (`internal/egress/worker.go:15-43`) | session lifecycle, heartbeats, and assignment handling live in the public SDK; server side only adapts executor + `SessionTracker`/`atomic.Bool` readiness in `cmd/egress/main.go:236-283` |

Shared-mutable-state audit at `ae0032a`: every shared map has a mutex or atomic owner listed above; the
dispatcher's round-robin cursor is mutex-guarded (`routing.go:115-132`). No unsynchronized shared state found.

## 3. Config & environment handling

Single authoritative source per service at `ae0032a`: one JSON file (schema version `v1`, unknown fields
rejected, 4 MiB cap — `config.go:256-306`) plus env vars for secrets. Env-var **names** live in the config
structs (`NATSConfig.UsernameEnv`, `ObjectStorageConfig.AccessKeyEnv`, …) and values are resolved only at the
cmd boundary (`cmd/control/runtime.go:78,140,177-188,216,240`, `cmd/control/main.go:70-71`,
`cmd/egress/main.go:74-75`) — except upstream-proxy credentials, resolved inside
`internal/upstreamproxy.Resolve` (`upstreamproxy.go:340,366`). Two deviations:

- `STRAW_AUTH_TOKEN` is the only secret **not** named in the config file; it is read directly twice in
  `cmd/control/runtime.go:78` (receipt handlers) and `:140` (request API). The empty-token startup warning
  (`runtime.go:142`) covers the request API but not the receipt path's separate read. (The review-2026-11-27
  defect "no startup warning" is fixed at `ae0032a`.)
- Duplicated/latent default values: see finding 4.

## 4. Error handling & retry idioms

Two internally consistent idioms, one per service half, plus plain `%w` errors in leaf packages:

- **Control**: canonical registry `ErrorRegistry` (`internal/control/errors.go:106-135`) maps
  `ErrorCode → {category, code string, message, retryable, HTTP status}`; `errors_test.go:66ff` pins every
  row. `ValidationError` (client input) and `PipelineError` (dispatch) are the two error carriers; retryability
  is metadata for callers, not server-side behavior.
- **Egress**: `executionError{code strawpb.ErrorCode, fact string, timeoutType}` built via
  `executorFailure(...)` (`internal/egress/execution_error.go`, facts at `executor.go:27-45`); error codes are
  proto enum values, the control registry's *string* codes are re-declared for metrics (finding 3).
- **Retry**: one place — `Executor.doRequestWithRetry` (`executor.go:328-395`): a fixed 2-attempt loop, no
  backoff, retry only on `http_1_1_required` when the request is replayable; it caches the HTTP/1.1-only host
  in the bounded fallback cache. No other retry/backoff helper exists in `server/` at `ae0032a`; control's
  "retry" concepts are response metadata (`RetryAfterMs`, `errors.go:13`) and worker cooldown, not retries.

## 5. Logging & observability

- **Logging**: consistent. One builder, `logging.New(service)` (JSON handler, `internal/logging/logging.go`),
  installed via `slog.SetDefault` in both cmd mains; only 9 non-test files touch `slog`, all for operational
  concerns — request-path failures travel as structured error frames/envelopes, not logs.
- **Metrics**: consistent pattern per service: a private `prometheus.NewRegistry()` (never the default
  registerer), a pre-registered `Metrics` struct for hot paths, and `CounterFunc`/`GaugeFunc` collectors that
  pull from a `Stats()` source (`control/metrics.go:27-44,128-138`; egress mirrors with
  `RegisterReadinessCollector`/`RegisterSessionCollector`, wired in `cmd/egress/main.go:205-216`). Cardinality
  is bounded by design (error-code labels from a fixed set).

## 6. Entropy findings (ranked by value-to-complexity)

Severity: **H** = correctness/maintenance risk on a security-relevant path, **M** = real drift risk or dead
weight, **L** = hygiene. "Property" names follow the workstream vocabulary.

1. **[H] Header-deny semantics exist in three implementations with three different sets.**
   Where: `internal/netpolicy/headers.go:25-58` (map + per-path policy bits; used by control proxy ingress
   `proxy_handler.go:335`, raw responses `raw_response.go:88,109`, injection validation
   `config/snapshot_validate.go:339`); `internal/egress/request_validation.go:221-228` (`deniedHeader`: host,
   content-length, transfer-encoding, connection, proxy-authorization, `x-straw-*` — a strict subset); and
   REST validation `internal/control/request.go:544-571` (syntax + Host only, no netpolicy call).
   Why it is entropy: the question "which headers must not pass" has one canonical answer in `netpolicy` but
   two paths bypass it — a REST request can carry `keep-alive`, `te`, `trailer`, `upgrade`, `proxy-authenticate`
   through Control and Egress to the upstream, while the proxy path rejects them. Single-source-of-truth and
   canonical-implementation violations on a security-relevant boundary.
   Fix direction: add an inbound/REST policy bit (or reuse `HeaderInjection`) in `netpolicy` and call it from
   `request.go` and egress's `safeOutboundHeader`, deleting the private lists.

2. **[H] The resolved-IP deny precedence chain is written twice, coupled by comment only.**
   Where: `internal/control/destination_policy.go:343-369` (`evaluateLiteralIPDeny`) and
   `internal/egress/destination_policy.go:18-50` (`validateResolvedIP`); both cross-reference each other in
   comments ("matching this override precedence exactly", `control/destination_policy.go:335-342`).
   Why it is entropy: the order (Is4In6 → allowed_cidrs override → denied_cidrs → metadata/loopback/link-local/
   multicast/private → default-deny prefixes) is the security contract between the two halves; a change in one
   must be mirrored in the other and nothing at `ae0032a` proves they agree. The *dual* check itself is
   intentional defense-in-depth (pre-dispatch fail-fast vs post-DNS authoritative — documented in
   `docs/architecture.md:84-88`); the duplication of the *ordering* is not. Canonical-implementation +
   locality-of-change violations.
   Fix direction: extract the ordered predicate into `netpolicy` (e.g. `IPDenyDecision(addr, allowed, denied)`)
   consumed by both, or add a cross-package parity test feeding identical inputs to both functions.

3. **[H] Egress metrics re-declare Control's canonical error-code strings with no enforcement.**
   Where: `internal/egress/metrics.go:14-41` (18 constants) vs `internal/control/errors.go:106-135`
   (`ErrorRegistry[].Code`). The comment at `metrics.go:26-28` admits the coupling: "They must stay identical
   to internal/control/errors.go" — but no test at `ae0032a` compares them (grep for parity: none).
   Why it is entropy: dashboards select on these labels across both jobs; a renamed code in one half silently
   splits the series. Single-source-of-truth violation forced by depguard (egress cannot import control).
   Fix direction: move the canonical code strings to a shared leaf package (both halves may import it under the
   current rules), or add a parity test that fails on divergence.

4. **[M] Duplicated defaults for timeouts and frame size, with one divergent value.**
   Where: `internal/control/dispatch.go:24-26` (`defaultMaxFrameDataBytes = 1048576`,
   `defaultRequestTimeoutMS = 60000`, `maxTimeoutDurationMs`) vs `internal/config/config.go:333-339`
   (`MaxTimeoutMs = 120_000`, `MaxFrameDataBytes = 1_048_576`) and `config.go:35`
   (`MaxRequestTimeoutMS`, same expression as `maxTimeoutDurationMs`).
   Why it is entropy: three sources of truth for two defaults; the production path passes config values so the
   60 s vs 120 s divergence is latent, but `effectiveDefaultTimeout` (`protocol_convert.go:61-71`) still falls
   back to the private 60 s constant when a deployment snapshot sets no default. Single-source-of-truth.
   Fix direction: have control consume `config`'s constants; delete the private copies.

5. **[M] IDNA hostname normalization is implemented twice with identical parameters.**
   Where: `internal/config/snapshot_destination.go:25,228-247` (`snapshotIDNA`, rule-pattern normalization) and
   `internal/control/request.go:83,513` (`idnaLookup`, target-host normalization); both construct
   `idna.New(idna.MapForLookup(), idna.VerifyDNSLength(true))`, then diverge in surrounding trim/lowercase/
   label-validation details.
   Why it is entropy: rule and target must normalize identically for deny matching to be sound (a rule written
   for `exämple.com` must match the request's normalized host); two code paths can drift independently.
   Canonical implementation. Fix direction: one `netpolicy.NormalizeHostname` used by both.

6. **[M] Worker cooldown state has two storage shapes; one is dead on the HA path.**
   Where: `workerSession.failures`/`cooldownUntil` (`internal/control/worker_registry.go:108-109`) are only
   written/read by `memoryWorkerStore` (`worker_store.go:59-60,110-113`); the HA path stores cooldown in
   separate KV keys (`runtime_state.go:277-305`) and consults `workerCoolingDown` instead
   (`worker_registry.go:626-642`). Consequently `runtimeStateForSession`'s `now.Before(session.cooldownUntil)`
   check (`worker_registry.go:566`) is always false for HA sessions — dead logic on one of two paths.
   Why it is entropy: one concept, two representations; the unexported fields look live but carry no state in
   the shared profile. Cohesion-coupling + deletability. Fix direction: delete the fields (the store interface
   already exposes `workerCoolingDown`) or move cooldown fully behind `workerStore`.

7. **[M] Three local/HA implementation pairs share interfaces but no contract tests.**
   Where: `workerStore` (`memoryWorkerStore` vs `JetStreamRuntimeState`), `StickyBackend` (`StickyStore` at
   `routing.go:560ff` vs `sharedStickyBackend` at `runtime_state.go:399-412`), and `InFlightRegistry` local map
   vs shared claim/renew/release. The pairs are intentional (default profile = Core NATS only; HA is opt-in —
   ADR 0001, `docs/architecture.md:68-71`).
   Why it is entropy: TTL semantics, session fencing, and failure-window behavior must match across each pair
   for a deployment to be upgradeable local→HA, but at `ae0032a` each implementation is tested in isolation.
   Locality-of-change. Fix direction: one table-driven contract suite per interface, run against both
   implementations (the interfaces already exist for exactly this).

8. **[L] `docs/architecture.md` source map omits nine packages that exist at `ae0032a`.**
   Where: `docs/architecture.md:170-182` lists `cmd/control`, `cmd/egress`, `internal/natsx`, the SDKs, proto,
   bindings, and deploy dirs; it omits `internal/config`, `netpolicy`, `receipt`, `objectstore`, `fingerprint`,
   `upstreamproxy`, `proxytemplate`, `logging`, and `cli`.
   Why it is entropy: the doc-of-record for runtime structure under-describes the package graph by ~a third.
   Fix direction: complete the source map (one line per package).

9. **[L] depguard does not govern the server → public-SDK edge.**
   Where: 15 non-test files import `sdks/go` (see §1 coverage gap 1); e.g. `internal/control/worker_registry.go:15,452`.
   Why it is entropy: the enforced dependency direction stops at the module boundary; the server's internals
   depend on its own public SDK for wire grammar, which means SDK releases constrain server internals without a
   lint rule or doc saying so. Fix direction: extend depguard to constrain `straw-monorepo/sdks` usage per
   package, or move the shared subject/stream helpers into a leaf internal package.

10. **[L] `STRAW_AUTH_TOKEN` breaks the "env names live in config" pattern and is read twice.**
    Where: `cmd/control/runtime.go:78` and `:140`; every other secret has a `*Env` field in
    `internal/config` (`config.go:87-90,106,115,144-145`).
    Why it is entropy: two reads of one value, one warning site; the receipt handler's authentication silently
    inherits whatever the request API read. Single-source-of-truth (minor). Fix direction: add a
    `TokenEnv` field to `ControlConfig` and resolve once in `runDeploymentControl`.

11. **[L] `internal/proxytemplate` — security-relevant allowlist, zero tests.**
    Where: `internal/proxytemplate/template.go` (106 lines; AST walk restricting proxy credential templates to
    `lower`/`upper` + literals); sole consumer `internal/upstreamproxy`. No `_test.go` in the package at
    `ae0032a`; `upstreamproxy_test.go` exercises it only through rendering.
    Why it is entropy: a template-injection guard whose rejection paths are untested. Fix direction: table test
    of accept/reject AST cases directly against `Parse`.

12. **[L] `internal/egress/profilecatalog` has no package-local tests.**
    Where: ~5.9k lines of vendored catalogue data + `profiles.go`; no `_test.go` in the directory at
    `ae0032a`. Indirect coverage exists and is decent: `internal/egress/profile_conformance_test.go:126`
    (`TestEveryAdvertisedProfileCompletesALocalWireRequest`) drives every advertised profile over a local wire,
    plus family-level golden checks (`:78`) and PSK resumption (`:140`).
    Why it is entropy: the remaining gap is catalogue *data invariants* (unique ClientHello IDs, valid spec
    conversion) which no test asserts. Fix direction: one invariant test over `MappedTLSClients`.

13. **[L] `roundRobinCursor.index` grows without bound per pool key.**
    Where: `internal/control/routing.go:115-132`; keyed by pool (bounded in practice by the number of pools,
    but nothing evicts). Why it is entropy: unbounded-by-design map in a long-lived process; negligible today.
    Fix direction: note or cap; low priority.

14. **[Info] `ExecutorOptions.insecureSkipVerify` remains a test-only knob.**
    Where: `internal/egress/executor.go:71,131`. At `ae0032a` it is **unexported** (the review-2026-11-27 cited
    an exported `InsecureSkipVerify` at `48a5554c`) — improved; still no config path, used only by tests.
    Deletion Test: deleting it breaks tests only — acceptable as-is; document it as test-only.

### Verified NOT entropy (resist "fixing" these)

- **depguard rules vs actual graph**: exact match at `ae0032a` (§1). Do not "simplify" the allow-lists.
- **control↔egress *dual* destination check**: intentional, documented defense-in-depth; only the ordering
  duplication (finding 2) is entropy.
- **memory vs JetStream store pairs**: intentional profile split (finding 7 is about missing contract tests,
  not about deleting one side).
- **`internal/fingerprint` façade**: load-bearing depguard seam (§1), not a shallow module.
- **SDK-owned egress worker runtime** (`worker.go:15-43`): deliberate — the public SDK owns session mechanics;
  the server adapts. Not a forwarding layer to inline.

## 7. `docs/architecture.md` verification (against `ae0032a`)

Claims checked and **confirmed**: fail-fast literal-IP + host-rule pre-check in Control
(`control/destination_policy.go:95-105`); Egress post-DNS authoritative check with CNAME lookup failure →
`destination_denied` (`egress/destination_policy.go:64-84,45-47`); built-in denied prefix list and the five
metadata IPs match `netpolicy/netpolicy.go:6-29` byte-for-byte; HA session fence + TTL on worker KV records
(`control/runtime_state.go:209-241`); request ownership with cross-instance NATS cancellation
(`control/inflight.go:39-56,86-101`); replayable-by-default GET/HEAD/OPTIONS in tagged clients
(`sdks/go/types.go:312-317`); Admin/Config API + dashboard routes (`control/admin_handler.go:30-39`,
`dashboard.html` embedded at `:48`); redirects never followed — `CheckRedirect` rejects on both transports
(`egress/executor.go:489,520`) with pass-through tests (`executor_test.go:323-328`).

Stale/incomplete at `ae0032a`:

- **Source map omits nine packages** (finding 8) — the only materially wrong/incomplete claim found.
- Profile count drift: [repo overview](../repo-overview.md) and [review 2026-11-27](../review-2026-11-27.md)
  cite "79 fingerprint profiles"; `MappedTLSClients` holds **76** entries at `ae0032a`
  (`egress/profilecatalog/profiles.go`). The wiki numbers predate the baseline; refresh them.

## 8. Test coverage map (module granularity, at `ae0032a`)

| Package | Non-test scale | Tests | Assessment |
| --- | --- | --- | --- |
| `internal/control` | ~5.9k lines, 24 non-test files | 31 test files incl. fuzz + e2e (`proxy_dispatch_e2e_test.go`, `runtime_state_integration_test.go` gated on `STRAW_TEST_NATS_URL`) | deep; error registry rows pinned (`errors_test.go:66ff`) |
| `internal/egress` (excl. subdirs) | ~4.5k lines | 19 test files incl. fuzz, wire conformance, pool/http2/proxy suites | deep |
| `internal/egress/profilecatalog` | ~5.9k lines | **none in-package** (finding 12; indirect wire coverage via egress) | gap: data invariants |
| `internal/config` | ~1.7k lines | 4 test files incl. fuzz | good |
| `internal/receipt` | ~1.5k lines | 4 test files incl. fuzz + state machine | good |
| `internal/objectstore` | ~0.9k lines | local + s3 suites, S3 fuzz | good |
| `internal/upstreamproxy` | 571 lines | 1 suite (372 lines) | adequate; template edge untested directly (finding 11) |
| `internal/netpolicy` | ~140 lines | 2 suites | good for size |
| `internal/proxytemplate` | 106 lines | **none** (finding 11) | gap |
| `internal/fingerprint` | 39 lines | 1 suite | adequate |
| `internal/natsx` | 80 lines | 1 suite | thin but the package is a thin wrapper |
| `internal/logging` | 26 lines | 1 suite | fine |
| `internal/cli` | 257 lines | 1 suite | thin relative to flag surface (14 flags, body modes) |
| `cmd/control`, `cmd/egress` | wiring + health | health tests, egress main test | wiring is integration-tested via `make dev` only (no CI stack smoke — review defect 6, still open at `ae0032a`) |

## Sources

- Import scan + file reads at `ae0032a` (this session; read-only).
- `.golangci.yml:44-146` (depguard rules), `docs/architecture.md`, `server/AGENTS.md`, root `AGENTS.md`.
- Prior dated history: `wiki/review-2026-11-27.md` (defects 1–8; #4 dormant policy fields — now `reserved` in
  `proto/straw/v1/straw.proto:320,362`, fixed), `wiki/repo-overview.md`.
