# Compatibility and versioning

Straw is pre-1.0. During pre-1.0 development, only currently approved matching tags are supported. Older `v0.x` tags
are best-effort and may be incompatible. Patch releases preserve documented behavior. Minor releases may change
protocol or configuration incompatibly when release notes identify the change, migration, and rollback path.

## Supported matrix

| Component | Supported version | Compatibility rule |
| --- | --- | --- |
| Straw Control/Egress/CLI | same release | Protocol-minor-2 rollout is Control first, then Egress and CLI; follow release-specific ordering |
| worker protocol and Go binding | `v0.6.0` | Exact tag in `go.mod`; `v0.6.0` carries the pre-1.0 wire changes (enum renames, `RetryInfo`, runtime-config lifecycle messages, removed unused types) — source-breaking for workers built against ≤ `v0.5.x`; protocol minor 2 is unchanged |
| Go SDK | `v0.5.0` | Exact public tag in `go.mod`; official workers advertise protocol minor 2 |
| Python SDK and binding | `v0.2.1` / `v0.4.0` | Exact immutable public Git tags in `uv.lock`; the SDK's supported surface is REST, and worker code in `v0.2.1` is unsupported and removed from current source |
| container images | release tag or digest | Never depend on a moving tag for production rollback |

As of this commit, the released Go SDK `v0.5.0` pins `bindings/go` `v0.5.0` in its `go.mod`. `bindings/go` `v0.5.1`
is the canonical line carrying the pre-1.0 wire changes; main's `sdks/go` now pins it, and that bump ships with the next Go SDK release.

## Wire protocol

The supported wire contract defines backward and forward compatibility, unknown-field and unknown-enum behavior,
compatible additions, reservations for removals, namespace-versioning rules, and the supported SDK and runtime matrix.
`straw.v1` allows compatible additions. Breaking wire changes require a new explicitly versioned contract. Proto3
enum fields are open on the wire, so decoders preserve unknown numeric values when they round-trip a message. An
executable boundary that must act on an enum value rejects values it does not define. Wire decoding alone does not
mean that the executable can honor the value; validation accepts only values in the generated enum definitions.

Sealed-minor-2 contract: `Envelope.attempt` (uint32 attempt field 7) is always exactly 1 — Control rejects any envelope whose attempt is not 1 (`control/dispatch.go`, `protocol_convert.go`), both reply paths in `worker_nats.go` and `assignment.go` copy the attempt through, and the fixture pins `attempt: 1`.

The worker runtime-config lifecycle channel (`straw.v1.config.snapshot` and `straw.v1.config.ack`) carries
`RuntimeConfigSnapshot` and `RuntimeConfigAck` as protojson over NATS, outside the binary Envelope contract that
covers all other worker traffic. Control publishes snapshots with default protojson field names while workers
acknowledge with proto field names; each side's exact published form is pinned by the `runtime_config.json`
conformance fixture and consumed by tests in both Control and the Go egress SDK. The acknowledgement status is a
closed vocabulary — only `applied` (exported as `egress.RuntimeConfigStatusApplied`) marks a worker applied;
Control ignores any other value and derives its REST rollout state from it.

Protocol changes in `proto/` affect every binding, SDK, and runtime. Change the schema, conformance fixtures, and
`CHANGELOG.md` together, then regenerate the bindings in the same commit. Do not edit generated bindings by hand.

## REST and runtime contracts

REST paths and stable error codes are additive within a minor line. JSON clients must ignore unknown fields. Removing
or changing a field, route, error meaning, configuration default, metric, or CLI output contract requires a minor
release, an `Unreleased` changelog entry, migration guidance, and a deprecation period where practical. Runtime
snapshots are validated as a whole and use `config_version`. Protobuf and NATS changes require negotiation fixtures
and coordinated binding tags.

Before 1.0, deprecation normally lasts one minor release. Security fixes may remove unsafe behavior immediately.
Rollback restores the previous binaries and images and, for stateful profiles, the backup taken before upgrade.

## SDK and binding compatibility

The documented dependency release order is protocol source, generated bindings (`bindings/go` `v0.6.0` and
`bindings/python` `v0.4.0`), the Go SDK (`v0.5.0`) and Python SDK (`v0.2.1`), then Straw. The repository records
public tags directly. Cutting a project's tag updates the supported matrix in the same commit. Local URL rewrites,
replace directives, and unpublished commits are not supported.

| SDK | Protocol bindings | Worker protocol | Scope |
| --- | --- | --- | --- |
| Python `v0.2.1` | `straw-protos v0.4.0` | `1.1` | Legacy worker package is unsupported; use the Go SDK for custom workers |

The Go SDK's `RoutingHints` is additive to `Request`. Its JSON members are exactly `tags`, `country`, `region`,
`ip_type`, and `sticky_session_id`. Routing hints do not change the worker protocol or generated protobuf bindings.

`Request.Replayable` is a `*bool`. Nil uses the method default, and a pointer to false remains explicit. GET, HEAD,
and OPTIONS serialize true when the pointer is nil. Other methods omit the field when nil and rely on Control's false
default. Use `BoolPtr(false)` to disable a safe-method default and `BoolPtr(true)` to opt another method in. This is a
source-breaking change for struct literals and field reads that used the former bool field. Migrate those callers to
`BoolPtr(value)` and check for nil before dereferencing.

The Python SDK omits `Request.replayable` when its value is `None`. `Client.do` sends true by default for GET, HEAD,
and OPTIONS, and preserves an explicit `False`.

## SDK shared surface

The Go server consumes a bounded set of the public `sdks/go` surface. The official Control/Egress worker, CLI,
and example all build on the same SDK external custom workers use — but the server tracks it at `main` via
`go.work` (unpinned), while tagged external workers track a published `sdks/go` tag. This section is the record
of which symbols that is today.

Symbols consumed by non-test server files (as of this commit):

- Subject builders: `AssignmentSubject`, `StreamSubject`, `RegistrationSubject`, `HeartbeatSubject`,
  `ValidateSubjectToken`
- Envelope codec: `MarshalEnvelope`, `UnmarshalEnvelope`
- Stream mechanics: `StreamValidator`, `FrameOutcome` (incl. `FrameAccepted`, `FrameDuplicate`,
  `FrameAfterTerminal`), `Direction{ControlToExecutor, ExecutorToControl}`
- Worker + seams: `Worker` (type alias of the SDK's assignment runtime), `NewWorker`, `WorkerOptions`,
  `Identity`, `Capabilities`, `HTTPBodyRefResolver`, `TunnelTarget`, `AssignmentServer`, `Run`
- Runtime config lifecycle: `RuntimeConfigStatusApplied`
- Ingress REST vocabulary: `IngressModeREST`, `IngressModeFromREST` (the single-source projection of the protocol's `IngressMode` enum)
- Config validation: `ValidateServers`, `ValidateMaxPayload`
- Root `straw` REST client (CLI + example): `NewClient`, `Request`, `RoutingHints`, `Header`, `RequestBody`,
  `ParseBodyMode`, `BodyMode` (incl. `BodyModeReceipt`, `BodyModeInlineBase`), `APIError`

Stability rule: this is an internal surface, not a promise. It is free to move at minor releases; the published
`sdks/go` tag is the only contract external workers pin. A symbol moves when its name or signature changes — keep
`main`'s worker and external workers on the same symbol set by re-cutting the tag on any rename, and treat new
symbols as additive. Do not treat this list as a stability guarantee beyond the pinned tag; a renamed symbol is a
breaking change for tagged consumers even though it lands cleanly in the workspace.

## Runtime compatibility and rollout

New Control accepts minor-0 and minor-1 workers for direct pools, including published minor-1 runtimes that omitted
`protocol_minor` from assignment replies and response envelopes. Minor 2 requires an exact envelope minor and an exact
`upstream_proxy_id` claim for proxy pools. Old Control rejects minor-2 workers and can strip new shared-state fields.

For proxy pools, deploy new Control first while all pools remain direct. Remove every old Control and let shared worker
rows expire. Then deploy minor-2 workers and create fresh proxy pools. Upgrade the CLI and application SDKs afterward.
Existing worker JSON without `upstream_proxies`, pool JSON without `upstream_proxy`, and direct requests retain
direct-local behavior.

## Fingerprint profiles

The built-in fingerprint contract revision is `tls-client-v1.15.1-http1-http2`. Straw adapts 76 profile definitions
from `tls-client` v1.15.1, but does not depend on `tls-client` or `fhttp` at runtime. The contract covers the TLS
ClientHello and the profile's HTTP/2 settings order, connection flow window, pseudo-header order, stream priority, and
priority frames. HTTP/3 fields are ignored.

Names are exact and case-sensitive:

```text
brave_146 brave_146_PSK
chrome_103 chrome_104 chrome_105 chrome_106 chrome_107 chrome_108 chrome_109 chrome_110 chrome_111 chrome_112
chrome_116_PSK chrome_116_PSK_PQ chrome_117 chrome_120 chrome_124 chrome_130_PSK chrome_131 chrome_131_PSK
chrome_133 chrome_133_PSK chrome_144 chrome_144_PSK chrome_146 chrome_146_PSK
cloudscraper confirmed_android confirmed_ios
firefox_102 firefox_104 firefox_105 firefox_106 firefox_108 firefox_110 firefox_117 firefox_120 firefox_123
firefox_132 firefox_133 firefox_135 firefox_146_PSK firefox_147 firefox_147_PSK firefox_148
mesh_android mesh_android_2 mesh_ios mesh_ios_2
mms_ios mms_ios_2 mms_ios_3
nike_android_mobile nike_ios_mobile
okhttp4_android_7 okhttp4_android_8 okhttp4_android_9 okhttp4_android_10 okhttp4_android_11 okhttp4_android_12
okhttp4_android_13
opera_89 opera_90 opera_91
safari_15_6_1 safari_16_0 safari_ios_15_5 safari_ios_15_6 safari_ios_16_0 safari_ios_17_0 safari_ios_18_0
safari_ios_18_5 safari_ios_26_0 safari_ipad_15_6
zalando_android_mobile zalando_ios_mobile
```

Profiles ending in `_PSK`, including `_PSK_PQ`, use an isolated bounded TLS session cache per profile and executor. The
first connection omits an empty pre-shared-key extension. A later connection may offer PSK only after the destination
has supplied a valid session ticket. This prevents cross-profile session leakage while preserving resumption behavior.
The catalogue does not provide browser headers, cookies, JavaScript execution, or browser state.

The adapted source provenance and upstream BSD-4-Clause text are in
[`server/THIRD_PARTY_NOTICES.md`](server/THIRD_PARTY_NOTICES.md).

## Repository workspaces and toolchains

| Area | Paths | Workspace or toolchain |
| --- | --- | --- |
| Go projects | `server/`, `bindings/go/`, `sdks/go/` | One Go workspace in `go.work` |
| Python projects | `bindings/python/`, `sdks/python/` | One uv workspace and lockfile in the repository root |
| Repository toolchain | Go, Python, uv, Buf, protoc, golangci-lint | Versions are listed in `.tool-versions` and `.python-version` |

The Go workspace uses local sources for the server, Go bindings, and Go SDK. The Python workspace includes the Python
bindings and Python SDK. Pin an in-repository dependency only to a released tag.
