# Straw API, SDK, Protocol, and Developer Experience Findings

Assessment date: 2026-07-28

## Executive Assessment

The REST request surface and Go REST client are the strongest public developer surfaces. They are close to a release-candidate level after contract drift and error-handling issues are corrected. The Go worker SDK is substantial but still has authentication and lifecycle reliability blockers. The Python REST client is usable but incompletely distributed. The Python worker runtime is experimental and should not be included in a stable-v1 promise.

| Surface | Current assessment |
|---|---|
| REST request contract | Strong beta or release candidate |
| Go REST SDK | Strong beta |
| Python REST SDK | Beta |
| Protobuf worker contract | Feature-rich but not ready to freeze |
| Go worker SDK | Beta with authentication and lifecycle blockers |
| Python worker SDK | Experimental |
| Generated binding workflow | Good foundation with incomplete release guarantees |
| Package publishing and onboarding | Pre-market, particularly for Python |

No files were changed and no tests were executed during the underlying static review.

## Verified Strengths

### API-STR-01: The Request Contract Is Explicit

The public request documentation defines schema shape, validation, limits, routing, replayability, success semantics, and stable errors:

- `straw-oss/docs/public/api/requests.md:26-78`
- `straw-oss/docs/public/api/requests.md:80-134`
- `straw-oss/docs/public/api/requests.md:136-165`
- `straw-oss/docs/public/api/requests.md:167-222`

Strong design choices include:

- Duplicate header values are representable.
- Arbitrary header bytes are base64-safe.
- Destination HTTP errors remain successful Straw transports.
- Replay permission is explicit.
- SDKs do not automatically retry unsafe requests.
- `upstream_status` distinguishes provider CONNECT failures from destination status.
- Limits and destination-policy behavior are documented.

The server rejects unknown request fields using strict JSON decoding:

- `straw-oss/internal/control/request.go:98-169`

One documented strictness guarantee, rejection of trailing JSON values, is not implemented and is tracked in the security findings.

### API-STR-02: Version Pinning and Compatibility Discipline Are Strong

The project deliberately separates canonical protocol source, generated language bindings, SDKs, and runtime:

- `straw-protos/README.md:3-14`
- `straw-oss/docs/public/architecture.md:172-182`

The runtime pins exact public dependency releases:

- `straw-oss/go.mod:5-13`
- `straw-oss/pyproject.toml:1-8`

The compatibility matrix documents rollout ordering and old-minor support:

- `straw-oss/docs/public/compatibility.md:6-15`
- `straw-oss/docs/public/compatibility.md:62-72`

Compatibility testing runs old Go and Python decoders against new wire data rather than only inspecting JSON fixtures:

- `straw-oss/scripts/verify-protocol-compatibility.sh:23-63`
- `straw-oss/scripts/verify-protocol-compatibility.sh:105-137`
- `straw-oss/.github/workflows/compatibility.yml:27-43`

This is materially stronger than most pre-1.0 protocol projects.

### API-STR-03: Generated Bindings Are Reproducible and Reviewed

Both binding workflows:

- Resolve an exact source tag and SHA.
- Pin generator versions.
- Generate twice and compare hashes.
- Detect manual generated-file changes.
- Open reviewed pull requests.

Evidence:

- `straw-protos-go/.github/workflows/generate-bindings.yml:27-58`
- `straw-protos-go/.github/workflows/ci.yml:22-31`
- `straw-protos-python/.github/workflows/generate-bindings.yml:27-59`
- `straw-protos-python/.github/workflows/ci.yml:25-35`

The Python binding includes type stubs and checks its protobuf runtime version:

- `straw-protos-python/straw_protos/straw/v1/straw_pb2.py:1-19`
- `straw-protos-python/straw_protos/straw/v1/straw_pb2.pyi:1-102`

### API-STR-04: The Go Worker SDK Handles Complex Streaming Concerns

The Go SDK exposes registration, heartbeats, capacity, decoded HTTP, raw tunnels, flow control, body references, cancellation, deadlines, and exact-session NATS subjects:

- `straw-sdk-go/egress/types.go:40-99`
- `straw-sdk-go/egress/assignment.go:30-93`

It has regression coverage for the former large-download deadlock:

- `straw-sdk-go/egress/download_stall_test.go:55-115`
- `straw-sdk-go/CHANGELOG.md:10-25`

Its fake-wire conformance test exercises registration, heartbeat, assignment, and response streaming through a real `nats.Conn`:

- `straw-sdk-go/egress/conformance_test.go:3-8`
- `straw-sdk-go/egress/conformance_test.go:55-135`

### API-STR-05: REST SDK Baselines Are Sensible

Both SDKs:

- Preserve the public ordered header representation.
- Model routing hints.
- Apply safe-method replayability defaults.
- Expose retry metadata without automatic retry.
- Model optional upstream proxy status.

Go context support is idiomatic:

- `straw-sdk-go/client.go:55-69`
- `straw-oss/docs/public/sdk.md:56-61`

Python preserves tri-state replayability:

- `straw-sdk-python/straw/client.py:77-117`
- `straw-sdk-python/API.md:13-15`

Both SDKs contain concurrency and defaulting tests:

- `straw-sdk-go/client_test.go:99-143`
- `straw-sdk-python/tests/test_client.py:114-141`

### API-STR-06: Runnable Examples Are Exercised

The main repository runs curl, CLI, Go SDK, and Python SDK examples against a disposable stack:

- `straw-oss/examples/live-smoke.sh:17-23`
- `straw-oss/.github/workflows/profile-smoke.yml:40-52`

The public SDK guide demonstrates deadlines, typed errors, environment-backed tokens, routing, and receipts:

- `straw-oss/docs/public/sdk.md:5-91`
- `straw-oss/docs/public/sdk.md:93-155`

## P0 Findings

### API-P0-01: Worker Authentication Contract Is Advertised but Not Enforced

The protocol exposes `credential_id`, `signed_token`, nonce, and issuance time:

- `straw-protos/straw/v1/straw.proto:151-170`

The Go helper says Control enforces replay protection through Redis:

- `straw-protos-go/straw/v1/registration_sign.go:16-25`

The threat model says protocol messages are signed and validated:

- `straw-oss/docs/public/threat-model.md:22-28`

Control does not inspect those authentication fields:

- `straw-oss/internal/control/worker_registry.go:158-215`

The official worker creates an ephemeral key and leaves `CredentialID` empty:

- `straw-oss/cmd/egress/main.go:268-277`

The signing payload does not include most authorization-relevant capabilities:

- `straw-protos-go/straw/v1/registration_sign.go:38-71`

Required decision before v1:

- Enforce provisioned worker signatures, freshness, replay storage, and complete capability signing; or
- Declare NATS principal authentication authoritative, deprecate application signing, and correct all documentation.

The detailed security impact is recorded in [`straw-security-reliability-findings.md`](straw-security-reliability-findings.md).

### API-P0-02: Python Worker Runtime Is Not Production-Capable

The module documentation says `Runtime.run` heartbeats and serves until stopped:

- `straw-sdk-python/straw/egress/runtime.py:206-211`

No `run` method exists:

- `straw-sdk-python/straw/egress/runtime.py:213-275`

The NATS client omits reconnect, cluster discovery, authentication, TLS, and NKey support:

- `straw-sdk-python/straw/egress/natsclient.py:1-11`
- `straw-sdk-python/straw/egress/natsclient.py:66-83`

Production requires authenticated NATS:

- `straw-oss/deploy/production/README.md:3-9`
- `straw-oss/docs/public/configuration.md:375-384`

Additional correctness problems:

- `flush(timeout)` can block indefinitely after the socket timeout is reset: `straw-sdk-python/straw/egress/natsclient.py:69-72`, `:110-133`.
- Messages received during flush are discarded: `straw-sdk-python/straw/egress/natsclient.py:129-138`.
- Assignment deadlines are copied but not enforced: `straw-sdk-python/straw/egress/runtime.py:365-417`.
- Cancellation is observed only during body or credit reads: `straw-sdk-python/straw/egress/runtime.py:375-386`, `:491-520`.
- Arbitrary `max_concurrency` is advertised despite a single-request implementation: `straw-sdk-python/straw/egress/protocol.py:98-108`, `straw-sdk-python/straw/egress/runtime.py:281-351`.
- Assignment replies and streams omit the negotiated protocol minor: `straw-sdk-python/straw/egress/runtime.py:353-364`, `:453-465`.

Required action:

- Label the Python worker SDK experimental.
- Remove it from stable compatibility promises.
- Replace or harden the NATS implementation.
- Add managed run, reconnect, heartbeat, deadline, cancellation, drain, and concurrency semantics.
- Validate it against real authenticated NATS and real Control.

## P1 Findings

### API-P1-01: No Machine-Readable REST Source of Truth

There is no OpenAPI or Swagger artifact. The REST contract is independently represented by Markdown, server structs, Go structs, and Python dataclasses.

Concrete drift already exists around receipts.

The server exposes receipt cancellation:

- `straw-oss/internal/control/receipt_handler.go:32-41`

Neither SDK exposes it:

- `straw-sdk-go/client.go:72-168`
- `straw-sdk-python/straw/client.py:249-270`

The server returns parts, timestamps, expiry, assignment state, and failure details:

- `straw-oss/internal/receipt/service.go:62-84`
- `straw-oss/docs/public/api/receipts.md:18-21`

SDK models discard many of these fields:

- `straw-sdk-go/types.go:75-86`
- `straw-sdk-python/straw/client.py:137-155`

Python receipt upload and download are fully buffered:

- `straw-sdk-python/straw/client.py:256-270`

Additional incompletely supported protocol concepts:

- `DirectStreamRef` exists, while the standard Go resolver handles only S3: `straw-protos/straw/v1/straw.proto:301-320`, `straw-sdk-go/egress/bodyref.go:48-86`.
- `DESTINATION_RESOLUTION_MODE_EXECUTOR_DELEGATED` exists without a documented stable runtime path: `straw-protos/straw/v1/straw.proto:100-107`.

Recommended correction:

- Publish OpenAPI 3.1 as the normative REST source.
- Generate or drift-check SDK models, documentation tables, examples, and server routes.
- Complete receipt cancellation and fields in both SDKs.
- Mark unimplemented protocol concepts experimental or reserved.

### API-P1-02: Error Behavior Is Fragmented

The request endpoint has a rich structured error contract:

- `straw-oss/docs/public/api/requests.md:167-222`

Receipt endpoints use a different minimal shape:

- `straw-oss/docs/public/api/receipts.md:23-30`
- `straw-oss/internal/control/receipt_handler.go:238-256`

Both SDKs parse receipt failures into request-oriented error models, producing empty category, retryability, and request-ID values.

Malformed-error handling also differs:

- Go ignores JSON decode errors and returns an empty `APIError`: `straw-sdk-go/client.go:197-209`.
- Python request handling can raise `JSONDecodeError` instead of `APIError`: `straw-sdk-python/straw/client.py:241-247`.
- Python's receipt helper has a separate fallback path: `straw-sdk-python/straw/client.py:280-289`.

Worker registration behavior differs:

- Python surfaces `ack.error`: `straw-sdk-python/straw/egress/runtime.py:237-270`.
- Go discards the server reason and wraps a generic sentinel: `straw-sdk-go/egress/runtime.go:89-103`, `:131-140`.

Protobuf defines `ERROR_CODE_CONFLICT`, but the REST registry has no corresponding stable string entry:

- `straw-protos/straw/v1/straw.proto:7-17`
- `straw-oss/internal/control/errors.go:51-79`

Recommended correction:

- Use one stable error envelope for requests, receipts, and administration where practical.
- Guarantee SDK `APIError` behavior for every non-2xx response, including malformed bodies.
- Preserve HTTP status and bounded raw error text.
- Return stable worker registration and heartbeat rejection codes.
- Export typed code and timeout constants.

### API-P1-03: Timeout and Cancellation Semantics Are Inconsistent

Positive baseline:

- Go calls accept contexts: `straw-sdk-go/client.go:55-69`.
- Documentation recommends deadlines: `straw-oss/docs/public/sdk.md:56-58`.

Gaps:

- Python has one constructor-level `urlopen` timeout and no per-call cancellation or async client: `straw-sdk-python/straw/client.py:225-247`.
- The distinction between server `timeout_ms` and client transport timeout is not encoded clearly.
- Go worker NATS requests are not context-aware after entering a fixed five-second `Request`: `straw-sdk-go/egress/runtime.go:29-35`, `:293-310`.
- Go cancellation waits without bound for a non-cooperative executor: `straw-sdk-go/egress/assignment.go:677-705`.
- Publishing failures, including terminal-frame loss, are swallowed: `straw-sdk-go/egress/assignment.go:803-824`.
- Deadlines are duplicated in `Envelope`, `AssignRequest`, and `RequestStart` without normative precedence comments: `straw-protos/straw/v1/straw.proto:109-117`, `:196-211`, `:330-347`.
- Go uses the envelope deadline, while Python effectively enforces none.

Recommended correction:

- Define authoritative total, connect, header, idle, upload, and download semantics.
- Add a Python async client with task cancellation and per-call timeouts.
- Make worker NATS operations context-aware.
- Add bounded cancellation grace for non-cooperative executors.
- Treat terminal publication failure as a session/readiness problem.
- Require exactly one terminal outcome.

### API-P1-04: Go Snapshot Acknowledgement Is Weaker Than the Documented Contract

Custom-worker documentation says a worker validates the complete runtime snapshot before acknowledging it:

- `straw-oss/docs/public/egress_worker.md:139-144`

The Go SDK decodes only `config_version` and worker settings, ignores JSON errors and unknown content, publishes `status: applied`, and swallows publication errors:

- `straw-sdk-go/egress/runtime.go:48-55`
- `straw-sdk-go/egress/runtime.go:210-236`

Recommended correction:

- Either define acknowledgement as worker-lifecycle-subset acknowledgement; or
- Expose and validate the complete snapshot contract before reporting applied.
- Reject stale versions.
- Surface acknowledgement publication failures.

### API-P1-05: Protobuf Evolution Policy Is Not Fully Enforceable

The proto has no field or message comments:

- `straw-protos/straw/v1/straw.proto:1-373`

Important concepts remain stringly typed, including ingress modes, injection operations, capture decisions, fingerprint instructions, and several status fields:

- `straw-protos/straw/v1/straw.proto:131-141`
- `straw-protos/straw/v1/straw.proto:151-169`
- `straw-protos/straw/v1/straw.proto:279-283`
- `straw-protos/straw/v1/straw.proto:330-347`

The compatibility document references unknown-field and enum behavior without defining all normative handling:

- `straw-protos/COMPATIBILITY.md:3-9`

There is conflicting policy language:

- `straw.v1` may evolve incompatibly between `v0.x` tags: `straw-protos/straw/v1/README.md:3-5`.
- Breaking wire changes require a new versioned contract: `straw-protos/COMPATIBILITY.md:6-9`.

Buf breaking policy exists but CI does not invoke it against a previous release:

- `straw-protos/buf.yaml:13-15`
- `straw-protos/Makefile:1-6`

Unknown fields are tested, but Go validation rejects unknown enum values:

- `straw-protos-go/straw/v1/fixture_test.go:85-101`
- `straw-protos-go/straw/v1/validate.go:262-315`

Fail-closed decisions can be correct, but decoder preservation and business acceptance must be documented separately.

Recommended correction:

- Add comments defining units, authority, limits, and compatibility behavior.
- Freeze field numbers before v1.
- Run `buf breaking` against the last stable baseline.
- Define unknown field and enum round-trip versus acceptance behavior.
- Move breaking wire changes to a new package or major contract.

## P2 Findings

### API-P2-01: Fixture Propagation and Provenance Are Incomplete

Binding workflows generate protobuf output but do not copy canonical conformance fixtures. Their staged file lists exclude fixture updates:

- `straw-protos-go/.github/workflows/generate-bindings.yml:49-58`, `:65-70`
- `straw-protos-python/.github/workflows/generate-bindings.yml:49-59`, `:66-71`

Binding tests can therefore pass against stale local fixture copies.

Both provenance files leave `generated_repository_commit` as `pending`:

- `straw-protos-go/PROVENANCE.json:1-11`
- `straw-protos-python/PROVENANCE.json:1-14`

Canonical source checks validate fixture JSON syntax rather than complete semantics:

- `straw-protos/Makefile:3-6`

Recommended correction:

- Propagate fixture changes with generated bindings.
- Compare fixture hashes to canonical source.
- Run semantic fixture validation in the canonical repository.
- Fill immutable generated-repository provenance during release.

### API-P2-02: Python Package Publishing Is Not Market-Ready

Python packages are source-repository-only:

- `straw-sdk-python/README.md:10-11`
- `straw-protos-python/README.md:10-11`

The Python SDK depends on a Git URL:

- `straw-sdk-python/pyproject.toml:1-9`

The binding release workflow explicitly publishes no external artifact:

- `straw-protos-python/.github/workflows/release.yml:50-55`

Consequences:

- Installation requires Git and GitHub availability.
- Standard wheel caching and hash-locked resolution are harder.
- Registry vulnerability metadata and download visibility are unavailable.
- Yanking and patch-release workflows are unclear.

Both Python packages claim Python 3.9 or newer but test only Python 3.13:

- `straw-sdk-python/pyproject.toml:7-8`
- `straw-sdk-python/.github/workflows/ci.yml:15-24`
- `straw-protos-python/pyproject.toml:7-8`
- `straw-protos-python/.github/workflows/ci.yml:18-35`

Recommended correction:

- Publish signed wheels and source distributions to PyPI.
- Remove Git dependencies from normal installation.
- Test every declared Python minor.
- Add artifact provenance, checksums, and a yanking policy.
- Test installation from an empty environment using release artifacts.

### API-P2-03: SemVer and Release Metadata Have Drifted

Compatibility documentation and dependencies treat protocol/bindings `v0.4.0`, Go SDK `v0.4.0`, and Python SDK `v0.2.1` as released:

- `straw-oss/docs/public/compatibility.md:8-15`

Changelogs still mark those versions proposed or unreleased:

- `straw-sdk-go/CHANGELOG.md:3-9`
- `straw-sdk-python/CHANGELOG.md:3-10`
- `straw-protos/CHANGELOG.md:3-14`

Recommended correction:

- Match every immutable tag with an immutable changelog heading.
- Define separate compatibility promises for REST, worker protocol, SDK source APIs, and configuration.
- Automate release metadata consistency checks.

### API-P2-04: Worker Authentication Onboarding Is Incomplete

REST onboarding is clear:

- `straw-oss/docs/public/api/requests.md:5-23`
- `straw-oss/docs/public/sdk.md:25-35`
- `straw-oss/docs/public/sdk.md:101-117`
- `straw-oss/deploy/production/README.md:20`

Custom-worker onboarding is primarily an architecture checklist:

- `straw-oss/docs/public/egress_worker.md:118-163`

Missing onboarding details:

- Creating and rotating worker credentials.
- Mapping `credential_id` to a public key.
- Storing worker private keys.
- NATS TLS and credential setup in Go.
- Python NATS authentication.
- Least-privilege subject policies.
- Registration rejection troubleshooting.

The Go example uses `context.Background`, an empty token, and plain localhost rather than production-safe authentication and deadlines:

- `straw-sdk-go/examples/client/main.go:11-18`

Recommended correction:

- Resolve the worker identity model first.
- Add a complete credential provisioning and rotation guide.
- Provide least-privilege NATS examples.
- Add production-safe Go and Python client examples.

## P3 Findings

### API-P3-01: SDK Ergonomics and Parity Need Refinement

Both SDKs expose many protocol concepts as arbitrary strings:

- `straw-sdk-go/types.go:8-35`
- `straw-sdk-python/straw/client.py:30-87`

Missing convenience surfaces include:

- Header constructors from bytes and text.
- Request-body base64 helpers.
- Response-body decoding helpers.
- Typed body modes, directions, receipt states, timeout types, and error-code constants.
- `APIError` predicates by stable code.
- Complete receipt models and cancellation.
- Bounded streaming Python receipt I/O.
- SDK user-agent and version metadata.

The Go replayability compatibility workaround is documented in the SDK repository but not clearly in the main public guide:

- `straw-sdk-go/README.md:19-21`
- `straw-oss/docs/public/sdk.md:48-54`

Recommended correction:

- Add typed constants without hiding wire values.
- Add safe encoding and decoding helpers.
- Align Go and Python feature parity.
- Generate a TypeScript REST SDK after OpenAPI stabilizes.

## Missing Integration and End-to-End Tests

### TEST-01: Worker Credential Enforcement

Required scenarios:

- Unknown credential rejected.
- Invalid signature rejected.
- Expired issuance rejected.
- Replayed nonce rejected.
- Modified pool or capability claim rejected.
- Worker ID reused by another credential rejected.

Current tests prove local signature generation and verification only:

- `straw-protos-go/straw/v1/registration_sign_test.go:17-67`
- `straw-protos-python/tests/test_conformance_fixtures.py:17-32`

### TEST-02: Python Worker Against Real Control and Authenticated NATS

Current Python worker tests use handwritten fake NATS servers:

- `straw-sdk-python/tests/test_egress_runtime.py:21-46`
- `straw-sdk-python/tests/test_egress_natsclient.py:13-33`

Required scenario:

- Start authenticated NATS and real Control.
- Register a released Python worker package.
- Maintain heartbeats.
- Execute a request.
- Handle cancellation.
- Restart NATS and reconnect.
- Drain gracefully.

### TEST-03: Go Custom Worker Against Real Control

Current Go conformance tests emulate Control through a fake broker:

- `straw-sdk-go/egress/conformance_test.go:161-207`
- `straw-sdk-go/egress/conformance_wire_test.go:1-8`

Add a public-SDK-only worker test against real Control registration, validation, assignment, streaming, cancellation, and drain behavior.

### TEST-04: Complete Receipt Lifecycle Through Both SDKs

Current receipt smoke coverage uses curl:

- `straw-oss/deploy/local/scripts/profile-smoke.sh:44-57`

Required scenarios:

- Multipart upload.
- Out-of-order part replacement.
- Completion.
- Request body from receipt.
- Response body to receipt.
- Streaming download.
- Cancellation.
- Expiry.
- Checksum rejection.
- Structured SDK error mapping.

### TEST-05: Authenticated and TLS REST Clients

Current live examples use unauthenticated local HTTP:

- `straw-oss/examples/live-smoke.sh:17-23`

Add Go and Python tests through the production TLS terminator with valid, missing, expired, and invalid bearer tokens.

### TEST-06: Full-Stack Deadline and Cancellation

Required scenarios:

- Go context cancellation during upload and download.
- Python asynchronous task cancellation.
- Total deadline during executor execution.
- Non-cooperative executor.
- Terminal-frame publication failure.
- Client disconnect mapping.
- Exactly one terminal outcome.

Current Go cancellation tests are package-local and use cooperative executors:

- `straw-sdk-go/egress/assignment_test.go:311-360`

### TEST-07: Real NATS Failure and Reconnect

Required scenarios:

- Authenticated credentials.
- TLS.
- Server PING behavior.
- Reconnect and cluster failover.
- Control failover.
- Worker session replacement.
- Messages arriving between subscription and PONG.
- Slow consumer behavior.
- Maximum payload behavior.

### TEST-08: Runtime Version Interoperability

Decoder compatibility is tested, but complete runtime interoperability is not. Add:

- New Control with old Go worker.
- New Control with old Python worker where supported.
- New worker with old Control rejection.
- Mixed Control replicas during rollout.
- Minor negotiation assertions.
- Exact reply-envelope protocol-minor assertions.

### TEST-09: Published-Package Installation Matrix

Build and install actual wheel and source artifacts on every supported Python minor. For Go, run `go get` through the public module proxy from an empty module.

Current compatibility jobs test repository tags rather than complete registry installation:

- `straw-oss/.github/workflows/compatibility.yml:33-62`

## Recommended Stable v1 Public Contract

### REST Source of Truth

Publish OpenAPI 3.1 covering:

- `POST /api/v1/requests`.
- Every receipt route, including cancellation.
- Authentication schemes.
- Request and response models.
- Enums, units, limits, and constraints.
- Unified errors.

Use generated or golden drift checks against server routes, SDK models, examples, and documentation.

### Unified Error Model

Recommended shape:

```json
{
  "category": "client|routing|transport|egress|streaming|control",
  "code": "stable_machine_code",
  "message": "human-readable",
  "retryable": false,
  "request_id": "req_...",
  "retry_after_ms": 0,
  "timeout_type": "total_deadline_timeout",
  "upstream_status": 407,
  "details": {
    "fact": "bounded_documented_value"
  }
}
```

Contract requirements:

- Receipt endpoints use the same shape.
- SDKs always produce `APIError` for non-2xx responses.
- HTTP status and bounded raw body remain inspectable.
- Stable code and timeout constants are exported.
- Worker registration and heartbeat acknowledgements return stable codes.

### Timeout Model

Define:

- `Request.timeout_ms` as total server execution deadline.
- SDK transport timeout as the client-side ceiling.
- Worker envelope deadline as the authoritative absolute assignment deadline.
- Frame idle timeout as inactivity rather than total duration.
- Connect, response-header, upload, and download stage timeouts.

Runtime requirements:

- Go calls remain context-first.
- Python gains per-call timeouts and an asynchronous client.
- Workers read cancellation concurrently with execution.
- Non-cooperative executors have a bounded shutdown grace period.
- Terminal publication failures affect session state.
- Exactly one terminal frame is permitted.

### Worker Identity Model

If application signatures are retained:

1. NATS TLS credentials authenticate the connection.
2. `credential_id` identifies an enrolled Ed25519 key.
3. A versioned signature covers every admission-relevant field.
4. Control validates freshness and atomic nonce replay state.
5. Worker ID is bound to the credential.
6. Rejections use stable reason codes.

Because the current signature payload is incomplete, introduce an additive versioned signature field or negotiated minor rather than silently changing existing semantics.

### SDK v1 Scope

Minimum stable REST SDK surface:

- Request submission.
- Complete receipt create, get, cancel, upload, complete, and download lifecycle.
- Complete receipt fields and parts.
- Streaming upload and download.
- Encoding and decoding helpers.
- Typed modes, directions, states, errors, and timeout types.
- Explicit transport configuration.
- No automatic retry by default.
- Optional retry helper requiring retryable response, replay safety, bounded backoff, and idempotency.
- User-agent and package-version metadata.
- Redacted diagnostics.

Python should provide synchronous and asynchronous clients. Go should use `context.Context`, `io.Reader`, and `io.ReadCloser` for streaming.

### Worker SDK Stability Scope

Recommended v1 labels:

| Surface | Stability promise |
|---|---|
| Go REST SDK | Stable after OpenAPI and error alignment |
| Python REST SDK | Stable after parity and PyPI publishing |
| Go worker SDK | Advanced beta until identity and lifecycle fixes land |
| Python worker SDK | Experimental |
| Direct stream references | Experimental or reserved |
| Executor-delegated resolution | Experimental or reserved |

### Compatibility Promise

Recommended policy:

- Patch releases contain compatible bug and security fixes.
- Minor releases may add optional REST fields, routes, protobuf fields, enum values, and SDK methods.
- Major releases cover removals, changed defaults, renamed semantics, or incompatible validation.
- Unknown JSON response fields are ignored.
- Unknown request fields remain rejected.
- Unknown protobuf fields are preserved.
- Unknown enum values decode and round-trip; decision points may reject them with a stable unsupported error.
- Deprecations remain for at least one documented minor and time window.
- Every release publishes a tested runtime, SDK, and binding matrix.

## v1 API and SDK Release Blockers

1. Resolve worker authentication semantics.
2. Publish canonical OpenAPI.
3. Unify receipt errors and complete receipt SDK APIs.
4. Mark Python worker experimental or make it production-complete.
5. Correct Python NATS flush and message-loss behavior.
6. Add real Control/NATS custom-worker end-to-end tests.
7. Add full-stack cancellation and deadline tests.
8. Run Buf breaking checks against the stable baseline.
9. Publish Python registry artifacts.
10. Reconcile tags, changelogs, provenance, and support matrices.
