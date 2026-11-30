# Protocol & bindings map — `proto/` + `bindings/go` + `bindings/python` survey

Read-only architecture survey of the wire contract and its generated surfaces at baseline **`b0f7920`** (main HEAD,
commit dated 2026-11-28; surveyed 2026-11-30). Main had moved past the workstream's `f01f15e` pointer
(`ae0032a`, `b0f7920`); per the dispatch, this map uses main HEAD as baseline. Method: full read of
`proto/straw/v1/straw.proto` (396 lines), both generated files and every hand-written file in both bindings
modules, fixture inventory with consumer grep for every key, a scripted getter/literal scan of every proto field
across `server/` + `sdks/` (non-test and test separated), and git-history checks of the validation-movement
commits. No code was executed; no files were modified. Prior context: [review 2026-11-27](../review-2026-11-27.md),
[sibling server map](server-map.md), [sibling toolchain map](toolchain-ci-map.md) (findings T5/T11/T12 cover
`buf breaking` never invoked, syntax-only fixture checks, and the missing pre-commit hook — not repeated here),
[sibling SDKs map](sdks-map.md).

Scope boundary: `sdks/go`'s own internals are the SDKs map's territory; this map covers only where `sdks/` and
`server/` meet the proto surface. Task-pool IDs below use the `P*` prefix reserved in
[architecture-entropy.md](../architecture-entropy.md).

## 1. Contract surface summary (as of `b0f7920`)

### 1.1 The straw.v1 surface

One file: `proto/straw/v1/straw.proto` (396 lines, the only `.proto` in the repo). Package `straw.v1`,
`go_package = .../bindings/go/straw/v1;strawpb` (`straw.proto:5`).

**Enums** (value ranges at `b0f7920`):

| Enum | Lines | Values | Reservations |
| --- | --- | --- | --- |
| `ErrorCode` | 7–41 | 0, 1, 6–10, 100–103, 200–205, 300–305, 400–403, 500–502 (34 values) | nums 2–5; names `TENANT_NOT_FOUND`, `INSUFFICIENT_PERMISSIONS`, `RATE_LIMIT_EXCEEDED`, `QUOTA_EXHAUSTED` (:8–9) |
| `TimeoutType` | 43–52 | 0–7 | none |
| `AssignAckCode` | 54–64 | 0–4, 6 | num 5; name `REJECTED_AUTH_SCOPE` (:55–56) |
| `RequestMode` | 66–70 | 0–2 | none |
| `ExecutorType` | 72–75 | 0–1 | none |
| `IngressMode` | 77–82 | 0–3 | none |
| `PayloadCaptureDecision` | 84–87 | **0 only** (single-value enum) | none |
| `InjectionOperationType` | 89–94 | 0–3 | none |
| `WorkerHealth` | 96–102 | 0, 1 | nums 2, 3; names `DEGRADED`, `UNHEALTHY` (:97–98) |
| `DestinationResolutionMode` | 104–111 | 0–3 | name `DESTINATION_RESOLUTION_PROVIDER_ADAPTER` (:105) |

**Messages**: `Envelope` (oneof payload, field numbers 20–26; reserved 27/`log_event`, :113–134);
`RegisterRequest` (+ nested `PoolRef`), `RegisterAck`/`RegisterAckSuccess`; `HeartbeatRequest`,
`HeartbeatAck`/`HeartbeatAckSuccess` (empty); `RuntimeConfigSnapshot`, `RuntimeWorkerSetting`,
`RuntimeConfigAck`; `AssignRequest`, `AssignAck`; `StreamFrame` (oneof payload, 10–20: `RequestStart`,
`OutboundStartFrame`, `ResponseStart`, `DataFrame`, `CreditFrame`, `BodyRefFrame`, `CancelFrame`, `ErrorFrame`,
`TrailersFrame`, `EndFrame`, `CancelledFrame`); `Header`; `ErrorFrame`/`RetryInfo`; `InjectionOperation`;
`DestinationPolicy`; `BodyRefFrame` (oneof ref: `S3BodyRef` only); `UpstreamProxyInstruction`; `RequestStart`;
`FingerprintInstruction`.

**Reservation inventory**: 18 distinct reservation sites across the file (every site listed in §4 finding P2).
As of `b0f7920`, the most recent removal was `DestinationPolicy.sni_host_mismatch_policy`/`redirect_policy`
(removed at `fb9ecef`, 2026-11-27; reserved at :319–320) — resolving the review's "dormant protocol surface"
defect for those two fields.

### 1.2 Consumer matrix (verified by getter/literal scan at `b0f7920`)

| Message | Producer(s) | Consumer(s) | Codec / channel |
| --- | --- | --- | --- |
| `Envelope` + register/heartbeat/assign payloads | control: `request_stream.go:278`, `assignment.go:266`; SDK: `runtime.go:59,101`, `types.go:372`, `assignment.go:806,848` | control: `worker_nats.go:66,102` (replies), `protocol_convert.go:111-118`; SDK `runtime.go`, `assignment.go` | proto binary in NATS request/reply + publish |
| `RegisterRequest`/`RegisterAck` | SDK `types.go:122` (`BuildRegisterRequest`) | control `worker_registry.go:166-232` (validates worker_id, executor_type, pools, capabilities) | Envelope oneof |
| `HeartbeatRequest`/`HeartbeatAck` | SDK `types.go:188` (`BuildHeartbeat`) | control `worker_registry.go:358-395` | Envelope oneof |
| `AssignRequest`/`AssignAck` | control `protocol_convert.go:12-22` | SDK `assignment.go` (`EvaluateAssignment`, `ValidateAssignRequest`); control reads ack at `assignment.go:308` | Envelope oneof |
| `StreamFrame` + all 11 payload kinds | control `request_stream.go`, `response_stream.go`, `tunnel.go`; egress `executor.go`, `response_frames.go` | both directions; SDK stream validator `stream.go:88-168` | Envelope oneof, c2e/e2c subjects |
| `BodyRefFrame`/`S3BodyRef` | control `receipt/lifecycle.go:98` | SDK `bodyref.go:32-120` (size + SHA-256 verify), scope check `assignment.go:678-684` | Envelope oneof |
| **`RuntimeConfigSnapshot`/`RuntimeWorkerSetting`/`RuntimeConfigAck`** | control `admin.go:369-375` | SDK `runtime.go:201-222` (draining switch) | **protojson over separate NATS subjects** — not in the Envelope oneof (finding P3) |

Verified non-consumer: **nothing in the repo imports `straw_protos`** outside `bindings/python` itself
(grep for `straw_protos` across all `.py`, zero hits outside the module). `sdks/python` is stdlib-only with no
protobuf dependency (`sdks/python/pyproject.toml` has no such entry) — confirming the SDKs map's claim that the
Python SDK does not use the protos. The Python bindings exist solely for out-of-repo users; their only in-repo
validation is their own 4-test conformance suite (§4 P7/P9).

### 1.3 Dead wire surface (fields with no consumer at `b0f7920`)

From the full field scan (getter reads and struct-literal writes, non-test code):

| Field (proto line) | Written by | Read by | Class |
| --- | --- | --- | --- |
| `Envelope.trace_context` (:121) | nobody | copied empty→empty in `buildReplyEnvelope` (`worker_nats.go:141`) | pass-through of nothing |
| `RegisterRequest.software_version` (:150) | SDK `types.go:146`; `cmd/egress/main.go:193` | nobody | write-only, every registration |
| `AssignRequest.selected_executor_id` (:228) | control `protocol_convert.go:16` | nobody | write-only, every assignment |
| `AssignRequest.max_inflight_upload_bytes` / `max_inflight_download_bytes` (:231–232) | control `protocol_convert.go:19-20` | nobody — but pinned "must exist" by `contract_test.go:34-48` | write-only, every assignment |
| `HeartbeatRequest.reason` (:183) | nobody | nobody | zero-touch |
| `HeartbeatRequest.worker_timestamp_ms` (:188) | SDK `types.go:197` | test only (`types_test.go:111`) | write-only telemetry |
| `OutboundStartFrame.worker_timestamp_ms` (:389) | egress `response_frames.go:27`; SDK `assignment.go:559` | nobody | write-only telemetry |
| `RequestStart.routing_metadata` (:366) | nobody | nobody | zero-touch |
| `RequestStart.selected_route_id` (:367) | control `assignment.go:326` | nobody (tests only) | write-only, every request |
| `RequestStart.payload_capture_decision` (:370) | always `UNSPECIFIED` (`assignment.go:332`) | nobody; enum has one value | vestigial (P14) |
| `DestinationPolicy.policy_version` (:331) | control `destination_policy.go:132` | control's own test only (`destination_policy_test.go:81`) | write-only, every request |

Every other field has at least one production reader or writer pair (verified individually; e.g.
`DestinationPolicy` allow/deny fields are consumed by `egress/destination_policy.go:27-113`,
`RequestStart.selected_pool_id` by `upstreamproxy.go:398`, `BodyRefFrame.expected_size_bytes`/`sha256_hex` by
`bodyref.go:38,108,112`).

**Server behavior with no proto representation** (the other direction): the straw.v1 file defines message *shapes*
only. The protocol's *behavior* lives elsewhere as Go constants and docs: NATS subject grammar
(`sdks/go/egress/types.go:112-319`), the `attempt == 1` invariant (`control/dispatch.go:22`, enforced at
`protocol_convert.go:113`), minor-negotiation rules incl. the minor-1 compatibility exception
(`protocol_convert.go:120-125`), and protocol version constants (split — P15). None of these has a fixture or
machine check tying them to the schema; `docs/architecture.md` is the only prose home.

## 2. Generation pipeline trace (as of `b0f7920`)

### 2.1 What `make generate` does

Root `Makefile:10-11` loops over both bindings modules; each module's `generate` target is two steps
(`bindings/go/Makefile:9-12`, `bindings/python/Makefile:9-12`, identical shape):

1. `buf build $(SOURCE_DIR) --output $tmp/descriptor.binpb` — buf 1.50.0 (pinned `.tool-versions`) compiles the
   whole `proto/` module into a FileDescriptorSet.
2. `protoc --descriptor_set_in=$tmp/descriptor.binpb --<lang>_out=<dir> straw/v1/straw.proto` — protoc 33.5 with
   the pinned plugin: Go via `protoc-gen-go v1.36.10` (`--go_out=. --go_opt=paths=source_relative` →
   `bindings/go/straw/v1/straw.pb.go`); Python via built-in generators (`--python_out=straw_protos
   --pyi_out=straw_protos` → `straw_pb2.py` + `straw_pb2.pyi`).

**The protoc input is the hardcoded filename `straw/v1/straw.proto` in both Makefiles.** buf builds *all* files
in the module into the descriptor set, but only the named file is code-generated. Adding a second `.proto`
requires editing both bindings Makefiles and the root `GENERATED_BINDINGS` list (§4 P8).

### 2.2 Determinism

- Tool versions pinned in `.tool-versions`: buf 1.50.0, protoc 33.5, protoc-gen-go 1.36.10 (Go), and the Python
  runtime is exact-pinned: `protobuf==6.33.5` (`bindings/python/pyproject.toml:8`) matching the gencode's
  `ValidateProtobufRuntimeVersion(..., 6, 33, 5)` (`straw_pb2.py:14-19`). Go side: `google.golang.org/protobuf
  v1.36.10` in `bindings/go/go.mod`. Generated headers record the exact generators (`straw.pb.go:2-5`:
  protoc-gen-go v1.36.10, protoc v6.33.5).
- Determinism is *enforced* by regeneration diff, not hashing: root `check-generated` (`Makefile:15-17`) re-runs
  generation and fails on `git diff --exit-code` against HEAD plus an untracked-file scan — **scoped to the three
  files enumerated in `GENERATED_BINDINGS` (:2–5)**.

### 2.3 The generated / hand-written line

| Module | Generated (protoc output) | Hand-written |
| --- | --- | --- |
| `bindings/go` | `straw/v1/straw.pb.go` only | `straw/v1/contract_test.go` (185 lines), `straw/v1/fixture_test.go` (91), `straw/v1/README.md`, module `README.md`/`Makefile`/`go.mod` |
| `bindings/python` | `straw_protos/straw/v1/straw_pb2.py`, `straw_pb2.pyi` | three near-empty `__init__.py` docstring files, `tests/test_conformance_fixtures.py` (83), module `README.md`/`Makefile`/`pyproject.toml` |

Neither bindings module contains hand-written *production* code as of `b0f7920`. The 290-line
`bindings/go/straw/v1/validate.go` was deleted at `80f0b88` (2026-11-01, "Move handwritten validation out of Go
bindings"): RequestStart validation moved to `server/internal/egress/request_validation.go` (246 lines), the
assign-request check to `sdks/go/egress/validation.go` (22 lines); `3ed4462` (same day) switched the validators to
the generated enum maps. What remains in the Go bindings is two test files that pin wire-shape facts.

**Enforcement of the line, at `b0f7920`:**

- Manual edits to the three generated files *are* caught: `check-generated` regenerates and diffs (CI via
  `check-libraries`, root `Makefile:15-17`).
- Nothing prevents a hand-written file from being clobbered if it ever shares a name with a protoc output; the
  separation is by filename convention only.
- The untracked-file scan and diff are scoped to the three enumerated files, so a *new* generated file (second
  `.proto`) would not be checked (P8).
- No pre-commit hook covers generated drift (toolchain T12); "never edit generated files" is otherwise convention
  (root `AGENTS.md`, `COMPATIBILITY.md:30`).

## 3. Duplication between `bindings/go` and `bindings/python`

There is **no production-code duplication**: both modules are pure gencode plus tests, by design after `80f0b88`.
The parallel surface is the two conformance test suites, which deliberately assert the *same* expectations from
the shared fixtures — that is the cross-language point and is legitimate:

| Expectation | Go (`bindings/go/straw/v1/`) | Python (`bindings/python/tests/`) |
| --- | --- | --- |
| Envelope+AssignAck deterministic wire hex | `fixture_test.go:15-37` | `test_conformance_fixtures.py:18-32` |
| Unknown-field round-trip preservation | `fixture_test.go:38-50` | `:29-32` |
| Unknown enum value preserved (99) | `contract_test.go:168-185` (raw bytes) | `:33-34` (constructor) |
| `attempt` owned by Envelope, not Stream/OutboundStart | `contract_test.go:151-152` (reserved check) | `:36-39` (fields_by_name) |
| RequestStart direct + upstream-proxy wire hex | **not in bindings** — lives in `server/internal/egress/request_wire_test.go:34` | `:41-79` (incl. old-decoder-strips-field-16 test `:63-79`) |
| Reserved numbers+names for removed fields | `contract_test.go:140-166` — **4 of 18 sites** | none beyond `attempt` |

What is *not* legitimate duplication: the "am I in a monorepo checkout?" skip logic is implemented twice
(`fixture_test.go:67-73` and `test_conformance_fixtures.py:14-15`, both probing for `go.work`) — a symptom of the
fixtures living outside the modules (P9/P12).

**What should be shared vs independent:** per-language runtime behavior (unknown-enum preservation, deterministic
encoding) must be tested per language — independent by necessity. The *protocol facts* (field numbers, reserved
names/ranges, enum values) are properties of `straw.proto`, not of Go; they are currently hand-maintained in the
Go test file and partially mirrored in Python. A descriptor-driven check generated from the same
FileDescriptorSet both pipelines already build would make one language the checker and keep the other as a pure
wire-hex consumer (P2/P7).

**Logic that belongs elsewhere at `b0f7920`:** none of the remaining bindings code is misplaced — the post-`80f0b88`
split put validation in its two real homes (server egress pipeline, SDK admission). The residual oddity is that
the *protocol-contract* tests live inside a generated-code module rather than in `proto/` or a conformance home;
`proto/` itself has no test target at all (`proto/Makefile:3-6` is lint + JSON syntax only).

## 4. Entropy findings (ranked by value-to-complexity)

Properties used: **SSoT** = single source of truth, **canonical** = canonical implementation, **deep** = deep
modules, **cohesion** = cohesion-coupling, **locality** = locality of change, **deletable** = deletability,
**enforceable** = enforceability.

1. **[high] P1 — Eleven wire fields have no consumer; several are written on every message.**
   What: the §1.3 table — `trace_context`, `software_version`, `selected_executor_id`, both `max_inflight_*`
   credits, `HeartbeatRequest.reason`, both `worker_timestamp_ms` fields, `routing_metadata`,
   `selected_route_id`, `payload_capture_decision`, `DestinationPolicy.policy_version`. Some add bytes to every
   registration/assignment/request (e.g. `protocol_convert.go:16-20` sets three of them unconditionally).
   Where: `proto/straw/v1/straw.proto` lines per table; writers at `control/protocol_convert.go:12-22`,
   `control/assignment.go:326-332`, `sdks/go/egress/types.go:146,197`. Property: deletable + SSoT — the schema
   advertises capabilities (per-request inflight caps, software telemetry) that no endpoint implements.
   Fix direction: one pre-1.0 proto batch — delete the fields, reserve numbers+names (established pattern,
   `fb9ecef`), update `contract_test.go:34-48` which currently *pins two of them as required*.

2. **[high] P2 — Reserved numbers/names are pinned for only 4 of 18 reservation sites, in one language.**
   What: `contract_test.go:140-166` checks RegisterRequest{5,6}, AssignRequest{2,4,5,8,9,10},
   RequestStart{1,8,13,15}, StreamFrame{2}, OutboundStartFrame{4}. Unchecked at `b0f7920`: all of
   `ErrorCode` 2–5 + 4 names (:8–9), `AssignAckCode` 5/:56, `WorkerHealth` 2–3/:98,
   `DestinationResolutionMode` :105, `Envelope` 27/`log_event` :132-133, RegisterRequest 3,4,14,17,18 + 5 names
   (:137-138), `RegisterAck` 1–3 :163-164, `HeartbeatRequest` 8 :177-178, `HeartbeatAck` 1–2 :192-193,
   `AssignRequest` 7/`stable_egress_identity` :221-222, `AssignAck` 2 :236-237, `ErrorFrame` 2,4,5 + 3 names
   :279-280, `EndFrame` 1 :296-297, `DestinationPolicy` 10,11 :319-320 (just reserved by `fb9ecef`),
   `BodyRefFrame` 2 :336-337. Deleting any of those `reserved` statements passes buf lint (STANDARD does not
   require reservations), `check-generated`, and every test; the Python suite pins only `attempt`. With `buf
   breaking` uninvoked (toolchain T5), nothing else catches it. Where: `proto/straw/v1/straw.proto` vs
   `bindings/go/straw/v1/contract_test.go:140-166`. Property: enforceable — the schema's own normative claim
   ("The current field and enum reservations are normative", `proto/straw/v1/README.md:7`) is unenforced.
   Fix direction: one test that parses the `reserved` statements out of `straw.proto` (or the buf descriptor set)
   and asserts each appears in the generated descriptor — exhaustive by construction, no hand-maintained list.

3. **[medium-high] P5 — The enum vocabulary is projected to strings in four places with no parity check.**
   What: the wire enums `IngressMode`/`ExecutorType` are re-expressed as lowercase strings in (a) SDK public API
   string→enum maps, `sdks/go/egress/types.go:160-182` (`"rest"`, `"http_proxy"`, `"connect"`, `"egress"`);
   (b) REST constants `control/request.go:69-71`; (c) enum→REST-string map `control/worker_registry.go:234-249`;
   (d) config validation literals `config/snapshot_validate.go:23-25`. The three vocabularies (proto enum, REST
   JSON, SDK API strings) agree only by convention; no test iterates the generated `IngressMode` values and
   asserts every value has a mapping in both directions. Where: those four files. Property: canonical + locality —
   adding `INGRESS_MODE_X` touches all four or silently breaks one path (SDK rejects at registration, config
   rejects at load, REST never offers it).
   Fix direction: derive one string projection from the generated enum maps in a single shared spot, plus an
   exhaustiveness test over `strawpb.IngressMode_value`.

4. **[medium-high] P3 — A second wire codec (protojson) carries three straw.v1 messages outside the Envelope.**
   What: `RuntimeConfigSnapshot`/`RuntimeWorkerSetting`/`RuntimeConfigAck` are defined in `straw.proto` (:203–218)
   but are *not* Envelope oneof members; they travel as **protojson** over separate NATS subjects — control
   publishes with `protojson.Marshal` (`admin.go:379-384`), the SDK decodes with `protojson.Unmarshal`
   (`runtime.go:247-254`) and acks with `protojson.Marshal(UseProtoNames)` (`runtime.go:220-222`). No conformance
   fixture covers the JSON form, `COMPATIBILITY.md` describes only the binary wire contract, and a field rename or
   type change breaks only this channel, undetectable by every existing test. Where: those five call sites +
   `straw.proto:203-218`. Property: SSoT — one schema, two codecs, one of them untested.
   Fix direction: either move the lifecycle channel into the Envelope/binary contract or add a JSON conformance
   fixture (both directions) pinned by control and SDK tests.

5. **[medium-high] P4 — `RuntimeConfigAck.status` is a free-form string compared against a magic literal across modules.**
   What: the SDK hardcodes `Status: "applied"` (`sdks/go/egress/runtime.go:221`); control accepts only
   `ack.GetStatus() != string(RolloutApplied)` where `RolloutApplied = "applied"` is a *REST* type constant
   (`control/admin.go:60-61,238`). The proto field is an untyped `string` (:217). No shared constant, no fixture;
   a typo or third state silently drops acks (rollout status stuck at pending). Where: those three sites.
   Property: SSoT + enforceable. Fix direction: make it a proto enum (or a constant in the SDK that control
   imports — control already depends on `sdks/go`), and cover with the P3 fixture.

6. **[medium] P6 — Six of seven top-level keys in the canonical streaming fixture have zero consumers.**
   What: `streaming.json` at `b0f7920` carries `assignment_acknowledgement` (:2), `valid_stream` (:9),
   `invalid_streams` (:37, with expected outcomes `frameSequenceGap`/`frameOffsetMismatch`/
   `frameCreditExhausted`/`frameAfterTerminal`), `error` (:55), `body_reference` (:93), `envelope_attempt` (:100)
   — none read by any Go or Python test (grep-verified). Only `request_start` (:60) is consumed
   (`server/internal/egress/request_wire_test.go:34`, `test_conformance_fixtures.py:42,68`). `envelope.json`'s
   `assign_ack` (:7) is likewise unconsumed (both suites hardcode ACCEPTED). These read as a planned
   cross-language stream-validator conformance suite that never landed; `proto/Makefile:6` checks syntax only
   (toolchain T11), so they can rot silently — e.g. `assignment_acknowledgement` lists exactly the 5 current
   `AssignAckCode` values and would go stale unnoticed if a sixth lands. Where: `proto/conformance/fixtures/v1/`.
   Property: deletable + SSoT — fixture data should encode *enforced* expectations. Fix direction: delete the dead
   keys, or (higher value) implement the consumer: a `valid_stream`/`invalid_streams` table test against
   `sdkegress.StreamValidator` in both languages is the missing stream-shape pin.

7. **[medium] P7 — The Python conformance suite is thin and one-directional relative to Go.**
   What: 4 tests (`test_conformance_fixtures.py`, 83 lines) cover Envelope+AssignAck hex, unknown-field/enum
   preservation, `attempt` ownership, and RequestStart direct/proxy. Missing vs the Go side: any reserved
   name/number pin (P2), raw-byte unknown-enum round-trip, StreamFrame shapes, credit/cancel sequences. A wire-shape
   change to e.g. `ErrorFrame` or a removed reservation passes the entire Python module's test suite. Where:
   `bindings/python/tests/test_conformance_fixtures.py` vs `bindings/go/straw/v1/{contract,fixture}_test.go`.
   Property: enforceable — the Python runtime (protobuf 6.33.5 gencode) is validated on a much smaller slice of
   the contract than the Go runtime. Fix direction: port the descriptor-based assertions (reserved sets, field
   numbers) to Python; they are cheap against `DESCRIPTOR` and need no new fixtures.

8. **[medium] P9 — The Python bindings module has zero in-repo consumers, and its only wire-shape tests skip outside the monorepo.**
   What: no file outside `bindings/python` imports `straw_protos` (§1.2); `sdks/python` is stdlib-only. So the
   entire Python wire surface exists for out-of-repo users, whose check path (`uv build --no-sources`,
   published-deps) runs the conformance tests *without* the fixtures — `test_conformance_fixtures.py:14-15`
   skips when `proto/conformance` is absent. A broken or stale `straw_pb2.py` could publish with a green suite
   (compounds toolchain T10/T11). Where: that skip + the module's isolation. Property: enforceable — the
   guarantee "Python gencode matches straw.v1" holds only inside this checkout. Fix direction: vendor the two
   fixture files into the published wheel (they are tiny) so the tests run everywhere, or document explicitly
   that wire-shape verification is monorepo-only.

9. **[medium] P8 — The generated-file boundary is enforced for exactly three named files, and the file list is hardcoded in three places.**
   What: root `Makefile:2-5` enumerates `straw.pb.go`, `straw_pb2.py`, `straw_pb2.pyi`; `check-generated`'s diff
   *and* untracked scan are scoped to that list (:16-17). The protoc input filename is hardcoded in both module
   Makefiles (`bindings/go/Makefile:12`, `bindings/python/Makefile:12`). Adding a second `.proto` therefore
   requires coordinated edits in four files, and until all of them are updated, new generated code is neither
   generated nor drift-checked. Nothing also protects hand-written files from a future name collision with a
   protoc output. Where: those sites. Property: locality + enforceable — the "generated" set should be a
   consequence of running generation, not a maintained list. Fix direction: have `check-generated` scan the two
   module directories for any dirty/untracked file after regeneration (or derive the list from buf's build
   manifest).

10. **[low-medium] P15 — Protocol version constants are split across modules with no parity check.**
    What: the worker-advertised minor is `sdks/go/egress/types.go:24` (`ProtocolMinor = 2`); the control
    acceptance ceiling is `control/worker_registry.go:23-24` (`ControlSupportedMinor = 2`); `COMPATIBILITY.md:12`
    says "protocol 1.2" in free text (toolchain T7). Control imports `sdks/go` already, so it could take the
    advertised value from the SDK; instead a bump in one without the other surfaces only as runtime registration
    rejections (`worker_registry.go:175`). Where: those three sites. Property: SSoT + enforceable. Fix direction:
    control derives its supported-minor floor/ceiling from `sdkegress.ProtocolMinor` (or a shared const), plus a
    test asserting advertised ≤ supported.

11. **[low-medium] P13 — The `attempt == 1` invariant is a code constant, not a contract statement.**
    What: control rejects any dispatch envelope whose `attempt != defaultRequestAttempt` (=1,
    `control/dispatch.go:22`, enforced at `protocol_convert.go:113`), while both reply paths copy `attempt`
    through (`worker_nats.go:140`, `sdks/go/egress/assignment.go:855`) and the fixture pins `attempt: 1`. The
    schema presents `Envelope.attempt` as a general counter; nothing in `straw.proto`, `COMPATIBILITY.md`, or a
    test states that it must be exactly 1. A future retry feature that sets attempt=2 silently turns every frame
    into a protocol error. Where: those sites + `straw.proto:120`. Property: SSoT — the invariant lives in one
    constant and a comment-free check. Fix direction: state the invariant in the proto field comment /
    COMPATIBILITY.md, or delete+reserve the field if it will never exceed 1.

12. **[low] P14 — `PayloadCaptureDecision` is a single-value enum sent on every RequestStart.**
    What: the enum has exactly one value (`straw.proto:84-87`, UNSPECIFIED); control always sends it
    (`assignment.go:332`); no consumer reads it. Same "dormant surface" class as the sni/redirect fields removed
    at `fb9ecef`. Where: those sites. Property: deletable. Fix direction: delete field + enum, reserve; or land
    the capture decision it was shaped for.

13. **[low] P10 — Stale README inside the generated package claims helpers that no longer exist.**
    What: `bindings/go/straw/v1/README.md:3-4` (last touched `0fa8e07`, 2026-07-13) says "Validation,
    registration payload construction, signing, and verification are hand-written protocol helpers" in that
    package; `validate.go` was deleted at `80f0b88` (2026-11-01) and as of `b0f7920` the package is gencode + two
    test files. Property: SSoT (docs vs code); a concrete instance of toolchain T9's one-way doc check, which
    doesn't reach this file. Fix direction: rewrite the two-line README to the post-`80f0b88` reality.

14. **[low] P11 — A contract test pins dead fields as required.**
    What: `TestAssignRequestCreditFieldsExist` (`contract_test.go:34-48`) asserts the write-only
    `max_inflight_*` fields exist, and `TestStreamFrameBodyRefCompiles` (:16-32) is a compile check. These cement
    P1's dead surface against deletion. Where: that file. Property: cohesion — contract tests should pin live
    behavior. Fix direction: fold into the P1 batch; re-pin only consumed fields (the credit *initial* values are
    consumed, `sdks/go/egress/assignment.go:290,330`).

15. **[low] P12 — Monorepo-detection skip logic duplicated across languages as a fixture-placement symptom.**
    What: `fixture_test.go:67-73` and `test_conformance_fixtures.py:14-15` each re-implement "skip if not in the
    monorepo" by probing for `go.work`. The duplication is minor per language but exists because the fixtures live
    in `proto/` rather than inside the modules that consume them. Where: those sites. Property: cohesion (minor).
    Fix direction: resolved together with P9 by vendoring fixtures into each module; otherwise leave as-is.

### Verified non-issues (checked and cleared at `b0f7920`)

- **Python SDK uses the protos?** No — zero `straw_protos`/protobuf references in `sdks/python` (confirms SDKs map).
- **Hand-written validation left in Go bindings?** No — `validate.go` gone since `80f0b88`; remaining validation is
  correctly placed in `server/internal/egress/request_validation.go` and `sdks/go/egress/validation.go` (the latter
  uses generated enum maps per `3ed4462`).
- **Review's dormant sni/redirect fields?** Removed at `fb9ecef` (2026-11-27), properly reserved.
- **Unknown-field / unknown-enum forward compatibility?** Tested in *both* languages (`fixture_test.go:38-50`,
  `contract_test.go:168-185`, `test_conformance_fixtures.py:29-34`).
- **Determinism of generation?** Pinned toolchain + regeneration-diff gate (T-map covers the check itself); the
  only gap is the three-file scoping (P8).
