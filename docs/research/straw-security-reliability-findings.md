# Straw Security, Reliability, and Operations Findings

Assessment date: 2026-07-28

## Executive Assessment

Straw has a strong pre-1.0 engineering foundation. Its documentation, bounded protocol handling, intended SSRF protections, hardened containers, CI, supply-chain controls, and operational exercises are better than those of many projects at a similar stage.

It is not yet production-hardened for compromised or custom workers, shared NATS credentials, large receipt workloads, or strict HA readiness. The most important blockers are runtime-configuration authorization, worker identity verification, exact destination-policy enforcement, false readiness, routing imbalance, and large-body memory use.

No tests were executed for this assessment. Findings are based on static source and configuration review.

## Severity Context

The NATS-related critical findings assume a worker or another party can publish on subjects it does not need. Straw declares one deployment as one trust boundary, but the production example gives Control and Egress the same unrestricted NATS credentials:

- `straw-oss/deploy/production/compose.yml:4-14`
- `straw-oss/deploy/production/compose.yml:26-29`
- `straw-oss/deploy/production/compose.yml:53-55`

With separate least-privilege NATS accounts and fully trusted workers, their practical severity is reduced. The current deployment example and public signed-message claims make the stronger severity appropriate.

## Critical Findings

### SEC-01: NATS Snapshot Messages Bypass Durable Admin Authorization

Any publisher able to publish to `straw.v1.config.snapshot` can submit a valid snapshot with a higher `config_version`. Control validates and activates the message without first proving that it is the authoritative durable JetStream record:

- `straw-oss/internal/control/admin.go:268-287`
- `straw-oss/internal/control/admin.go:356-371`

The republisher restores durable state only when the durable version is greater than the active version:

- `straw-oss/internal/control/admin.go:313-335`

A maliciously large version can therefore remain active or split Control replicas. The injected snapshot can modify destination policy, routes, pools, header injection, and worker lifecycle without the Admin API token, compare-and-swap checks, or audit path.

Recommended correction:

- Publish only a revision or version notification over NATS.
- On receipt, load the authoritative snapshot from JetStream KV.
- Verify the store revision before activation.
- Give Control and workers separate NATS principals.
- Prevent workers from publishing the snapshot subject.
- Add tests proving direct snapshot publication cannot change active configuration.

### SEC-02: Worker Registration Signatures and Identities Are Not Verified

Control accepts registrations without checking `credential_id`, `signed_token`, nonce freshness, issuance time, replay, or an enrolled public key:

- `straw-oss/internal/control/worker_nats.go:56-92`
- `straw-oss/internal/control/worker_registry.go:158-215`

The official worker generates a new ephemeral key at each startup and supplies no credential binding:

- `straw-oss/cmd/egress/main.go:268-277`

The existing signature payload omits authorization-relevant fields such as pools, tags, countries, regions, IP types, ingress modes, and concurrency:

- `straw-protos-go/straw/v1/registration_sign.go:36-71`
- `straw-protos/straw/v1/straw.proto:144-169`

The signing helper refers to a Redis nonce store and `internal/control/worker_nonce.go`, but no corresponding implementation exists:

- `straw-protos-go/straw/v1/registration_sign.go:16-25`

This conflicts with the public threat-model claim that protocol messages are signed and validated:

- `straw-oss/docs/public/threat-model.md:22-28`

Recommended correction:

- Decide whether NATS identity or application signatures are authoritative.
- If signatures remain, provision persistent worker keys and credential IDs.
- Sign every admission-relevant registration field using a versioned scheme.
- Verify timestamps with bounded skew.
- Store nonces atomically to reject replay.
- Bind worker IDs to credentials.
- Return stable rejection codes.
- If NATS is authoritative, deprecate signing fields and remove inaccurate claims.

### SEC-03: Narrow CIDR Overrides Can Broaden Private-Network Access

Control converts an allowed private, loopback, link-local, multicast, or metadata prefix into broad category-level permission booleans:

- `straw-oss/internal/control/destination_policy.go:182-190`

Egress then uses those booleans to exempt the complete address category:

- `straw-oss/internal/egress/execution_error.go:237-258`

For example, allowing one RFC1918 `/32` can permit unrelated RFC1918 destinations. This contradicts the documented exact CIDR matching model:

- `straw-oss/docs/public/architecture.md:117-123`

Recommended correction:

- Preserve exact allowed prefixes in the compiled policy.
- Apply category booleans only for explicit category-wide rules.
- Test `/32`, narrow subnet, overlapping deny, metadata, loopback, IPv4, and IPv6 cases.
- Treat this as a release blocker because Straw presents destination policy as a security boundary.

## High Findings

### SEC-04: CNAME Enforcement Fails Open

If `LookupCNAME` fails, Egress silently accepts the destination and continues:

- `straw-oss/internal/egress/execution_error.go:193-212`

The default resolver also:

- Parses `/etc/resolv.conf` manually.
- Appends `8.8.8.8` and `1.1.1.1`.
- Uses fixed-size UDP requests.
- Follows only the first returned CNAME.
- Tolerates later lookup failures.

Evidence:

- `straw-oss/internal/egress/resolver.go:179-228`

This is weaker than the documented claim that the CNAME chain is checked before dialing:

- `straw-oss/docs/public/security.md:40-41`
- `straw-oss/docs/public/threat-model.md:18-21`

It can also leak direct-mode DNS queries to public resolvers.

Recommended correction:

- Fail closed when CNAME enforcement is required and resolution cannot be completed.
- Use a robust resolver implementation with response-ID checks, TCP fallback, truncation handling, bounded recursion, and explicit resolver configuration.
- Do not append public resolvers implicitly.
- Document resolution privacy and failure semantics.

### SEC-05: `metadata_ip` Rules Compile from the Wrong Field

Snapshot normalization stores metadata addresses in `NormalizedIP`:

- `straw-oss/internal/config/snapshot_validate.go:480-493`

Destination-policy compilation handles `metadata_ip` like a CIDR and reads `NormalizedCIDR`:

- `straw-oss/internal/control/destination_policy.go:46-58`
- `straw-oss/internal/control/destination_policy.go:309-328`

Explicit metadata deny rows compile to nothing, although built-in metadata denial still protects known addresses. Documented metadata `allow_override` behavior does not work as intended.

Recommended correction:

- Compile metadata IP rules from the normalized IP field.
- Add table tests for all built-in and configured metadata addresses.
- Include allow and deny precedence tests.

### REL-01: Go Workers Can Remain Ready After Serving or Heartbeat Failure

`worker.Serve` runs in a goroutine, but its completion or error is not selected by the session loop:

- `straw-sdk-go/egress/runtime.go:239-251`

Heartbeat errors other than explicit session rejection are ignored:

- `straw-sdk-go/egress/runtime.go:254-283`

Readiness is set after registration and does not reflect assignment-server health or ordinary heartbeat failures:

- `straw-sdk-go/egress/runtime.go:143-175`
- `straw-oss/cmd/egress/health.go:23-40`

Impact:

- A healthy-looking worker can be unable to receive assignments.
- Routing failures are detected later at request time.
- Orchestrators cannot remove unusable workers promptly.

Recommended correction:

- Propagate assignment-server exit into the runtime state machine.
- Mark readiness false on sustained heartbeat failure.
- Reconnect and re-register with bounded exponential backoff.
- Include last successful heartbeat and assignment subscription state in diagnostics.

### REL-02: Control Readiness Omits Mandatory NATS State

Control readiness checks process state and optional Redis but not mandatory NATS connectivity or subscriptions:

- `straw-oss/cmd/control/health.go:23-44`
- `straw-oss/cmd/control/runtime.go:87-112`

After NATS disconnects or reconnect attempts are exhausted, `/readyz` can continue returning 200 while requests fail.

Recommended correction:

- Include NATS connection state and required subscription health.
- Optionally require minimum usable worker capacity.
- Keep liveness separate so the process can recover without restart loops.

### REL-03: Round-Robin State Is Recreated for Every Request

The router owns an in-memory round-robin cursor:

- `straw-oss/internal/control/routing.go:121-155`
- `straw-oss/internal/control/routing.go:469-498`

The dispatcher creates a new router for every routing attempt:

- `straw-oss/internal/control/dispatch.go:413-436`

Because tied candidates are sorted by worker ID and the cursor starts at zero, equal-load bursts favor the lexicographically first worker. Heartbeat-delayed capacity state increases rejection and latency during bursts.

Recommended correction:

- Store the cursor in a long-lived dispatcher component.
- Key state by deployment and pool.
- Keep cursor state independent of immutable snapshot-specific rule objects.
- Add burst tests with equal-load workers.

### REL-04: Large Receipt Bodies Can Exhaust Worker Memory

The Go Egress SDK downloads a complete body reference into `[]byte` before execution:

- `straw-sdk-go/egress/bodyref.go:23-45`
- `straw-sdk-go/egress/bodyref.go:61-86`

The default object limit is 1 GiB:

- `straw-oss/internal/config/config.go:22-26`

The official worker defaults to four concurrent assignments:

- `straw-oss/cmd/egress/main.go:168-174`

A valid workload can therefore create several GiB of live heap before response buffering and runtime overhead.

Recommended correction:

- Stream through a bounded reader while validating checksums.
- Alternatively spool to a bounded temporary file.
- Set conservative object-size defaults.
- Document disk and memory sizing.
- Add container memory limits and overload tests.

### REL-05: Python Egress Runtime Is Not Production-Capable

The Python NATS client has no authentication, TLS, reconnect, or cluster discovery:

- `straw-sdk-python/straw/egress/natsclient.py:1-11`
- `straw-sdk-python/straw/egress/natsclient.py:66-83`

Documentation refers to a `run` method that does not exist. Heartbeats and serving must be coordinated manually, and the configured heartbeat interval is unused:

- `straw-sdk-python/straw/egress/runtime.py:31`
- `straw-sdk-python/straw/egress/runtime.py:206-275`

The decoded request omits policy-relevant execution context, and raw executor exceptions can reach Control and clients:

- `straw-sdk-python/straw/egress/runtime.py:53-62`
- `straw-sdk-python/straw/egress/runtime.py:365-386`
- `straw-sdk-python/straw/egress/runtime.py:444-450`

Recommended correction:

- Mark the Python worker runtime experimental immediately.
- Do not include it in stable production compatibility claims.
- Use a maintained authenticated NATS client.
- Add managed registration, heartbeat, reconnect, drain, cancellation, and bounded concurrency.
- Sanitize executor errors.
- Add real Control and authenticated-NATS end-to-end tests.

### REL-06: Protocol and Deployment Smoke Tests Do Not Gate Publication

A Buf breaking policy exists but is not run against a previous release:

- `straw-protos/buf.yaml:13-15`
- `straw-protos/Makefile:3-6`
- `straw-protos/.github/workflows/ci.yml:12-19`

Root images can be published independently of live profile, HA, and backup smoke tests:

- `straw-oss/.github/workflows/release.yml:75-114`
- `straw-oss/.github/workflows/profile-smoke.yml:12-52`

This does not match the documented release expectations:

- `straw-oss/docs/public/test-strategy.md:14-19`
- `straw-oss/docs/public/releases.md:20-21`

Recommended correction:

- Run `buf breaking` against the last stable protocol tag.
- Make live profile, HA, and backup/restore checks release dependencies.
- Publish images only after all required jobs pass.
- Exercise immutable release artifacts rather than only source checkouts.

## Medium Findings

### REL-07: Receipt Operations Are Globally Serialized Across Storage I/O

A process-wide mutex is held across storage network operations, including uploads:

- `straw-oss/internal/receipt/create.go:21-52`
- `straw-oss/internal/receipt/create.go:100-141`

Cleanup ignores per-object failures:

- `straw-oss/internal/receipt/cleanup.go:14-27`
- `straw-oss/internal/receipt/cleanup.go:30-68`

Recommended correction:

- Restrict locks to metadata mutation.
- Perform storage I/O outside global critical sections.
- Surface cleanup failures through metrics and logs.
- Add idempotent retry and orphan-reconciliation behavior.

### REL-08: S3 Transport Is Insufficiently Constrained

Endpoint validation accepts any absolute scheme, including HTTP:

- `straw-oss/internal/config/config.go:540-553`

The default transport lacks a response-header deadline:

- `straw-oss/internal/objectstore/s3.go:212-229`
- `straw-oss/internal/objectstore/s3.go:303-314`

A stalled storage call can block receipt operations, including while holding the global receipt mutex.

Recommended correction:

- Require HTTPS by default with an explicit development-only override.
- Configure connect, TLS, response-header, idle, and total deadlines.
- Bound retries and response sizes.

### REL-09: Sticky and Worker State Can Grow Indefinitely

Expired sticky entries are treated as missing but are not deleted, and zero-TTL routes can create entries:

- `straw-oss/internal/control/routing.go:609-627`
- `straw-oss/cmd/control/runtime.go:244-251`

Dead in-memory worker IDs are not evicted:

- `straw-oss/internal/control/worker_registry.go:121-145`
- `straw-oss/internal/control/worker_registry.go:204-206`

Recommended correction:

- Delete expired entries on read.
- Run bounded periodic cleanup.
- Do not persist zero-TTL affinity.
- Evict dead workers after a documented retention period.
- Publish state-size metrics.

### REL-10: No Process-Wide Admission Bound

Worker capacity is bounded, but authenticated request goroutines, ingress connections, and queued assignment attempts are not globally bounded.

This is an operational safeguard rather than a multi-tenant quota and is compatible with Straw's current trust model.

Recommended correction:

- Add global in-flight request and connection limits.
- Add bounded queueing or immediate overload rejection.
- Return a stable retryable overload error and optional `Retry-After`.
- Expose saturation metrics.

### REL-11: HAProxy Timeouts Conflict with Supported Request Deadlines

The production HAProxy configuration terminates inactivity at 65 seconds:

- `straw-oss/deploy/production/haproxy.tls.cfg:6-12`

Static requests can run for 120 seconds, and runtime policy allows up to 300 seconds:

- `straw-oss/internal/config/config.go:357-359`
- `straw-oss/internal/config/snapshot.go:7-8`

Recommended correction:

- Align proxy timeouts with supported server deadlines plus transport margin.
- Document streaming and tunnel timeout semantics separately.
- Add an end-to-end maximum-duration test through the production proxy.

### SEC-06: DNS Resolver Has Additional Privacy and Reliability Weaknesses

The CNAME resolver uses a fixed transaction ID, 512-byte UDP-only responses, a 500 ms timeout, no response-ID validation, and implicit public resolver fallback:

- `straw-oss/internal/egress/resolver.go:30-35`
- `straw-oss/internal/egress/resolver.go:64-99`
- `straw-oss/internal/egress/resolver.go:128-145`
- `straw-oss/internal/egress/resolver.go:179-228`

Recommended correction:

- Replace the custom DNS message path with a mature resolver library or operating-system resolver strategy.
- Validate transaction and question identity.
- Handle truncation and TCP fallback.
- Make resolver selection explicit.

### REL-12: Operational Events and Traces Are Sparse

Metrics are broad, but routine request, route, worker, and provider lifecycle events are limited. There is no OpenTelemetry tracing. The official worker always advertises software version `dev`:

- `straw-oss/cmd/egress/main.go:204-214`

Recommended correction:

- Inject release version at build time.
- Add bounded structured events for route selection, assignment, failover, worker session changes, and provider errors.
- Add trace-context propagation and optional OTLP export.
- Keep destinations and credentials redacted or cardinality-bounded.

### REL-13: Image Health Checks Ignore Custom Configuration

Image-level health commands do not pass `-config`, so non-default health and metrics ports are probed incorrectly:

- `straw-oss/deploy/docker/Dockerfile.control:15-16`
- `straw-oss/deploy/docker/Dockerfile.egress:17-18`

Compose overrides this correctly, but direct image users can receive false health results.

Recommended correction:

- Make the health command consume the same environment or config path as the process.
- Prefer orchestrator-defined probes where configuration is available.

### REL-14: Production Deployment Guide Uses the Wrong Readiness Port

Control serves readiness on the metrics port, default 9090:

- `straw-oss/cmd/control/health.go:23-44`

The deployment guide probes port 8080:

- `straw-oss/docs/public/deployment.md:133-140`

Recommended correction:

- Correct the documented command.
- Add documentation command validation to smoke tests.

### REL-15: Upstream Pool Validation Contradicts Documentation

Negative upstream connection-pool values are not rejected by static validation and are silently defaulted later:

- `straw-oss/internal/config/config.go:628-665`
- `straw-oss/internal/egress/connection_pool.go:42-57`
- `straw-oss/docs/public/configuration.md:434`

Recommended correction:

- Reject invalid negative values at configuration load.
- Avoid silently changing operator intent.
- Generate configuration constraints from one source where possible.

### API-SEC-01: Request JSON Does Not Reject Trailing Values as Documented

Documentation says trailing JSON values are rejected:

- `straw-oss/docs/public/api/requests.md:45-48`

Request validation decodes one object without checking for EOF:

- `straw-oss/internal/control/request.go:153-205`
- `straw-oss/internal/control/request.go:319-362`

Recommended correction:

- Decode the first value.
- Require EOF after permitted whitespace.
- Add tests for concatenated objects and scalar suffixes.

### OBS-01: Request Metrics Exclude Pre-Dispatch Failures

`straw_requests_total` is described as completed Control requests:

- `straw-oss/docs/public/operations.md:19-30`

Metrics start inside the dispatcher:

- `straw-oss/internal/control/dispatch.go:150-165`

Authentication, JSON validation, receipt preparation, and other handler failures occur before dispatch:

- `straw-oss/internal/control/handler.go:60-101`

`straw_egress_bytes_total{direction="out"}` is described as bytes sent upstream, but the worker counts the supplied body even if execution fails before transmission:

- `straw-oss/internal/egress/executor.go:203-215`
- `straw-oss/docs/public/operations.md:51-55`

Recommended correction:

- Instrument at the ingress boundary.
- Separate accepted, dispatched, and completed counters.
- Distinguish supplied, read, and wire-transmitted bytes.
- Preserve bounded labels.

## Lower-Priority Documentation and Release Findings

### DOC-01: Release Metadata Remains Marked Unreleased at Tagged Versions

Current tagged functionality remains under `Unreleased` or proposed headings:

- `straw-oss/CHANGELOG.md:6-25`
- `straw-sdk-go/CHANGELOG.md:1-9`
- `straw-sdk-python/CHANGELOG.md:1-10`
- `straw-protos/CHANGELOG.md:1-12`

Recommended correction:

- Cut immutable release headings before tagging.
- Ensure provenance and compatibility tables point to released headings.
- Automate changelog/tag consistency checks.

### DOC-02: Security and Behavior Claims Need Executable Conformance Tests

The highest-risk drift is not absent documentation but documentation that exceeds implementation. Convert claims for signed workers, CIDR exceptions, CNAME chains, request metrics, ordered headers, retries, readiness, and configuration validation into tests that fail releases.

## Verified Strengths

### CI and Supply Chain

- Root CI is SHA-pinned and least-privilege.
- CI validates code, clean-room dependencies, production Compose, documentation, and links.
- Security automation includes dependency review, CodeQL, `govulncheck`, license inventory, image-content checks, and high-severity OCI scanning.
- Releases include race checks, clean-room builds, reproducible binaries, checksums, license inventories, SBOMs, provenance attestations, multi-architecture images, and keyless signing.

Evidence:

- `straw-oss/.github/workflows/ci.yml:8-54`
- `straw-oss/.github/workflows/security.yml:17-75`
- `straw-oss/.github/workflows/release.yml:14-114`

### Container Hardening

- Base images are digest-pinned.
- Runtime images are distroless.
- Containers run as non-root.
- Production Compose uses read-only filesystems and `no-new-privileges`.

### Runtime Engineering

- Strict bounded JSON input.
- Frame and body limits.
- Credit-based flow control.
- DNS/IP destination validation intent.
- Immutable runtime snapshots.
- Redis fencing.
- Prometheus metrics.
- Fuzz and race coverage.
- Backup and restore exercises.
- Detailed operations, security, deployment, and threat-model documentation.

### Governance and Licensing

- All six repositories contain MIT licenses.
- Third-party notices and automated license checks are present.
- `straw-oss` includes governance documentation.

Current governance risk:

- One maintainer is named.
- No `CODEOWNERS` or continuity plan was found.
- The protocol and SDK repositories do not have equivalent governance documentation.

Evidence:

- `straw-oss/GOVERNANCE.md:1-13`

## Security and Reliability Release Criteria

A production-v1 release should require:

1. No open critical findings in this report.
2. No high-severity finding that contradicts a published security or availability guarantee.
3. Separate NATS principals and least-privilege subject ACLs in reference deployments.
4. Verified authoritative runtime configuration activation.
5. A documented and tested worker identity model.
6. Exact CIDR, metadata, DNS, and CNAME policy tests.
7. Readiness tied to mandatory dependencies and assignment serving.
8. Bounded memory and admission under maximum supported body and concurrency settings.
9. Release-gated protocol, HA, failover, backup, and live-profile tests.
10. Published load, soak, recovery, and upgrade/rollback results.
