# SDKs map — `sdks/go` + `sdks/python` architecture survey

Read-only architecture survey of `sdks/go` (Go) and `sdks/python` (Python) at baseline **`ae0032a`** (main,
2026-11-28), one commit ahead of the workstream's `f01f15e` pointer; the delta (`sdks/python: raise test-server
accept backlog`) touches only `sdks/python/tests/test_client.py`. Method: full read of every SDK source, test,
example, and manifest file; import scans from both SDKs into `server/` and back; tag/manifest cross-check via
`git tag` and `git diff` between tags. No code was executed; no files were modified. Prior context:
[review 2026-11-27](../review-2026-11-27.md) (defect 8), [repo overview](../repo-overview.md),
[sibling server map](server-map.md), [sibling toolchain map](toolchain-ci-map.md).

Scale at `ae0032a`: `sdks/go` is ~2.5k non-test lines across 10 implementation files (largest:
`egress/assignment.go`, 879) plus 14 test files with 59 Test/Fuzz functions and 2 fuzz targets; `sdks/python`
is 510 lines (`straw/client.py` 469, `straw/__init__.py` 41) plus 2 test files with 25 test methods.

**State of the 2026-11-27 review's defect 8 (verified at ae0032a):** most items were fixed by the merged
sdk-parity workstream `3a360f7` (2026-11-27, "Add SDK parity features and fix stale SDK docs"): Python
`download_receipt` now streams via `ReceiptDownload` (`sdks/python/straw/client.py:338-360`), Go gained
`WithTimeout` (`sdks/go/client.go:71-81`), `examples/egress-worker` exists, and the doc-rot items (README
worker advertisement, CHANGELOG contradictions, conformance doc path, AGENTS.md fixture claim, API.md retry
claim, missing type hint) are all corrected in that commit. The residual asymmetries this map covers are listed
in §1.3 and findings K4/K10/K11.

## 1. Public API surface

### 1.1 `sdks/go` — root package `straw` (Control REST client)

| Capability | Exported symbols (file:line at ae0032a) |
| --- | --- |
| Client construction | `Client`, `NewClient(baseURL, apiKey, ...Option)` (`client.go:21-45`), `Option`, `WithHTTPClient` (`client.go:56`), `WithTimeout` (`client.go:71`) |
| Request submission | `(Client).Do(ctx, Request) (*Response, error)` (`client.go:84`) |
| Receipts | `CreateReceipt` (`client.go:101`), `UploadReceiptPart(ctx, id, part, io.Reader, size, checksum)` (`client.go:118`), `CompleteReceipt` (`client.go:152`), `GetReceipt` (`client.go:164`), `DownloadReceipt → (io.ReadCloser, error)` — streams, caller closes (`client.go:176`) |
| Request/response types | `Request` (with custom `MarshalJSON`, `types.go:311`), `RoutingHints`, `BoolPtr`, `Header`, `RequestBody`, `Response`, `ResponseBody`, `Timing` (`types.go:191-279`) |
| Receipt types | `Receipt`, `CreateReceiptInput` (`types.go:253-271`) |
| REST enums (string-backed, rejecting unknown values on decode/encode) | `BodyMode` + `ParseBodyMode` (`types.go:13-74`), `ReceiptDirection` + parse (`types.go:77-128`), `ReceiptState` + parse (`types.go:131-188`) |
| Errors | `ErrorResponse` (incl. `Retryable`, `RetryAfterMs`, `UpstreamStatus *uint32`), `APIError` (`types.go:282-306`) |

### 1.2 `sdks/go` — package `egress` (worker protocol machinery)

| Capability | Exported symbols (file:line at ae0032a) |
| --- | --- |
| Protocol constants | `ProtocolMajor`/`ProtocolMinor` = 1/2 (`types.go:22-24`) |
| Executor seams | `Executor`, `DeploymentExecutor`, `BodyRefResolver`, `TunnelOpener`, `TunnelTarget` (`types.go:42-67`) |
| Registration/session | `Identity`, `Capabilities`, `Capacity`, `HeartbeatArgs` (`types.go:70-109`); `BuildRegisterRequest` (`types.go:122`), `BuildHeartbeat` (`types.go:188`); `Register`, `Heartbeat`, `Run` (register-retry loop 1 s→30 s doubling, re-register on session loss) (`runtime.go:53,98,135`) |
| Assignment runtime | `Worker`, `WorkerOptions`, `NewWorker`, `(Worker).Serve/ActiveRequests/SetDraining/Draining` (`assignment.go:33-162`); `AssignmentServer`, `AssignmentFactory`, `NATSConn` interfaces (`runtime.go:30-49`) |
| Admission | `EvaluateAssignment(req, capacity) AssignAckCode` (`types.go:225`), `ValidateAssignRequest` (`validation.go:12`) |
| Subject grammar | `RegistrationSubject`, `HeartbeatSubject`, `ControlInboxPrefix`, `WorkerInboxPrefix`, `(Identity).InboxPrefix`, `AssignmentSubject`, `StreamSubject`, `ValidateSubjectToken`, `StreamDirection` + `Direction{ControlToExecutor,ExecutorToControl}` (`types.go:112-319`) |
| Streams/credit | `FrameOutcome` (+7 values) with `IsProtocolError`, `StreamValidatorOptions`, `StreamValidator` (`Accept/GrantCredit/Terminated/IdleExpired`), `NewStreamValidator[WithOptions]` (`stream.go:10-122`) |
| Envelope codec | `MarshalEnvelope`, `UnmarshalEnvelope` (thin wrappers over `proto.Marshal/Unmarshal`) (`types.go:357-379`) |
| Body-ref download | `HTTPBodyRefResolver{Client, Now}` implementing `BodyRefResolver`: signed-URL fetch with expiry check, size cap via `LimitReader`, SHA-256 verify (`bodyref.go:26-120`) |
| Config validation | `ValidateMaxPayload` (64 KiB safety margin), `ValidateServers` (`types.go:322-354`) |

### 1.3 `sdks/python` — package `straw` (REST client only, stdlib-only)

| Capability | Exported symbols (file:line at ae0032a) |
| --- | --- |
| Client construction | `Client(base_url, token="", timeout=None)` (`client.py:363-367`) |
| Request submission | `Client.do(Request) → Response` (`client.py:369`) |
| Receipts | `create_receipt` (`client.py:379`), `upload_receipt_part(receipt_id, part, data: bytes, sha256_hex="")` (`client.py:390`), `complete_receipt` (`client.py:400`), `get_receipt` (`client.py:407`), `download_receipt → ReceiptDownload` file-like, streaming + context manager (`client.py:338-360, 410`) |
| Request/response types | `Request`, `RequestBody`, `RoutingHints`, `Header`, `Response`, `ResponseBody`, `Timing`, `Receipt`, `ErrorResponse` — dataclasses with `to_json`/`from_json` and strict field-type checks (`client.py:74-328`) |
| REST enums | `BodyMode`, `ReceiptDirection`, `ReceiptState` (str-Enums; constructors accept member or string, reject unknown at construction *and* serialization) (`client.py:19-37`) |
| Errors | `APIError(http_status, response)` (`client.py:331-335`) |
| Wire path constants | `REQUESTS_PATH`, `RECEIPTS_PATH` (`client.py:14-15`, re-exported `__init__.py:24-25`) — **zero in-repo consumers** (finding K8) |

### 1.4 Gaps between the two SDKs — deliberate vs accidental

Deliberate and enforced:
- **Python has no egress worker.** Pinned by a test: `tests/test_public_surface.py:8-10` asserts `straw.egress`
  does not exist and is not in `__all__`. Documented in `sdks/python/README.md:3-4`, `API.md:4`. The Go SDK is
  the only worker path (root `AGENTS.md`: "Use the Go SDK for custom egress workers").
- **Neither SDK retries.** Go `API.md:4` states it explicitly ("the SDK provides no retry helper"); Python has
  none. Retry permission travels as the `replayable` field and is executed by the *worker*, not clients
  (`server/internal/egress/executor.go:329-381`).

Residual asymmetries at ae0032a (post-parity-workstream):
- **Receipt part upload**: Go streams (`io.Reader` + explicit size, `client.go:118`); Python takes in-memory
  `bytes` only (`client.py:390`) — no streaming path and no way to set `Content-Length` for a large part.
  Bounded by the stdlib-only constraint; see K11.
- **Routing hint typing**: Go's `RoutingHints.Tags` is `[]string` (unrepresentable-wrong, `types.go:206-212`);
  Python passes any value through verbatim to Control for validation (`client.py:130-140`, documented in
  `sdks/python/API.md:6-9`) — including serializing `tags=None` as JSON `null` (pinned by
  `tests/test_client.py:107-108`). See K9.
- **Where the safe-method `replayable` default lives**: Go bakes it into `Request.MarshalJSON` (any
  serialization, `types.go:311-327`); Python applies it only inside `Client.do` via
  `to_json(default_replayable=True)` (`client.py:374`; bare `to_json()` omits the field, `client.py:168`).
  Same documented rule (`docs/end-users/request-api.md:43,68`: wire default is `false`, "Tagged Go and Python
  clients default GET, HEAD, OPTIONS to true") implemented at different layers — see K3.

## 2. Coupling analysis

### 2.1 Text diagram (verified import edges at ae0032a)

```text
                        proto/straw.v1 (wire contract + conformance fixtures)
                                     |
                    +----------------+----------------+
                    |                |                |
              bindings/go      bindings/python     (swift, apple — out of scope)
                    |                ^
                    |                | not imported by sdks/python (REST-only, deps = [])
            sdks/go/egress           |
             |        \              |
             |         \  sdks/python/straw  (stdlib urllib; no bindings, no worker)
             |          \              |
             |           v             v
             |      [external consumers: custom workers, Python REST callers]
             |
     +-------+-------- server/ (go.work member; consumes sdks/go at main, NOT a pinned tag)
     |       |
     |  internal/control        cmd/{control,egress}
     |   - subject grammar       - ValidateServers / ValidateMaxPayload (cmd mains)
     |   - StreamValidator       - CLI uses root pkg straw (internal/cli/cli.go:17)
     |   - Marshal/UnmarshalEnvelope
     |   - runtime config snapshot decode
     |
     +-- internal/egress  (official worker)
          - `type Worker = sdkegress.Worker`  (worker.go:18, type ALIAS)
          - Executor implements sdkegress.Executor seam
          - bodyRefAdapter delegates to sdkegress.HTTPBodyRefResolver (executor.go:317-320)
          - tunnelAdapter wraps executor.openTunnel into sdkegress.TunnelOpener (registration.go:24-47)
```

### 2.2 What the SDKs do NOT do

- Neither SDK imports `server/internal/...` (zero edges; depguard's deny anchor plus module separation).
  `sdks/go/AGENTS.md:7` states the rule; verified by import scan at ae0032a.
- No server-side *policy* logic is duplicated in either SDK: destination policy, SSRF checks, routing-rule
  evaluation, and retry execution all stay in `server/internal/{control,egress}`. The SDK's `EvaluateAssignment`
  (`egress/types.go:225`) is *executor-side admission* (draining/mode/capacity), which the official worker runs
  through the aliased `Worker` — there is no second copy of it in `server/internal/control`.
- No wire details leak into the **Python** public API at all: it speaks plain JSON over HTTP, depends on nothing
  (`pyproject.toml:8` `dependencies = []`), and never touches `bindings/python`.
- In the **Go** SDK, `strawpb.*` (generated bindings) *does* appear in the public surface of `egress`: the
  `Executor.Execute`, `BodyRefResolver.DownloadBodyRef`, `TunnelOpener.OpenTunnel`, `Capabilities.AllowedPools`,
  and `Capacity.SupportedModes` signatures all name generated types (`egress/types.go:43-97`). This is inherent
  to a worker SDK (executors must read the protocol), but it means every generated-type change is an SDK
  breaking-change event, and custom workers transitively pin `bindings/go` through `sdks/go`.

### 2.3 The shared surface, characterized

The server map noted 15 non-test server files importing `sdks/go`; from the SDK side, that consumed surface is
small and stable-looking (verified by symbol scan at ae0032a):

| Consumed by | Symbols |
| --- | --- |
| `internal/control` (subject grammar + stream mechanics) | `AssignmentSubject`, `StreamSubject`, `ValidateSubjectToken`, `RegistrationSubject`, `HeartbeatSubject`, `MarshalEnvelope`, `UnmarshalEnvelope`, `StreamValidator` + `FrameOutcome` values, `Direction{ControlToExecutor,ExecutorToControl}` (`control/{worker_registry,worker_nats,assignment,request_stream,response_stream,protocol_convert,runtime_snapshot}.go`) |
| `cmd/control`, `cmd/egress` (config validation) | `ValidateServers`, `ValidateMaxPayload` (`cmd/control/main.go`, `cmd/egress/main.go`; also `internal/natsx/connection.go:ValidateMaxPayload`) |
| `internal/egress` (official worker) | **`Worker` via type alias** (`worker.go:18`), `NewWorker`/`WorkerOptions`, `Identity`, `Capabilities`, `Executor` seam, `HTTPBodyRefResolver`, `TunnelTarget`/`TunnelOpener` (`worker.go:27-37`, `registration.go:11-47`, `executor.go:317`) |
| `internal/cli` (public CLI) | root package `straw` client (`cli.go:17`) |

Is this deliberately stable or accidental? **Deliberate in fact, under-documented in policy.** Evidence for
deliberateness at ae0032a: `docs/architecture.md:175` lists `sdks/go/egress` as "shared NATS subjects,
envelopes, payload validation, and stream validation"; the official worker is *defined as* the SDK's Worker
(`worker.go:17-18`: "The SDK-owned assignment runtime used by the official worker"); and the SDK's own
conformance test (`egress/conformance_test.go`) exists precisely to keep the public surface wire-compatible
without `internal/*` imports. What is missing: **no stability policy for this shared surface.** The server
consumes it at `main` through `go.work` (unpinned, `go.work:5-9`), while external custom workers consume it at
tag `sdks/go/v0.5.0`. A protocol change that lands in `main`'s `egress/` is immediately live for the official
worker but invisible to tagged external workers until a re-tag — and nothing (doc, lint, or test) says which of
the ~30 exported symbols are contractually frozen for external workers versus free to move with server
development. See K6.

## 3. Duplication within each SDK (+ Deletion Test per layer)

### 3.1 `sdks/go`

- **Three parallel string-enum implementations** (`BodyMode`, `ReceiptDirection`, `ReceiptState`,
  `types.go:13-188`): each repeats Parse + `UnmarshalJSON` (reject unknown) + `MarshalJSON` (validate). The
  pattern is uniform and small; Go's type system cannot share it without generics plumbing that would obscure
  the three constant sets. Deletion Test: deleting any one breaks its JSON boundary — **keep** (idiomatic, not
  entropy), though a shared helper could shave ~60 lines.
- **Two frame-chunking layers with the same magic constant**: `egress/assignment.go:24`
  (`responseFrameDataBytes = 32 << 10`) re-chunks every executor data frame under credit in
  `publishResponseData` (`assignment.go:363-384`), while the official executor *also* reads upstream into a
  32 KiB buffer and sends per-read frames (`server/internal/egress/executor.go:48,446`) — a third copy in
  `examples/egress-worker/main.go:59`. The SDK layer is the enforcing one; the executor layer's constant is
  redundant as long as it matches. Deletion Test: deleting the executor-side constant changes nothing observable
  (SDK re-chunks) — **redundant**, finding K5.
- **15 s frame idle timeout in two places**: `egress/assignment.go:20` (`frameIdleTimeout`, worker side of c2e
  and tunnel streams) and `server/internal/control/dispatch.go:20` (`defaultFrameIdleTimeout`, Control side of
  e2c). No shared constant, no parity test. Deletion Test: neither is deletable (each side needs its own
  validator), but they must equal — **duplicated protocol timing**, finding K2.
- **Vestigial inbox-prefix API**: `ControlInboxPrefix` (`types.go:252`), `WorkerInboxPrefix` (`types.go:255`),
  `(Identity).InboxPrefix` (`types.go:203`) have **zero production callers** in the entire monorepo (server,
  SDK runtime, examples); only `egress/inbox_test.go:5-27` touches them. The docs describe them as ACL-design
  prefixes (`docs/end-users/egress-worker.md:165-170`), but no Straw code configures a NATS connection with
  scoped reply inboxes (no `CustomInbox` anywhere; the reference worker uses default auto-inboxes via
  `msg.Respond`). Doc, API, and reference implementation tell three different stories — finding K1.
- **Envelope codec** (`MarshalEnvelope`/`UnmarshalEnvelope`, `types.go:357-379`) is a 5-line wrapper over
  `proto.Marshal`/`Unmarshal` plus nil-check. Deletion Test: deleting it forces `proto.Marshal` + error wrapping
  into 8 call sites in the SDK and ~6 in server — **keep** (it is the single choke point both sides use, which
  is exactly why server consumes it).

### 3.2 `sdks/python`

- **One HTTP plumbing path**: `Client._open` (`client.py:431-459`) is the only place that builds requests,
  attaches auth, and maps `HTTPError` → `APIError`; `_request`/`_json_request` are 2-line readers over it. No
  second error path (the non-JSON fallback at `client.py:451-458` feeds the same `APIError`). Deletion Test:
  collapsing further would lose the streaming `download_receipt` seam — **keep as is**.
- **Enum validation appears twice per enum by design**: construction (`__post_init__`) and serialization
  (`to_json`) both re-parse, so a *mutated* field is still rejected (pinned by
  `tests/test_client.py:157-166`). Deletion Test: dropping the `to_json` re-check lets post-construction
  mutation emit invalid wire values — **keep** (it is the stdlib dataclass equivalent of Go's validating
  `MarshalJSON`).
- **Dead public surface**: `REQUESTS_PATH`/`RECEIPTS_PATH` exported in `__init__.py:24-25` with zero in-repo
  consumers; Go keeps its equivalents unexported (`client.go:16-17`). Deletion Test: safe — finding K8.

## 4. Manifest & pin state at ae0032a (current state only)

| Fact | Evidence at ae0032a | Status |
| --- | --- | --- |
| `sdks/go` pins `bindings/go v0.5.0` | `sdks/go/go.mod:6` | **Stale vs canonical line.** Tags present: `bindings/go/v0.5.0`, `bindings/go/v0.5.1`. `git diff bindings/go/v0.5.0..v0.5.1 -- bindings/go/` shows the *only* in-module delta is `bindings/go/CHANGELOG.md` — v0.5.1 is a no-code re-release, so nothing breaks, but the SDK manifest points one release behind the canonical tag (finding K4). Inside the workspace, `go.work:3-7` overrides the pin to local `./bindings/go`, so drift is invisible locally; it only matters for out-of-workspace consumers and `published-deps-check` (whose CI absence is T10 in the toolchain map — not repeated here). |
| `sdks/go` requires `nats-server/v2 v2.11.9` as a **direct** dependency | `sdks/go/go.mod:7` | Inherent, not fixable: it is imported only by one test file (`egress/conformance_wire_test.go:8`) but Go modules require a library's own test deps in the main require block. Consumers do not build it (module-graph pruning). Noted for completeness; no action. |
| `sdks/go` released tag vs manifest | tag `sdks/go/v0.5.0`; `CHANGELOG.md` has 3 Unreleased bullets (WithTimeout, egress-worker example, assignment-mode validation move) | Manifest is at the tagged version with unreleased work pending — consistent with release flow ("tag must match project manifest"). No drift. |
| `sdks/python` manifest vs tags | `pyproject.toml:3` `version = "0.3.0"`; only tag `sdks/python/v0.2.1`; CHANGELOG header "Unreleased (proposed v0.3.0)" with a **Breaking** streaming-download bullet | Consistent: 0.3.0 is unreleased, and the breaking change correctly defers it past v0.2.x. (The missing `## v0.2.1` changelog section for the released tag is T6 in the toolchain map — not repeated here.) |
| Python runtime deps | `pyproject.toml:8` `dependencies = []`; build backend setuptools 80.9.0 pinned (`pyproject.toml:11`) | Matches stdlib-only claim; CI builds with `uv build --no-sources` (`sdks/python/Makefile`). |
| Go minimum version | `go.mod:3` `go 1.25.0`; AGENTS.md claims 1.25.0 "verified minimum" for both modules | Consistent with declared floor; dev/CI on 1.26.5 (`.tool-versions`). |

## 5. Test strategy per SDK

### 5.1 `sdks/go` (59 Test/Fuzz functions, 14 test files at ae0032a)

- **Unit, behavior-pinning**: REST enum wire values + unknown-value rejection (`client_test.go:45-85`),
  replayable default matrix incl. explicit-false and concurrent non-mutation (`client_test.go:87-199`), receipt
  ID path escaping across all four endpoints (`client_test.go:250-306`), API error envelope field-by-field
  (`client_test.go:308-323`), `WithTimeout` deadline + option precedence both orderings (`client_test.go:325-382`).
  Egress side: admission precedence (`assignment_test.go:116`), stream validator rules/credit/offset/idle
  (`stream_test.go:16,49,68`), subject token safety (`types_test.go:134`), payload/server validation
  (`types_test.go:164-190`), body-ref download/verify/failure mapping + out-of-scope key rejection
  (`bodyref_test.go`, `assignment_test.go:126`). These **pin behavior** (exact wire values, error envelopes,
  ordering), not just code paths.
- **Conformance (SDK-only)**: `conformance_test.go` proves the public API speaks the real NATS wire protocol
  against an embedded in-process NATS server (`conformance_wire_test.go`) with a stub executor — no
  `internal/*` imports. It plays the Control role **by hand** (subscribe/reply, exact-session assign, c2e/e2c
  streams, `conformance_test.go:160-297`). Per `sdks/go/AGENTS.md:30`, no SDK test reads `proto/conformance`
  fixtures — those belong to bindings/server; the session-level protocol has no shared fixture (finding K7).
- **Fuzz**: `FuzzUnmarshalEnvelope`, `FuzzStreamFrameSequences` (also run by CI fuzz-smoke per toolchain map).
- **Untested non-trivial logic at ae0032a**: the 60 s worker-drain abandon path (`assignment.go:154-176`,
  `workerDrainTimeout`) — exercising it deterministically needs a 60-second test; the runtime-snapshot
  subscription's `SetDraining` wiring is covered only at the unmarshal level
  (`runtime_test.go:126`), not end-to-end through a live snapshot publish.

### 5.2 `sdks/python` (25 test methods, 2 test files at ae0032a)

- **Unit, behavior-pinning**: routing serialization/omission (`test_client.py:64-93`), replayable tri-state
  incl. concurrent shared-request safety (`test_client.py:95-104, 234-264`), enum rejection at construction and
  on mutated fields (`test_client.py:144-166`), strict response parsing — missing required fields and wrong
  JSON types raise with field-named messages (`test_client.py:373-422`), receipt ID escaping across all four
  endpoints (`test_client.py:168-202`), API error contract incl. non-JSON/HTML error bodies and
  `upstream_status` presence (`test_client.py:293-371, 556-572`).
- **Streaming download**: chunked-transfer test asserts the first read returns *before* the server finishes
  sending (`test_client.py:476-512`) — this pins the B-era fix (streaming, not buffering) behaviorally.
- **B1 harness confirmation**: the accept-backlog fix landed in `ae0032a` itself ("sdks/python: raise
  test-server accept backlog for macOS") as `request_queue_size = 64` on a `_ThreadingHTTPServer` subclass in
  the shared `_Server` helper (`tests/test_client.py:42-49`). **Confirmed: `_Server` is the only HTTP server
  harness in `sdks/python/tests/`** (the directory contains exactly `test_client.py` and
  `test_public_surface.py`; no other `ThreadingHTTPServer`/backlog configuration exists at ae0032a).
- **Untested at ae0032a**: `Client(timeout=...)` (`client.py:364,446`) — grep of the test suite shows no test
  exercises a timeout (the only "timeout" hit is a thread-join timeout in the harness); the Go counterpart is
  pinned by `TestClientWithTimeoutAppliesDeadline`. Finding K10.

## 6. Entropy findings (ranked by value-to-complexity)

IDs use the `K*` prefix reserved for SDKs in the [workstream task pool](../architecture-entropy.md). All line
numbers at ae0032a unless stated otherwise.

**K1 — Reply-inbox scoping: docs, API, and reference implementation disagree (security-relevant)** — *high*
- What: `docs/end-users/egress-worker.md:165-170` tells external workers to scope reply subjects under
  `_INBOX.ctl` / `_INBOX.wrk.<worker_id>` "for an ACL design"; the SDK exposes those prefixes
  (`egress/types.go:252,255,203`); but no Straw code configures scoped inboxes (no `CustomInbox` anywhere; the
  reference worker and official server use default auto-generated reply inboxes), so the documented ACL pattern
  does not match what a straw-built worker actually emits. The three helpers have zero production callers; only
  `egress/inbox_test.go:5-27` pins them.
- Where: `sdks/go/egress/types.go:203,252,255`; `docs/end-users/egress-worker.md:165-170`; `egress/inbox_test.go`.
- Property violated: **single-source-of-truth** (three encodings of one security-relevant contract, none
  authoritative) + **deletability** (tests protect code nothing calls).
- Fix direction: pick one story — either wire `nats.CustomInbox` into a documented worker-connection setup so
  the ACL guidance is real, or rewrite the doc section to describe actual auto-inbox behavior with a correct
  NATS account policy, and delete the three helpers plus `inbox_test.go`.

**K2 — 15 s frame idle timeout duplicated across the protocol boundary with no parity proof** — *high*
- What: the stream idle timeout that decides "this stream is dead" is hardcoded on both sides: worker side
  `sdks/go/egress/assignment.go:20`, Control side `server/internal/control/dispatch.go:20`. Both feed a
  `StreamValidator` (the same SDK type, different constants). If either drifts, one side declares streams dead
  the other still considers live — silent data loss or hung requests with no test to catch it.
- Where: `sdks/go/egress/assignment.go:20`; `server/internal/control/dispatch.go:20`.
- Property violated: **single-source-of-truth** / **enforceability**.
- Fix direction: export the constant from `sdks/go/egress` (it already owns stream validation), have Control
  consume it, and add a one-line parity assertion; bundle with K5 as a "shared protocol constants" batch.

**K3 — Same `replayable` safe-method default implemented at different layers in the two SDKs** — *medium*
- What: GET/HEAD/OPTIONS → `replayable: true` is applied inside Go's `Request.MarshalJSON` (any serialization,
  `sdks/go/types.go:311-327`) but only inside Python's `Client.do` via `to_json(default_replayable=True)`
  (`sdks/python/straw/client.py:374`; bare `to_json()` omits the field, `client.py:168`). A user serializing a
  request directly gets different wire payloads in the two SDKs for the same logical request. The rule is
  documented once more in `docs/end-users/request-api.md:43,68` — three encodings total.
- Where: `sdks/go/types.go:311-327`; `sdks/python/straw/client.py:168,374`; `docs/end-users/request-api.md:43,68`.
- Property violated: **canonical implementation** / **cohesion-coupling**.
- Fix direction: move the default to one canonical layer in both SDKs (serialization is the natural home — it
  already exists in Go) and keep the existing cross-language tests as the parity proof.

**K4 — `sdks/go` pins `bindings/go v0.5.0`; canonical line is v0.5.1** — *medium (trivial fix)*
- What: `sdks/go/go.mod:6` pins `bindings/go v0.5.0`. Verified at ae0032a that the in-module diff between
  `bindings/go/v0.5.0` and `v0.5.1` is CHANGELOG-only (no-code re-release), so nothing breaks — but the SDK
  manifest points one release behind the canonical tag, and any future out-of-workspace build resolves a module
  graph rooted at the superseded version. The workspace (`go.work:5-9`) masks this locally.
- Where: `sdks/go/go.mod:6`; tags `bindings/go/v0.5.{0,1}`.
- Property violated: **single-source-of-truth** (canonical release line).
- Fix direction: bump the pin to v0.5.1 in the next SDK change (or its own one-line commit); no re-tag needed if
  bundled with pending Unreleased work.

**K5 — Response frame chunking implemented in two layers; same 32 KiB constant in three places** — *medium*
- What: the SDK worker re-chunks every executor data frame to ≤32 KiB under credit
  (`sdks/go/egress/assignment.go:24,363-384`), while the official executor also buffers upstream reads at
  32 KiB and emits per-read frames (`server/internal/egress/executor.go:48,446`); a third copy sits in
  `sdks/go/examples/egress-worker/main.go:59`. The SDK layer is the enforcing one, so the executor constant is
  currently redundant — but nothing records that relationship, and a future "make chunking bigger" change has
  to touch two files in two modules (plus the example) to stay consistent.
- Where: `sdks/go/egress/assignment.go:24`; `server/internal/egress/executor.go:48,446`;
  `sdks/go/examples/egress-worker/main.go:59`.
- Property violated: **canonical implementation** / **locality of change**.
- Fix direction: delete the executor-side constant (send whole reads; let the SDK chunk) or share one exported
  constant; bundle with K2.

**K6 — The server-consumed "shared surface" of `sdks/go/egress` has no stability policy** — *medium (doc-only)*
- What: 15 non-test server files consume ~30 exported SDK symbols, including the official worker being a type
  alias of `sdkegress.Worker` (`server/internal/egress/worker.go:18`). The server tracks this at `main` via
  `go.work`; external custom workers track it at tag `sdks/go/v0.5.0`. Nothing states which symbols are frozen
  for external workers versus free to move with server development, so a server-driven protocol fix can silently
  break the published SDK's contract (or vice versa). The depguard gap on this edge is already task S9/T8 in
  the pool; this finding is the *policy* half, not the lint half.
- Where: `server/internal/egress/worker.go:17-18`; `docs/architecture.md:175` (the only doc line calling it
  "shared"); `go.work:3-7`; tag `sdks/go/v0.5.0`.
- Property violated: **enforceability** / **single-source-of-truth**.
- Fix direction: add a short "SDK shared surface" section to `COMPATIBILITY.md` enumerating the consumed symbol
  set (subject builders, envelope codec, StreamValidator, Worker + seams) with an explicit stability rule for
  pre-1.0; pair with S9's depguard constraint so the *set* is machine-checked.

**K7 — SDK conformance test hand-codes the Control side of the protocol; no shared session-level fixture** — *low-medium*
- What: `sdks/go/egress/conformance_test.go:160-297` plays Control by hand (subjects, ack codes, envelope
  shapes, assign→RequestStart→terminal sequence) against an embedded NATS server. That stub is a second encoding
  of the assignment sequence; it stays green even if real Control's semantics change, because it is
  self-consistent. Mitigation exists — `server/internal/control/upstream_proxy_integration_test.go:70` runs
  real Control against the (aliased) SDK worker — but the proto conformance fixtures cover wire hex only, so the
  *session* protocol has no fixture both sides share.
- Where: `sdks/go/egress/conformance_test.go:160-297`; `proto/conformance/fixtures/v1/` (wire-only);
  `server/internal/control/upstream_proxy_integration_test.go:70`.
- Property violated: **single-source-of-truth**.
- Fix direction: either add a session-level conformance fixture (register→heartbeat→assign→stream transcript)
  consumed by both SDK and server tests, or document explicitly that the SDK stub pins only SDK-side behavior
  and the server integration test is the cross-check.

**K8 — Dead exported path constants in the Python SDK** — *low (trivial deletion)*
- What: `REQUESTS_PATH`/`RECEIPTS_PATH` are exported (`sdks/python/straw/client.py:14-15`,
  `__init__.py:24-25`) with zero in-repo consumers (tests and example build paths via the client only); Go keeps
  its equivalents unexported (`sdks/go/client.go:16-17`). Pre-1.0, and root working agreement forbids chasing
  backwards compatibility.
- Where: `sdks/python/straw/__init__.py:24-25`; `sdks/python/straw/client.py:14-15`.
- Property violated: **deletability**.
- Fix direction: delete both constants and their `__all__` entries.

**K9 — Python routing hints serialize `null` for `tags=None`; Go cannot represent the same mistake** — *low*
- What: `RoutingHints.to_json` emits non-list `tags` verbatim (`sdks/python/straw/client.py:132-135`), so
  `RoutingHints(tags=None)` serializes `{"tags": null}` — a payload Control must reject, pinned as expected
  behavior by `tests/test_client.py:107-108`. The pass-through design is deliberate ("Control validates",
  `sdks/python/API.md:6-9`), but omission is the natural encoding for "no value" (every other empty member is
  omitted, `client.py:136-139`), and Go's typed `[]string` makes the class of error unrepresentable
  (`sdks/go/types.go:206-212`).
- Where: `sdks/python/straw/client.py:130-140`; `sdks/python/tests/test_client.py:107-108`.
- Property violated: **cohesion-coupling** (inconsistent omission rule within one struct).
- Fix direction: omit non-list `tags` (or at least `None`) and update the pinning test; keep scalar pass-through
  if the doc contract wants it.

**K10 — Python `Client(timeout=...)` has no test coverage** — *low*
- What: the timeout parameter flows into `urlopen` (`sdks/python/straw/client.py:364,446`) but no test exercises
  it (the only "timeout" in the suite is a harness thread-join). The Go counterpart's deadline behavior and
  option precedence are pinned (`sdks/go/client_test.go:325-382`). A regression that drops the timeout argument
  would pass `make check`.
- Where: `sdks/python/straw/client.py:364,446`; `sdks/python/tests/test_client.py` (no coverage).
- Property violated: **enforceability** (behavior without a pin).
- Fix direction: one slow-handler test asserting the call fails with a timeout-class error near the configured
  deadline.

**K11 — Python receipt part upload is bytes-only where Go streams** — *low (product decision)*
- What: `upload_receipt_part(receipt_id, part, data: bytes)` (`sdks/python/straw/client.py:390`) requires the
  whole part in memory and derives `Content-Length` from it; Go takes `io.Reader` + explicit size
  (`sdks/go/client.go:118`). Receipts exist for large bodies, so the SDK that cannot stream an upload is the one
  most likely to need them. Bounded by the stdlib-only constraint (urllib has no streaming-body API), so this is
  "deliberate by constraint" rather than accidental — but it is undocumented as a limitation.
- Where: `sdks/python/straw/client.py:390`; `sdks/go/client.go:118`.
- Property violated: **cohesion-coupling** (capability gap unmarked at the boundary).
- Fix direction: document the in-memory limit in `sdks/python/API.md` + README, or accept a file-like object with
  an explicit size parameter if stdlib support allows.

**K12 — `sdks/go/AGENTS.md` claims "retry types" that do not exist** — *low (trivial doc fix)*
- What: the structure section says the root package contains "shared request, response, receipt, and **retry**
  types" (`sdks/go/AGENTS.md:5`), but no retry type exists — only `ErrorResponse.Retryable`/`RetryAfterMs`
  fields (`sdks/go/types.go:286-289`), and `API.md:4` explicitly states "the SDK provides no retry helper". A
  future contributor could be led to look for (or add) a retry layer that the design deliberately excludes.
- Where: `sdks/go/AGENTS.md:5`; `sdks/go/types.go:286-289`; `sdks/go/API.md:4`.
- Property violated: **single-source-of-truth** (doc of record vs code).
- Fix direction: reword to "receipt and error types".

**K13 — Dead conditional in the egress-worker example** — *low (trivial)*
- What: `examples/egress-worker/main.go:43` checks `resp.StatusCode < 0 || resp.StatusCode > 999`, which
  `net/http` can never produce (status codes are always 100–599). Examples are the onboarding surface for custom
  workers; dead defensive code there teaches a wrong habit.
- Where: `sdks/go/examples/egress-worker/main.go:43`.
- Property violated: **deletability**.
- Fix direction: delete the branch.

### Findings explicitly NOT raised (covered elsewhere or verified non-issues)

- `published-deps-check` missing from CI / root `check` — toolchain map finding T10.
- Missing `## v0.2.1` section in `sdks/python/CHANGELOG.md`; COMPATIBILITY matrix staleness — T6/T7.
- depguard does not govern the server→sdks/go edge or test files — S9/T8 (this map contributes the symbol
  inventory for that batch via §2.3 and K6).
- `nats-server/v2` as a direct require in `sdks/go/go.mod` — inherent to Go module semantics for library test
  deps (§4); not fixable, no consumer impact.
- The three parallel string-enum implementations in `sdks/go/types.go` and the double enum validation in
  `sdks/python` — Deletion Test says keep (§3).
