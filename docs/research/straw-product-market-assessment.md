# Straw Product and Market Assessment

Assessment date: 2026-07-28

## Purpose

This report compares the implemented Straw product with the proxy-provider and managed-unblocking controls inventoried in [`proxy-provider-features.md`](proxy-provider-features.md). It distinguishes market gaps from intentionally different product scope.

Detailed security and implementation defects are tracked in [`straw-security-reliability-findings.md`](straw-security-reliability-findings.md). API and SDK gaps are tracked in [`straw-api-sdk-findings.md`](straw-api-sdk-findings.md). Recommended work is prioritized in [`straw-market-roadmap.md`](straw-market-roadmap.md).

## Product Category

The proxy market in the research report has two major product families:

| Family | Customer buys | Representative products |
|---|---|---|
| Raw proxy network | Exit inventory and low-level routing controls | Bright Data, Oxylabs, Decodo, Apify Proxy |
| Managed scraping/unblocking API | Successful page outcomes, anti-bot handling, rendering, and extraction | Zyte API, Scrape.do, Web Unlocker, Site Unblocker |

Straw is a third category:

| Family | Customer buys | Straw's role |
|---|---|---|
| Self-hosted egress orchestration | One controlled interface over direct workers and operator-supplied providers | Routing, policy, affinity, bounded transport, and operations |

The declared product boundary is explicit:

- One self-hosted deployment is one trust boundary.
- There are no tenants, accounts, RBAC, billing, quotas, or analytics database.
- NATS is required.
- JetStream, Redis, and object storage are optional capabilities.

Evidence:

- `straw-oss/README.md:7-22`
- `straw-oss/ROADMAP.md:3-5`
- `straw-oss/docs/public/index.md:21-23`

### Recommended Positioning

> Straw is a self-hosted, bring-your-own-proxy egress router for trusted engineering teams. It provides one REST and HTTP-proxy endpoint for distributing requests across direct regional workers or preconfigured HTTP CONNECT providers, with sticky affinity, network safety policy, bounded transport, and Prometheus operations.

The target user already owns one or more of the following:

- Proxy-provider subscriptions.
- Regional compute infrastructure.
- A scraper or browser stack.
- Target-specific retry and block-detection logic.

The user wants:

- A single stable internal endpoint.
- Provider credentials kept on workers rather than passed by callers.
- Target- and capability-aware routing.
- Consistent session affinity.
- Central safety and destination policy.
- Provider failover and comparable telemetry.
- Self-hosting and auditable behavior.

## Architecture Summary

The core request path is:

```text
REST or HTTP forward-proxy client
        |
        v
Control
  - bearer authentication
  - request validation and limits
  - destination policy
  - route and pool selection
  - assignment and response relay
        |
        v
NATS request and streaming subjects
        |
        v
Egress worker
  - final DNS/CIDR/CNAME enforcement
  - direct connection or configured provider CONNECT
  - optional TLS and HTTP/2 transport profile
  - response streaming
        |
        v
Destination
```

Evidence:

- `straw-oss/docs/public/architecture.md:18-78`
- `straw-oss/cmd/control/runtime.go:28-87`
- `straw-oss/cmd/egress/main.go:254-330`

Optional state planes are:

| State plane | Purpose |
|---|---|
| Core NATS | Worker discovery, assignment, cancellation, and streaming |
| JetStream KV | Runtime snapshots, history, and rollout acknowledgement |
| Redis | HA coordination, worker state, sticky pins, and cancellation |
| Local or S3-compatible storage | Large request and response receipts |

Static `ControlConfig` contains server, transport, NATS, state, storage, and administration settings, but not complete routing rules or executor pools: `straw-oss/internal/config/config.go:59-68`.

Without runtime administration, Control creates a hard-coded default direct pool and route: `straw-oss/cmd/control/runtime.go:244-270`. Practical upstream-provider routing therefore currently depends on the JetStream runtime-admin profile. A market-ready control plane should also provide a clear, auditable static route and pool configuration path.

## Public Surfaces

The implemented user-facing surfaces are:

1. `POST /api/v1/requests`.
2. Absolute-form HTTP forward proxy.
3. HTTP/1.1 `CONNECT` forward proxy.
4. `straw request` CLI.
5. Go REST SDK.
6. Python REST SDK.
7. Optional Receipt API.
8. Optional Admin and Config APIs.
9. Browser-based administration dashboard.
10. Prometheus metrics, readiness, health, and JSON logs.
11. Go and Python custom-worker protocol SDKs.

Evidence:

- `straw-oss/cmd/control/runtime.go:71-87`
- `straw-oss/internal/control/admin_handler.go:30-47`
- `straw-oss/docs/public/api/admin.md:7-23`
- `straw-oss/docs/public/api/receipts.md:8-31`

## Implemented Capability Inventory

### Routing and Provider Chaining

Confirmed behavior:

- Rules can match tags, country, region, IP type, ingress mode, and exact or wildcard target host.
- Rules select pools by priority.
- Pools constrain executor type, tags, allowed countries, regions, IP types, degraded-worker policy, and upstream proxy profile.
- Worker selection is intended to use least load with round-robin tie-breaking.
- Disabled pools and draining or disabled workers reject new assignments.
- Provider endpoint and credentials remain worker-local.
- HTTP and HTTPS proxy endpoints are supported through HTTP/1.1 CONNECT.
- Provider profiles support no authentication or Basic authentication.
- Username templates support username, session, country, region, and IP type.
- Each proxied request opens a fresh CONNECT tunnel.
- Direct connections can optionally be pooled.

Evidence:

- `straw-oss/internal/config/snapshot.go:24-62`
- `straw-oss/internal/control/routing.go:304-516`
- `straw-oss/internal/config/upstream_proxy.go:31-172`
- `straw-oss/internal/egress/upstream_proxy.go:479-632`
- `straw-oss/internal/egress/executor.go:483-526`
- `straw-oss/deploy/production/egress.upstream-proxies.example.json:1-63`

Callers submit routing hints rather than arbitrary provider profile IDs or credentials. Control selects a preconfigured route and pool:

- `straw-oss/docs/public/api/requests.md:131-134`
- `straw-oss/docs/public/configuration.md:228-235`

This is safer than exposing provider credentials but less flexible than the username, port, endpoint, and per-request controls exposed by raw proxy providers.

### Sessions and Affinity

Straw implements two affinity layers:

1. Control pins `(deployment, sticky_session_id)` to a worker for a route-defined sliding TTL.
2. Proxy-backed pools derive a deterministic pseudonymous provider session token.

Confirmed behavior:

- Route-configured sticky TTL.
- Configurable sticky fallback.
- Same-pool fallback retains provider session identity.
- Different-pool fallback derives a new provider session.
- Exact exit-IP persistence is delegated to the provider contract.

Evidence:

- `straw-oss/internal/control/routing.go:245-301`
- `straw-oss/internal/control/assignment.go:47-55`
- `straw-oss/docs/public/api/requests.md:104-134`

Missing compared with Decodo, Oxylabs, Zyte, and Crawlee:

- Request-time session duration.
- Ban-driven session retirement.
- Maximum session rotations.
- Server-managed cookie sessions.
- Exact exit-IP selection.
- Provider session health state.

### Geo and Identity Targeting

Public routing hints are:

- `country`.
- `region`.
- `ip_type`.
- Arbitrary tags.

These are exposed through REST, `X-Straw-Route-*` headers, CLI flags, and typed Go/Python models:

- `straw-oss/internal/control/request.go:124-132`
- `straw-oss/internal/control/proxy_handler.go:229-296`
- `straw-oss/internal/cli/cli.go:76-110`
- `straw-sdk-go/types.go:28-35`
- `straw-sdk-python/straw/client.py:45-74`

Country is only syntax-validated as two ASCII letters and normalized to uppercase: `straw-oss/internal/control/request.go:274-285`.

These values are routing declarations, not verified exit properties. Missing controls include:

- State or subdivision.
- City.
- ZIP code.
- ASN or carrier.
- Continent.
- Exact exit IP.
- Peer operating system or device type.
- IPv4 versus IPv6.
- Locale and timezone.
- Automatic geo selection.
- Exit-geo verification.
- Pool availability information by selector.

### Protocols and Authentication

Client-facing behavior:

- REST over HTTP, with production TLS terminated externally.
- Absolute-form HTTP proxy.
- HTTP/1.1 CONNECT for HTTPS and other TCP tunnels.
- Deployment-wide Bearer token for REST.
- `Proxy-Authorization` for proxy ingress.
- Separate Bearer token for runtime administration.

Evidence:

- `straw-oss/internal/control/identity.go:31-64`
- `straw-oss/internal/control/proxy_handler.go:146-152`
- `straw-oss/docs/public/proxy-ingress.md:20-30`

Egress behavior:

- Direct HTTP/1.1.
- Optional worker-wide HTTP/2.
- Named TLS and HTTP/2 transport profiles.
- HTTP or HTTPS upstream proxy endpoint.
- No-auth or Basic upstream proxy authentication.
- Proxy-side destination DNS through CONNECT.

Not implemented:

- SOCKS4 or SOCKS5.
- UDP proxying.
- HTTP/3.
- Extended CONNECT over HTTP/2.
- Upstream Bearer or API-key header authentication.
- Password templates.
- IP-allowlist management.
- Per-request transport selection.

Evidence:

- `straw-oss/docs/public/proxy-ingress.md:99-104`
- `straw-oss/internal/config/upstream_proxy.go:99-145`
- `straw-oss/internal/egress/upstream_proxy.go:582-619`

### Timeouts, Retries, and Concurrency

Implemented behavior:

- Runtime total deadline default of 60 seconds.
- Static default maximum of 120 seconds.
- Explicit minimum deadline of 1 second.
- Internal assignment acknowledgement timeout of 2 seconds.
- Internal stream idle timeout of 15 seconds.
- One alternate-worker fallback before request start for assignment timeout, capacity rejection, or route unavailability.
- One specialized HTTP/2-to-HTTP/1.1 retry for replayable requests receiving `HTTP_1_1_REQUIRED`.
- Worker maximum concurrency, default 4.
- Immediate capacity rejection rather than a public queue.
- Horizontal worker scaling.
- Optional direct-connection pooling.
- Worker cooldown after repeated failures.

Evidence:

- `straw-oss/internal/control/dispatch.go:16-30`
- `straw-oss/internal/control/assignment.go:60-85`
- `straw-oss/internal/control/protocol_error.go:34-44`
- `straw-oss/internal/control/protocol_convert.go:56-79`
- `straw-oss/internal/egress/executor.go:331-397`
- `straw-oss/internal/control/worker_registry.go:26-31`
- `straw-oss/cmd/egress/main.go:28-32`

Missing controls:

- Configurable request retry count.
- Retry status-code and error policy.
- Retry on `403`, `429`, or block/challenge detection.
- Exponential backoff and jitter.
- Retry budgets.
- Session rotation limits.
- Separate connect, response-header, upload, download, idle, and total timeouts.
- Per-route or per-key concurrency.
- Process-wide admission limits.
- Async job queue and webhooks.

The Go and Python REST SDKs intentionally do not retry:

- `straw-oss/docs/public/sdk.md:56-61`
- `straw-oss/docs/public/sdk.md:124-127`

### Headers and Cookies

Implemented behavior:

- Ordered header-pair JSON representation.
- Duplicate header values.
- Arbitrary header bytes through base64 encoding.
- Up to 64 request entries and 16 KiB aggregate decoded header data.
- Arbitrary `Cookie` passthrough.
- `Set-Cookie` response passthrough.
- Runtime ordered `set`, `append`, and `remove` injection.
- Reserved and hop-by-hop header rejection or stripping.
- Removal of all `X-Straw-*` headers before destination forwarding.

Evidence:

- `straw-oss/internal/control/request.go:98-132`
- `straw-oss/internal/control/request.go:605-654`
- `straw-oss/internal/config/snapshot.go:78-90`
- `straw-oss/internal/egress/request_validation.go:76-132`
- `straw-oss/internal/control/proxy_handler.go:330-377`

Not implemented:

- Cookie jar.
- Cookie persistence tied to sticky sessions.
- Provider-managed cookie mode.
- Response-cookie extraction into a typed model.
- Browser-consistent header bundles.
- Automatic User-Agent, Accept, TLS, and device consistency.
- Per-route header injection policies.
- Provider-safe additive versus override modes.

### Fingerprinting and Browser Behavior

Straw includes 79 pinned transport profiles from `tls-client` v1.15.1. Profiles cover TLS ClientHello, ALPN, HTTP/2 settings and order, flow-control windows, pseudo-header order, priorities, and isolated PSK caches where applicable.

Evidence:

- `straw-oss/internal/fingerprint/catalog.go:7-103`
- `straw-oss/internal/egress/profile_registry.go:15-76`
- `straw-oss/internal/egress/profiled_roundtrip.go:84-107`
- `straw-oss/docs/public/compatibility.md:17-48`

These are transport fingerprints, not browser emulation. Straw does not implement:

- JavaScript execution.
- DOM rendering.
- Browser headers and state.
- Screenshots.
- Browser actions.
- Device emulation.
- Network capture.
- CAPTCHA solving.
- WebSocket or frame capture.
- Extraction, parsing, or markdown output.

Evidence:

- `straw-oss/docs/public/api/requests.md:75-78`
- `straw-oss/docs/public/index.md:50-55`

CONNECT ingress carries the client's opaque TLS session, so Straw cannot apply a transport fingerprint to it: `straw-oss/docs/public/proxy-ingress.md:99-100`.

### Observability and Usage

Implemented behavior:

- Response timings for routing, assignment, egress, and total duration.
- Control Prometheus metrics for requests, routing, assignments, NATS, workers, HA, and receipts.
- Egress metrics for readiness, concurrency, assignments, duration, decoded bytes, upstream errors, and NATS errors.
- `/healthz`, `/readyz`, and `/metrics`.
- Structured JSON logs and request IDs.
- Starter Prometheus alerts.
- Admin inspection for workers and active requests.

Evidence:

- `straw-oss/internal/control/handler.go:241-270`
- `straw-oss/internal/control/metrics.go:46-76`
- `straw-oss/internal/egress/metrics.go:59-82`
- `straw-oss/docs/public/operations.md:14-68`
- `straw-oss/docs/public/api/admin.md:13-23`

Missing operational and commercial visibility:

- Long-term request history and analytics.
- Route, pool, provider, country, target-family, and destination-status metrics.
- Block, challenge, and CAPTCHA success metrics.
- Session success and retirement metrics.
- Tunnel-byte accounting.
- Per-key or per-user usage.
- Bandwidth budgets and spend limits.
- Billing or credits.
- Quotas and rate limits.
- OpenTelemetry traces.
- Provider-quality scorecards.

### Safety and Destination Policy

The intended safety model is a major product strength:

- URL, method, body, header, timeout, and UTF-8 bounds.
- Built-in denial of private, loopback, metadata, special-use, link-local, and multicast destinations.
- Post-DNS validation of every returned direct-mode IP.
- Direct dialing of a validated IP to reduce DNS-rebinding risk.
- Host, suffix, CIDR, IP, private-range, metadata, and CNAME policy rules.
- Explicit `allow_override` behavior.
- No redirect following.
- Strict target SNI and certificate verification.
- No caller-provided provider endpoints or credentials.
- Explicit acknowledgement for remote provider DNS.
- Separate client and provider credentials.
- Bounded credit for response and NATS streams.

Evidence:

- `straw-oss/internal/control/destination_policy.go:139-198`
- `straw-oss/internal/egress/execution_error.go:143-180`
- `straw-oss/internal/egress/executor.go:664-709`
- `straw-oss/docs/public/architecture.md:80-153`

The implementation currently has material correctness defects in CIDR override and CNAME enforcement. These are detailed in [`straw-security-reliability-findings.md`](straw-security-reliability-findings.md).

### API and Large Bodies

The request API supports:

- GET, HEAD, POST, PUT, PATCH, DELETE, OPTIONS, and TRACE.
- Arbitrary HTTP and HTTPS URLs subject to destination policy.
- Raw byte headers and bodies.
- Structured response envelopes.
- Receipt-backed request and response bodies.
- Stable structured request errors and retryability hints.

Evidence:

- `straw-oss/docs/public/api/requests.md:26-78`
- `straw-oss/docs/public/api/requests.md:136-219`
- `straw-oss/docs/public/api/receipts.md:8-31`

The Receipt API supports resumable parts, checksum verification, idempotent creation, expiring assignment URLs, cancellation, and downloads: `straw-oss/docs/public/object-storage-receipts.md:36-112`.

Missing market surfaces:

- OpenAPI or Swagger source of truth.
- Batch requests.
- Async jobs and callbacks.
- Browser or extraction API.
- JavaScript or TypeScript SDK.
- Complete receipt support in both SDKs.
- Standard Python registry publishing.

## Market Comparison

| Area | Straw today | Market standard in the research | Assessment |
|---|---|---|---|
| Core model | Self-hosted egress orchestrator | Proxy network or managed outcome API | Different category, not inherently a gap |
| Exit inventory | None | Provider-owned datacenter, ISP, residential, or mobile exits | Intentional dependency on external providers |
| Routing | Strong host/pool/capability routing | Deep provider-specific peer selection | Strong control-plane foundation, shallow provider model |
| Geo | Country, region, IP type, tags | City, state, ZIP, ASN, OS, IP version, auto geo | Material gap |
| Verification | Operator-declared capabilities | Provider-managed or externally verified outcome | Material trust and quality gap |
| Sessions | Worker pin plus provider token | Duration controls, rotation, cookies, ban retirement | Material gap |
| Protocols | REST, HTTP proxy, CONNECT, HTTP(S) upstream | HTTP(S), SOCKS5, product-specific APIs | Moderate gap |
| Authentication | Deployment Bearer token, upstream Basic | API keys, sub-users, allowlists, RBAC | Appropriate for current trust model; insufficient for hosted use |
| Retries | Assignment fallback and narrow H2 downgrade | Target-aware retry, block handling, session rotation | Major gap for scraping workloads |
| Headers | Byte-safe passthrough and injection | Managed identity bundles and safe override modes | Moderate gap |
| Cookies | Raw headers only | Cookie jars and session-bound state | Major gap for account flows |
| Browser | TLS and HTTP/2 transport profiles | Rendering, actions, screenshots, device, CAPTCHA | Outside recommended core scope |
| Observability | Strong process and transport metrics | Usage, success, cost, target, and provider analytics | Major product gap |
| Safety | Strong intended SSRF boundary | Varies by provider | Differentiator after defects are fixed |
| SDKs | Go/Python REST, Go/Python worker | Often JS/Python/Go plus generated examples | Distribution and parity gaps |

## Major Product Gaps by Customer Impact

### 1. No Proxy Supply or Managed Success Outcome

Straw does not provide exit inventory. Buyers must obtain and operate provider subscriptions or regional workers, including credential management, pool-quality monitoring, destination ACLs, and commercial agreements.

This is the largest category difference, but it should be framed as bring-your-own-provider neutrality rather than hidden as a missing feature.

### 2. No Browser or Managed Anti-Bot Stack

For scraping and unblocking customers, there is no browser lifecycle, JavaScript, actions, cookies, CAPTCHA handling, parser, or extraction. The 79 transport profiles do not replace a browser identity.

Recommendation: integrate with Crawlee and Playwright instead of building a complete browser platform during the control-plane v1 effort.

### 3. Minimal Retry, Block, and Session Intelligence

Destination `403` and `429` responses are successful Straw transports. There is no target-aware block detection, retry policy, identity rotation, cookie affinity, or bad-exit retirement. Client applications currently own this orchestration.

This is the highest-value product feature area after security stabilization.

### 4. Shallow and Unverified Geo Targeting

Country, region, and IP type are useful routing metadata, but Straw cannot prove the selected provider delivered the requested outcome. There is no selector availability, pool-size awareness, or exit verification.

### 5. Generic Provider Compatibility

Generic CONNECT plus Basic username templating covers several providers but not their complete public surfaces. Missing adapter capabilities include password and endpoint templating, SOCKS, provider-specific validation, API-key auth, health checks, exit checks, session duration, and provider failover.

### 6. No Usage or Spend Control Plane

Infrastructure metrics do not provide per-key usage, route/provider cost, bandwidth budgets, quotas, rate limits, or spend caps. These are necessary for a broadly shared internal platform and mandatory for a hosted service.

### 7. No Async or Output-Shaping Surface

Straw is synchronous except for receipt storage. Managed providers commonly expose jobs, webhooks, parsing, markdown, screenshots, and network capture. Async jobs can be considered later; browser output shaping should remain outside the core control-plane scope.

### 8. Limited Success Observability

Operators cannot compare provider, route, geo, session, target, or status-code quality from Straw metrics. A provider-neutral control plane becomes significantly more valuable when it can make evidence-based provider and route decisions.

## Provider Example and Documentation Risks

### Scrape.do Profile Does Not Transmit Declared Controls

Scrape.do proxy-mode parameters are encoded in the password, while Straw currently templates only usernames. The example declares AU/residential defaults but uses a static password, so the calculated geo and IP type are discarded:

- `straw-oss/deploy/production/egress.upstream-proxies.example.json:51-60`
- `straw-oss/docs/public/egress_worker.md:112-116`

### Default Routing Example Does Not Work with the Default Stack

The README demonstrates country, residential tag, and sticky-session routing:

- `straw-oss/README.md:49-53`

The default worker advertises no country or tags, and the default route has no sticky TTL:

- `straw-oss/internal/config/config.go:706-718`
- `straw-oss/cmd/control/runtime.go:244-257`

Strict capability matching then makes that example unavailable without additional runtime configuration: `straw-oss/internal/control/routing.go:422-431`.

### Retry Claims Are Easy to Overread

The changelog mentions retries for replayable requests, but actual post-start retry behavior is limited to `HTTP_1_1_REQUIRED`:

- `straw-oss/CHANGELOG.md:77-80`
- `straw-oss/internal/control/assignment.go:60-85`
- `straw-oss/internal/egress/executor.go:331-397`

This should not be described as market-style managed retry handling.

### Ordered Header Claims Are Broader Than Implementation

Documentation broadly claims ordered request and response headers:

- `straw-oss/README.md:59-67`
- `straw-oss/docs/public/index.md:36-48`

Baseline outbound requests are rebuilt into `http.Header`, response names are sorted, and proxy-ingress names are sorted:

- `straw-oss/internal/egress/request_validation.go:76-100`
- `straw-oss/internal/egress/request_validation.go:193-208`
- `straw-oss/internal/control/proxy_handler.go:330-358`

Duplicate values remain representable, and the custom profiled path preserves more ordering information, but the blanket claim should be narrowed.

## Smallest Credible Product

The minimum credible control-plane product should emphasize:

1. REST request endpoint.
2. Standard HTTP proxy and HTTP/1.1 CONNECT.
3. Static, auditable route and pool definitions.
4. Direct workers plus HTTP/HTTPS CONNECT provider profiles.
5. Basic and provider-IP authentication support.
6. Country, IP type, tag, and target-host routing.
7. Sticky worker and provider-session affinity.
8. Total deadlines and worker concurrency controls.
9. Correct direct-mode SSRF protection.
10. Request IDs, phase timings, and Prometheus metrics.
11. Stable Go and Python REST clients.
12. Verified adapters for a small supported provider set.

Optional advanced capabilities are:

- Runtime dashboard and JetStream history.
- Redis HA.
- Receipt and object-storage transport.
- Custom worker SDKs.
- Full transport-fingerprint catalogue.

## Claims to Avoid

Do not describe current Straw as:

- A residential or mobile proxy network.
- A managed unblocker.
- A scraping API.
- A browser rendering platform.
- A CAPTCHA solver.
- A geo-guaranteed provider.
- A cookie and browser-session manager.
- A usage and billing platform.
- An automatic high-success retry system.

Always describe the fingerprint catalogue as transport fingerprinting, not browser emulation.

## Defensible Differentiation

Straw can differentiate through the combination of:

- Provider neutrality.
- Credentials isolated at worker edges.
- One normalized routing contract.
- Target-aware policy and provider selection.
- Exact safety controls for direct egress.
- Sticky identity across provider failover.
- Measured provider quality and cost.
- Self-hosting and auditable operation.

The highest-value long-term capability is not another provider-specific knob. It is a trustworthy normalized model that distinguishes:

- Requested routing properties.
- Provider-advertised capabilities.
- Straw-selected effective route.
- Externally verified exit properties.
- Observed success, cost, and latency.

That model would let Straw make provider-neutral routing and failover decisions that individual proxy products cannot make for their customers.
