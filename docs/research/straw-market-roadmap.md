# Straw Market Readiness Roadmap

Assessment date: 2026-07-28

## Strategic Objective

Bring Straw to market as a secure, self-hosted, vendor-neutral egress control plane rather than attempting to become a proxy network or full managed-unblocking API.

North-star outcome:

> A customer can deploy Straw, connect multiple direct and external proxy pools, send traffic through one stable interface, and trust that routing, destination policy, session affinity, provider failover, limits, and telemetry behave exactly as documented.

The roadmap is ordered by dependency. Product features should not outrun trust-boundary and release-contract work.

## Product Principles

1. Secure the control plane before expanding the control surface.
2. Normalize common provider capabilities rather than exposing arbitrary credentials or opaque provider strings.
3. Distinguish requested, selected, advertised, and verified routing properties.
4. Keep transport fingerprinting separate from browser-emulation claims.
5. Keep retry behavior explicit, bounded, observable, and replay-safe.
6. Make the REST API the first stable public contract.
7. Keep worker SDK promises narrower until their identity and lifecycle guarantees are complete.
8. Integrate with browser ecosystems instead of building a browser platform prematurely.
9. Make every security, compatibility, and availability claim executable in CI.
10. Add multi-tenant commercial controls only when the product adopts a hosted trust model.

## Phase 0: Product Contract, Week 1

### Goals

- Align product language with implemented scope.
- Stop overclaiming security, retries, ordering, and browser behavior.
- Establish release ownership and priorities.

### Deliverables

| Work item | Deliverable | Acceptance condition |
|---|---|---|
| Product category | Public positioning as a self-hosted BYO-provider egress control plane | README, website, and architecture docs use the same category |
| Supported surfaces | Stability table for REST, Go/Python REST SDKs, Go worker SDK, and Python worker SDK | Python worker is marked experimental; no conflicting support claims remain |
| Claims audit | Correct signed-worker, CNAME, CIDR, retry, header-order, readiness, and fingerprint claims | Every claim has a linked implementation or test |
| Provider support policy | Distinguish tested adapters from example profiles | Examples cannot be interpreted as guaranteed integration support |
| Release ownership | Named owners for runtime, protocol, Go SDK, Python SDK, security, and release process | Every v1 blocker has an owner and target release |

### Recommended Public Claim

> Straw provides one self-hosted egress interface across direct infrastructure and external proxy providers. It centralizes routing policy, sticky affinity, transport controls, safety policy, and operational visibility while keeping provider credentials at the worker edge.

### Claims to Avoid

- Residential or mobile proxy network.
- Managed unblocker.
- Scraping API.
- Browser rendering service.
- CAPTCHA solver.
- Geo-guaranteed provider.
- Cookie-session manager.
- Automatic high-success retry engine.
- Full browser fingerprint emulation.

## Phase 1: Security and Reliability Blockers, Days 1-30

### P0 Trust-Boundary Work

| Priority | Work item | Required outcome |
|---|---|---|
| P0 | Authoritative runtime snapshots | NATS messages cannot activate configuration that is absent from the durable authorized store |
| P0 | NATS principal separation | Control and workers use separate identities and least-privilege subject ACLs |
| P0 | Worker identity decision | Complete signature verification is implemented, or signing is deprecated and NATS identity is normative |
| P0 | Exact CIDR overrides | Narrow exceptions never widen an address category |
| P0 | Metadata policy compilation | Configured metadata IP rules compile and enforce correctly |
| P0 | CNAME failure semantics | Required CNAME enforcement fails closed with a robust resolver path |

### P0 Availability Work

| Priority | Work item | Required outcome |
|---|---|---|
| P0 | Control readiness | Readiness fails when mandatory NATS connectivity or subscriptions are unusable |
| P0 | Worker readiness | Readiness reflects assignment serving, heartbeat health, and active registration |
| P0 | Persistent route balancing | Equal-load workers receive balanced assignments across requests |
| P0 | Process admission | Global requests, connections, and queued assignments are bounded |
| P0 | Receipt body handling | Maximum supported bodies do not require equivalent in-memory buffers per concurrent request |
| P0 | Proxy timeout alignment | TLS terminator and server deadline behavior agree |

### P0 Contract Work

- Mark Python Egress runtime experimental.
- Reject trailing JSON as documented.
- Correct request and byte metric semantics.
- Correct deployment readiness port instructions.
- Make image health checks compatible with custom configuration.
- Reject invalid negative pool settings at configuration load.

### Reference Deployment Hardening

The production example should demonstrate:

- Separate Control and worker NATS users.
- Explicit publish and subscribe ACLs.
- TLS for NATS, Redis, S3-compatible storage, and ingress.
- Non-default credentials with rotation instructions.
- Container CPU and memory limits.
- Read-only filesystem and non-root execution.
- Aligned ingress, request, stream, and tunnel timeouts.
- Backups and restore verification.
- Metrics and alerts for dependency loss, saturation, failover, and snapshot divergence.

### Phase 1 Exit Criteria

1. All critical findings in [`straw-security-reliability-findings.md`](straw-security-reliability-findings.md) are closed.
2. No high finding contradicts a published security or availability guarantee.
3. Trust-boundary tests run in CI.
4. Reference deployment uses least-privilege NATS identities.
5. Load tests demonstrate bounded memory and admission behavior.
6. Failure tests demonstrate accurate readiness.

## Phase 2: Stable REST Platform, Days 30-90

### Canonical API Contract

Publish an OpenAPI 3.1 source covering:

- Request submission.
- Receipt creation, retrieval, upload, completion, cancellation, and download.
- Bearer authentication.
- All fields, constraints, limits, enums, and units.
- Stable unified errors.
- Response compatibility behavior.

Add drift checks for:

- Server routes.
- Go SDK models.
- Python SDK models.
- Documentation examples.
- CLI request and response shapes.

### Unified Error Contract

Use one structured envelope across request and receipt APIs. Require:

- Stable category and machine code.
- Human-readable message.
- Retryability.
- Request ID.
- Optional retry delay.
- Optional timeout stage.
- Optional provider status.
- Bounded structured details.
- Reliable SDK fallback for malformed upstream responses.

### SDK Completion

Go REST SDK requirements:

- Complete receipt lifecycle.
- Streaming upload and download.
- Typed constants and error predicates.
- Encoding helpers.
- User-agent and version metadata.
- Context-first operations.

Python REST SDK requirements:

- Feature parity with Go REST SDK.
- Synchronous and asynchronous clients.
- Per-call timeout and cancellation.
- Streaming receipt I/O.
- Typed constants and error predicates.
- PyPI wheel and source distribution.

TypeScript work should start only after OpenAPI stabilizes. The first integration target should be Crawlee and Playwright users rather than a generic browser abstraction.

### Protocol and Binding Stability

- Add field and message comments to the protobuf source.
- Define authoritative deadline and protocol-minor semantics.
- Define unknown field and enum handling.
- Run `buf breaking` against the latest stable baseline.
- Propagate canonical fixtures into binding repositories.
- Complete immutable provenance metadata.
- Reconcile tags, changelogs, and compatibility tables.
- Test all declared Python versions.
- Test released packages rather than only repository checkouts.

### Worker SDK Scope

Recommended labels for the first stable REST release:

| Surface | Label |
|---|---|
| REST API | Stable v1 candidate |
| Go REST SDK | Stable v1 candidate |
| Python REST SDK | Stable v1 candidate after PyPI and parity work |
| Go worker SDK | Advanced beta |
| Python worker SDK | Experimental |

The Go worker SDK can become stable only after:

- Worker identity semantics are resolved.
- Assignment-server failures propagate.
- Heartbeat and reconnect behavior is reliable.
- Snapshot acknowledgement semantics match documentation.
- NATS operations respect cancellation.
- Terminal publication failures are surfaced.
- Large body references are streamed or spooled.
- Real Control/NATS end-to-end tests pass.

The Python worker SDK can become beta only after:

- Authenticated TLS NATS support.
- Cluster discovery and reconnect.
- Managed registration and heartbeat loop.
- Deadline and cancellation enforcement.
- Graceful drain.
- Honest bounded concurrency.
- Complete request policy context.
- Sanitized errors.
- Real end-to-end conformance tests.

### Static Configuration

Add a clear static route and pool configuration path so a basic provider-backed deployment does not require the full JetStream runtime-admin profile.

Required properties:

- Same validation as runtime snapshots.
- Deterministic precedence between static and dynamic configuration.
- Dry-run validation command.
- Redacted configuration inspection.
- Documented restart and rollout semantics.

### Phase 2 Exit Criteria

1. OpenAPI is normative and drift-checked.
2. Request and receipt errors are unified.
3. Go and Python REST SDKs have complete supported parity.
4. Python packages install from PyPI across every supported Python version.
5. Buf compatibility checks gate releases.
6. Published packages and images pass live integration tests.
7. Static provider-backed deployment has a supported quickstart.
8. Tags, changelogs, provenance, and compatibility matrices agree.

## Phase 3: Competitive Egress Controls, Months 3-6

### Provider Adapter Framework

Replace example-only generic profiles with a tested adapter model.

Recommended normalized request controls:

| Control | Purpose |
|---|---|
| Provider and pool | Explicit administrative policy target, not caller credentials |
| Country | Common supported geo selector |
| Subdivision or state | Optional provider capability |
| City | Optional provider capability |
| ASN | Optional provider capability |
| IP type | Datacenter, ISP, residential, or mobile |
| IP version | IPv4 or IPv6 where supported |
| Session ID | Stable caller affinity token |
| Session duration | Requested provider stickiness |
| DNS mode | Local validated DNS or trusted provider resolution |
| Protocol | HTTP, HTTPS, or SOCKS5 where supported |
| Retry policy | Bounded attempts and identity changes |

Each adapter should provide:

- Capability declaration.
- Input validation and incompatibility errors.
- Username, password, endpoint, port, and authentication generation.
- Session-duration semantics.
- Provider response classification.
- Health and exit-check behavior.
- Redaction rules.
- Tested examples.
- Versioned provider documentation references.

Initial supported adapters should be selected from Bright Data, Oxylabs, and Decodo because they expose broad raw-proxy controls. Apify can follow where platform integration is useful. Scrape.do and Zyte should be treated as managed API integrations rather than forced through a lowest-common-denominator proxy adapter.

### Requested, Effective, and Verified Routing

Model routing outcomes separately:

| Layer | Example |
|---|---|
| Requested | Customer asks for `country=AU`, `ip_type=residential` |
| Advertised | Worker or adapter says the pool supports AU residential |
| Selected | Control chooses provider X, profile Y, worker Z |
| Effective | Provider session and route parameters sent on the wire |
| Verified | Exit check observes AU and residential classification |

Return safe effective metadata in response diagnostics and metrics without exposing credentials.

Recommended validation behavior:

- Reject unsupported selector combinations before assignment.
- Treat unavailable verified inventory differently from invalid input.
- Cache exit verification for a bounded period.
- Record mismatch metrics.
- Allow policy to fail closed or fall back when verification differs.

### Retry and Session Intelligence

Add bounded policy controls:

- Maximum attempts.
- Exponential backoff and jitter.
- Retry budget per request and route.
- Retryable network errors.
- Configurable status-code policies.
- Target-specific block signatures.
- Same-session versus new-session retry.
- Same-provider versus provider-failover retry.
- Maximum session rotations.
- Session retirement after repeated bans.
- Idempotency and replayability enforcement.

Defaults should remain conservative:

- No post-start retry for non-replayable requests.
- Safe methods can opt into bounded retry.
- Provider and destination statuses remain distinguishable.
- Every attempt is visible in response diagnostics and metrics.

### Cookie and Session Scope

For a control-plane product, add only a bounded optional cookie jar tied to sticky session identity if customer demand justifies it.

Requirements:

- Explicit opt-in.
- Per-session size and cookie-count limits.
- Encryption at rest where persisted.
- Expiry and aggressive session retirement.
- Domain and path enforcement.
- No implicit sharing between routes or tenants.
- Clear behavior across provider failover.

Do not build full browser state management in this phase.

### Timeouts and Concurrency

Expose validated policy for:

- DNS timeout.
- Connect timeout.
- TLS handshake timeout.
- Provider CONNECT timeout.
- Response-header timeout.
- Stream idle timeout.
- Upload timeout.
- Download timeout.
- Total deadline.
- Per-route concurrency.
- Per-key concurrency.
- Global concurrency and queue bounds.

### Provider and Route Observability

Add cardinality-controlled dimensions for:

- Route and pool.
- Provider adapter and profile.
- Requested and verified country or IP type.
- Destination status class.
- Provider CONNECT status class.
- Retry reason and attempt count.
- Session creation, reuse, mismatch, and retirement.
- Request and response bytes.
- Latency by request stage.
- Block-signal outcome.
- Provider failover.
- Estimated provider cost where configured.

Do not put raw target URLs, credentials, session IDs, or unbounded hostnames in metric labels.

Add optional OpenTelemetry tracing with redaction and sampling controls.

### Usage and Spend Guardrails

Even within one trusted deployment, add operational accounting:

- Per-key and per-route request counts.
- Concurrency limits.
- Request and response byte limits.
- Daily and monthly bandwidth budgets.
- Provider-specific budget thresholds.
- Alert-only and hard-stop modes.
- Audit log for configuration and key changes.

Full invoicing and credit billing are unnecessary unless Straw becomes a hosted multi-tenant service.

### Phase 3 Exit Criteria

1. At least three provider adapters are tested continuously.
2. Country and session behavior are externally verified in live integration tests.
3. Retry and failover policies are bounded and replay-safe.
4. Operators can compare provider success, latency, bytes, and cost.
5. Per-route and per-key admission and budget limits are enforced.
6. Provider compatibility documentation states tested versions and known limitations.

## Phase 4: Ecosystem and Commercial Readiness, Month 6 and Beyond

### Ecosystem Integrations

Prioritize:

- Crawlee proxy configuration adapter.
- Playwright proxy/session integration examples.
- Scrapy middleware or downloader integration.
- Kubernetes deployment and upgrade guidance if Kubernetes users are a target segment.
- Terraform or configuration automation for larger deployments.
- Provider adapter contribution guide and conformance suite.

### Hosted-Service Requirements

Only required if Straw operates a shared hosted service:

- Tenant isolation.
- Per-tenant encryption and credential boundaries.
- API-key lifecycle and scoped roles.
- RBAC.
- Tenant quotas and billing.
- Audit retention.
- Regional data placement.
- Privacy and deletion workflows.
- Abuse monitoring and suspension.
- Public service status and incident communication.
- Availability and support SLAs.

### Commercial and Compliance Requirements

A commercial launch should include:

- Terms of Service.
- Acceptable Use Policy.
- Privacy policy.
- Data Processing Agreement.
- Vulnerability disclosure and security contact.
- Supported-version and security-patch policy.
- Abuse-reporting and response process.
- Data retention and deletion policy.
- Subprocessor inventory for hosted dependencies.
- Support tiers and escalation process.
- Security control evidence suitable for customer reviews.
- SOC 2 or equivalent readiness if enterprise customers require it.

Proxy-related products also need clear restrictions and operational controls around credential stuffing, fraud, unauthorized access, prohibited content, and destination abuse.

## Features to Defer or Integrate

The following should not be core roadmap commitments unless Straw intentionally changes category:

| Feature | Recommendation |
|---|---|
| Browser rendering | Integrate with Playwright or managed APIs |
| Browser actions | Keep in crawler/browser layer |
| Screenshots | Keep in browser layer |
| CAPTCHA solving | Integrate with specialist providers |
| DOM extraction | Keep in scraper/extraction layer |
| Markdown conversion | Keep in content-processing layer |
| Full browser fingerprinting | Keep in managed browser layer |
| Proxy IP inventory | Partner with providers rather than acquiring supply initially |
| Credit billing | Add only for hosted multi-tenant operation |
| City/ZIP/ASN breadth | Add only through verified provider adapter support |

## Market-Ready v1 Release Gates

### Security

- No known critical findings.
- No unmitigated high finding contradicting a public guarantee.
- Least-privilege NATS principals are the default production topology.
- Worker identity semantics are documented and enforced.
- CIDR, metadata, DNS, and CNAME policy tests pass.
- Secrets are redacted from logs, metrics, API responses, and diagnostics.

### Reliability

- Readiness reflects mandatory dependencies and serving state.
- Memory and concurrency remain bounded at documented limits.
- Worker and provider failover behavior is tested.
- A sustained soak test completes without unbounded state or resource growth.
- NATS, Redis, object storage, Control, and worker fault injection is exercised.
- Upgrade, rollback, backup, and restore procedures are tested.

### API and Compatibility

- OpenAPI is canonical and drift-checked.
- Unified errors are stable.
- Buf breaking checks pass.
- Old/new interoperability follows the published matrix.
- Unknown response fields and protobuf fields follow documented behavior.
- Every immutable tag matches changelog and provenance metadata.

### SDK and Distribution

- Go modules install from the public module proxy.
- Python wheels and source distributions install from PyPI.
- Every declared Python version is tested.
- Go and Python REST SDKs have supported feature parity.
- Released artifacts, not source checkouts, pass end-to-end tests.
- Python worker remains visibly experimental unless all worker gates pass.

### Provider Support

- Supported provider adapters have live conformance tests.
- Geo and sticky-session claims are verified externally.
- Unsupported control combinations fail clearly.
- Provider credentials never reach callers or unsafe telemetry.
- Provider-specific limitations and pricing implications are documented.

### Operations

- Published SLOs define availability, latency, and recovery targets.
- Alert rules cover dependency loss, saturation, error budgets, snapshot divergence, and worker capacity.
- Runbooks cover common failures.
- Build and software versions are exposed.
- Structured events and traces correlate request, route, worker, and provider without leaking sensitive data.

### Documentation and Onboarding

- A basic direct deployment quickstart works as written.
- A provider-backed quickstart works as written.
- TLS and authenticated client examples are tested.
- Configuration examples match default worker capabilities.
- Product non-goals and experimental features are explicit.
- Security claims link to executable tests or precise implementation behavior.

## Suggested Release Sequence

| Release | Purpose | Main contents |
|---|---|---|
| `v0.5` | Trustworthy beta | Security blockers, NATS ACLs, readiness, balancing, body streaming, documentation corrections |
| `v0.6` | REST contract candidate | OpenAPI, unified errors, receipt parity, package publishing, protocol policy |
| `v0.7` | Provider-control beta | Static routing config, first verified adapters, retries, session intelligence, provider telemetry |
| `v0.8` | Operational hardening | Admission, budgets, fault tests, soak results, upgrade/rollback, tracing |
| `v1.0` | Stable self-hosted control plane | All v1 release gates satisfied and compatibility promises frozen |

Version numbers are recommendations; the dependency order matters more than the exact labels.

## Success Measures

Define and publish targets only after representative benchmarks. The measurement set should include:

- Successful request transport rate by route and provider.
- Policy rejection correctness.
- Assignment and total latency distributions.
- Provider CONNECT failure rate.
- Retry amplification.
- Session reuse and retirement rate.
- Requested-versus-verified geo mismatch rate.
- Memory per concurrent request and receipt size.
- Recovery time after dependency and worker failure.
- Configuration rollout and rollback success.
- SDK installation and quickstart completion.
- Provider cost per successful request or transferred GiB where configured.

Avoid choosing vanity thresholds before testing representative traffic. Publish the methodology, workload, environment, and limitations with every benchmark.

## Final Recommendation

The shortest route to market standard is:

1. Make Straw's trust boundary true in implementation.
2. Stabilize the REST API as the primary public product.
3. Publish ordinary, complete Go and Python client packages.
4. Add a small set of verified provider adapters.
5. Add bounded retries, session intelligence, admission, and provider-quality telemetry.
6. Integrate with browser and crawler ecosystems.
7. Expand into hosted or managed capabilities only after the self-hosted control plane is demonstrably reliable.

This sequence preserves Straw's strongest differentiation and avoids competing directly with capital-intensive proxy supply and managed-browser platforms.
