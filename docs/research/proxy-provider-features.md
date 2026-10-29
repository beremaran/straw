# Proxy Provider Control Surfaces for Scraping and Unblocking

## Executive summary

The public control surfaces of the current proxy market split cleanly into two families. **Raw proxy networks** such as Bright Data, Oxylabs, Decodo, and Apify Proxy expose routing controls directly through usernames, ports, sessions, geotargeting, protocol selection, and dashboard settings. **Managed unblocking / scraping APIs** such as Scrape.do, Zyte API, Decodo Site Unblocker, Bright Data Web Unlocker, and Oxylabs Web Scraper / Unblocker abstract much of proxy routing away and instead expose controls around rendering, anti-bot behavior, headers, cookies, retries, webhooks, parsing, and browser actions. That architectural split is the single biggest determinant of whether a provider feels “low-level and tunable” or “high-success but opinionated.” citeturn9view1turn31search1turn24view0turn17view0turn21view3turn11view0

Based on the documented controls I could verify as of July 27, 2026, **Bright Data** and **Oxylabs** expose the broadest raw-proxy routing surfaces; **Zyte** exposes the richest request-time browser and extraction controls in a single API; **Scrape.do** offers an unusually compact but high-leverage managed-API surface with strong defaults; **Apify** is comparatively narrower at the proxy layer but much stronger when combined with Crawlee session pools, concurrency controls, and browser crawlers; and **Decodo** sits in the middle, offering substantial low-level session and targeting controls in its proxy network plus a higher-level Site Unblocker product for harder targets. This is an inference from public docs and SDK references, not a vendor claim. citeturn1view0turn32view0turn24view0turn17view0turn12view0turn21view1turn21view3

For a technical product manager, the practical takeaway is simple. If your team needs **fine-grained routing and identity controls** because you already own the scraper/browser stack, the strongest fits are Bright Data, Oxylabs, and Decodo. If you need **managed anti-bot handling with fewer knobs to misuse**, Scrape.do and Zyte are stronger defaults. If your organization is standardizing on **cloud-hosted crawling with integrated browser automation and session-aware retries**, Apify is structurally different from the others and often a better fit than a “pure proxy provider.” citeturn9view1turn32view0turn17view0turn24view0turn12view0turn21view3

A second important conclusion is that **documented defaults matter more than raw feature count**. Zyte defaults `ipType`, geolocation, and cookie handling automatically; Scrape.do automatically rotates, retries, fingerprints, and solves CAPTCHAs; Apify defaults to automatic proxy-group selection when not specified; Decodo residential sticky mode defaults to 10 minutes; and Crawlee defaults to `maxRequestRetries: 3`, `maxSessionRotations: 10`, and access checking unless disabled. Those defaults can save large amounts of engineering work, but they also mean some providers have fewer explicit knobs because they are opinionated by design. citeturn25view1turn25view4turn16view0turn11view5turn21view1turn38search0turn38search1turn12view0

## Scope and comparison framework

This report inventories **documented user-facing controls that materially affect proxy behavior**: IP rotation, session persistence, geo-targeting, targeting granularity, protocol/authentication method, retries, timeout and concurrency controls, header/cookie handling, fingerprinting or browser-emulation controls, browser automation hooks, bandwidth or usage caps, telemetry, webhook behavior, and request/response shaping. Where a control is not documented publicly, it is marked **unspecified** rather than inferred.

The comparison is intentionally product-family aware. Several providers publish both a **proxy network** and a **managed unblocker / scraping API**, and the controls live in different places. For example, Bright Data’s raw proxy surface is centered on zone settings, ports, and Proxy Manager fields, while its Web Unlocker surface is more API-like. Oxylabs similarly has raw residential proxy controls on `pr.oxylabs.io` and managed controls in Web Scraper / Web Unblocker. Decodo splits between `gate.decodo.com` backconnect proxies and `unblock.decodo.com` Site Unblocker. Zyte collapses most behavior into a single API and proxy mode bridge. citeturn9view1turn35search17turn32view0turn31search1turn21view3turn24view0turn24view1

```mermaid
flowchart LR
    A[Client code] --> B{Control layer}
    B --> C[Raw proxy network]
    B --> D[Managed unblocking or scraping API]

    C --> C1[IP rotation]
    C --> C2[Session stickiness]
    C --> C3[Geo ASN OS targeting]
    C --> C4[Protocol and auth]

    D --> D1[Headers and cookies]
    D --> D2[Retries and timeouts]
    D --> D3[Rendering and actions]
    D --> D4[Parsing screenshots webhooks]

    C --> E[Bright Data / Oxylabs / Decodo / Apify Proxy]
    D --> F[Scrape.do / Zyte / Decodo Site Unblocker / Bright Data Unlocker / Oxylabs Scraper APIs]
```

The diagram above is a synthesis of the provider documentation rather than a vendor artifact. It reflects the way the public APIs are actually organized in the docs and SDKs. citeturn9view1turn32view0turn17view0turn21view3turn24view0turn11view0

## Feature matrix

The table below compares the six providers covered in depth. **Basic** means the capability is exposed, but with limited configurability. **Advanced** means there are several documented knobs or targeting dimensions. **Enterprise** means the provider combines broad control with multiple access surfaces or deep operational controls. “Unique controls” identifies the most differentiating public levers.

| Provider | Core model | Routing controls | Header / cookie controls | Browser / rendering controls | Retry / session management | Metrics / usage controls | Overall maturity | Unique controls |
|---|---|---|---|---|---|---|---|---|
| Bright Data | Raw proxy + unlocker + Proxy Manager | Enterprise | Advanced | Advanced | Enterprise | Enterprise | Enterprise | Proxy Manager port-level fields like `dns`, `route_err`, `pool_size`, `multiply_ips`, `bw_limit`, `timezone`, `resolution`, `webrtc` |
| Oxylabs | Raw proxy + scraper APIs | Enterprise | Basic to Advanced | Advanced in scraper APIs | Advanced | Advanced | Enterprise | OS filtering, IPv4/IPv6 selection, unlimited concurrent residential sessions, sticky/session port model |
| Apify | Proxy + SDK/cloud crawler stack | Advanced | Basic at proxy layer; advanced via Crawlee sessions | Advanced via Crawlee / puppeteer / playwright | Enterprise in SDK | Advanced | Advanced | `ProxyConfiguration`, `tieredProxyUrls`, SessionPool, per-request retry/session rotation orchestration |
| Scrape.do | Managed scraping / unblocking API | Advanced but opinionated | Advanced | Advanced | Advanced | Advanced | Advanced | Compact single-endpoint API with automatic retry/fingerprint/CAPTCHA handling and `playWithBrowser` action list |
| Decodo | Raw proxy + Site Unblocker | Advanced | Advanced in Site Unblocker | Advanced in Site Unblocker | Advanced | Advanced | Advanced | `sessionduration` up to 1440 minutes, dual pricing for Site Unblocker, strong dashboard endpoint generation |
| Zyte | Unified API + proxy mode | Advanced but mostly automatic | Advanced | Enterprise | Enterprise | Advanced | Enterprise | Automatic `ipType` / geolocation choice by default, server-managed sessions, browser actions + network capture in one API |

This matrix is synthesized from the provider documentation and SDK references detailed below. It is based on documented public controls rather than vendor marketing copy alone. citeturn9view1turn32view0turn11view0turn17view0turn21view1turn21view3turn24view0turn24view1

## Provider control inventories

### Bright Data

Bright Data’s public control surface is the broadest in this review if you include **raw proxy parameters**, **zone security settings**, **Proxy Manager port configuration**, and **unlocker/API access**. The trade-off is complexity: a significant fraction of Bright Data’s “knobs” are not request query parameters but zone-level or port-level settings that sit in the dashboard or Proxy Manager API. citeturn1view0turn9view1turn33search2turn35search1

| Control area | Public surface and names | Defaults / options / ranges | Access path | Evidence |
|---|---|---|---|---|
| Authentication | Native proxy `username` / `password`; API key / bearer token; IP allowlist | API access uses bearer token; native access uses proxy credentials; allowlisting configured per zone | Dashboard, Account Management API, native proxy auth | citeturn35search1turn33search0turn33search2 |
| Raw proxy request parameters | Username parameters include `country`, `city`, `state`, `zip`, `asn`, `session`, `dns`, `raw`, `direct`, `debug`, `route_err` | `dns`: `local` or `remote`; others documented as request selectors; if not documented, default is unspecified | Native proxy username / request format | citeturn1view0 |
| Proxy protocol / chaining | `proxy_connection_type`, `super_proxy`, `ext_proxies`, `ext_proxy_username`, `ext_proxy_password`, `ext_proxy_port` | `proxy_connection_type`: `http`, `https`, `socks`; external vendor proxies accepted as `[username:password@]ip[:port]` | Proxy Manager API / dashboard port config | citeturn9view1 |
| Rotation and stickiness | `session`, `sticky_ip`, `pool_size`, `rotate_session`, `multiply_ips`, `multiply_vips` | `session` is a string; `sticky_ip` boolean; `pool_size` integer; defaults generally unspecified in API reference | Proxy Manager API / dashboard; raw proxies also support `session` | citeturn9view1turn1view0 |
| Geo and network targeting | `country`, `state`, `city`, `asn`, `ip`, `vip`, `os` | Country/state/city/ASN locate peers; `vip` maps to gIP; `os` targets peer OS | Proxy Manager API / dashboard and raw proxy username fields | citeturn9view1turn1view0 |
| DNS and reverse lookup | `dns`, `reverse_lookup_dns`, `reverse_lookup_file`, `reverse_lookup_values` | `dns`: `local` / `remote`; reverse lookup fields documented, defaults unspecified | Proxy Manager API / dashboard | citeturn9view1 |
| Rate / retry / failover | `proxy_retry`, `throttle`, `route_err`, `max_ban_retries` | `proxy_retry` integer; `throttle` integer; `route_err` determines whether errors block or fallback; defaults unspecified | Proxy Manager API / dashboard | citeturn9view1 |
| Headers and identity surface | `override_headers`, `headers[]`, `ua`, `timezone`, `resolution`, `webrtc`, `insecure` | `ua` documented as “Unblocker Mobile UA”; `timezone` string; `resolution` string; `webrtc` browser behavior; `insecure` boolean for SSL analyzing to insecure hosts | Proxy Manager API / dashboard | citeturn9view1turn34search2turn34search6 |
| Logging / debug / access metadata | `debug`, `lpm_auth`, allowlist / denylist IPs and domains | `debug`: `full` or `none`; IP/domain allowlist-denylist set via dashboard or API | Proxy Manager API, dashboard, security settings | citeturn9view1turn33search2turn34search9 |
| Timeouts and socket behavior | `socket_inactivity_timeout` | Integer; default unspecified | Proxy Manager API / dashboard | citeturn9view1 |
| Bandwidth / pricing guardrails | `bw_limit.days`, `bw_limit.bytes`, `bw_limit.renewable` | `renewable` default `true`; limit renews per period or stops after last day | Proxy Manager API / dashboard | citeturn34search2turn34search6 |
| Remote management / access restriction | Remote Proxy Manager access: allowlist IPs, token authentication, permission by email | Three documented workflows for securing access | Proxy Manager / dashboard | citeturn35search12 |
| Unlocker-style API | `POST /request` with bearer token; zone, URL, format, method, country and more | API key auth; exact control set varies by product zone | REST API | citeturn35search1turn35search17turn35search20 |

**Analytical take:** Bright Data is strongest when a team wants to compose behavior out of security, pool, transport, and browser-emulation settings. It is also the only provider in this set whose public docs expose such a large number of **port-level operational fields**. The downside is that defaults are often less explicit than in API-first products, so teams should assume more validation work during rollout. citeturn9view1turn33search2turn35search12

### Oxylabs

Oxylabs exposes a classic enterprise proxy-network model: a central gateway, explicit session and geo selectors, protocol choice, authentication choice, and substantial targeting depth. The public raw-proxy controls are broader than Apify’s and more traditional than Zyte’s. The managed scraper products then add higher-level controls like rendering and parser selection. citeturn32view0turn31search1turn31search2

| Control area | Public surface and names | Defaults / options / ranges | Access path | Evidence |
|---|---|---|---|---|
| Authentication | Username/password with mandatory `customer-` prefix; IP whitelisting | Whitelisted IPs do not require login params | Native proxy auth, dashboard, endpoint generator | citeturn32view0turn39search1turn39search14 |
| Core endpoint / ports | `pr.oxylabs.io:7777` for rotating residential; sticky sessions via port range `10000-100000` | `7777` rotates every request; sticky behavior on high ports | Native proxy | citeturn32view0 |
| Protocols | HTTP, HTTPS, SOCKS5; Oxylabs repo also notes HTTP/3 with custom implementations | SOCKS5 supports TCP and UDP in repo examples; HTTP/3 noted as custom implementation territory | Native proxy | citeturn32view0 |
| Rotation and sticky sessions | Per-request rotation; sticky sessions; `sessid`; `sesstime` | Session control docs state `sesstime` extends beyond the default 10 minutes; repo says sticky sessions can be kept up to 24 hours | Username params / session-control docs | citeturn31search2turn32view0 |
| Geo targeting | Country, state, city, ZIP, ASN | Precise targeting down to state/city/ASN; ZIP/state/city availability depends on location and product | Username params / endpoint generator / docs | citeturn32view0turn39search3turn39search11 |
| Fingerprint-related filtering | OS / platform selection, IPv4 / IPv6 selection | Supported platforms: Android, iOS, Windows, macOS, Linux; IP version selection documented as IPv4 / IPv6 | Username params and docs | citeturn32view0 |
| Concurrency | Unlimited concurrent sessions on residential plans | Explicitly marketed and documented on pricing/product pages | Product / pricing pages | citeturn32view0turn40search1turn40search4 |
| Dashboard controls | Manage sub-users, track traffic usage, generate endpoints | Defaults unspecified; management exposed centrally in dashboard | Dashboard / public API | citeturn32view0turn39search12 |
| Scraper API controls | `geo_location`, `user_agent_type`, `parse`, `render` and additional request options | Product page documents these as optional parameters; exact allowed sets vary by API | Web Scraper API | citeturn31search1 |
| Cost / usage model | GB-based for residential; ISP products have usage-linked concurrent-session behavior on pricing FAQ | Residential: unlimited concurrent sessions; ISP pricing FAQ ties available concurrent sessions to per-proxy monthly usage bands | Pricing pages | citeturn40search1turn40search7 |

**Analytical take:** Oxylabs is strongest where a team wants **enterprise raw-proxy predictability**: one gateway, clear session semantics, strong geo targeting, OS/IP-version selection, and large concurrency. Its documentation is less “SDK-native” than Apify’s and less behavior-rich than Zyte’s, but for teams that already have a scraper/browser stack, that is often an advantage. citeturn32view0turn31search2turn40search1

### Apify

Apify’s proxy layer is narrower than Bright Data or Oxylabs, but Apify becomes much more powerful when evaluated as a **proxy-plus-crawler-runtime**. The key controls are split between Apify Proxy and Crawlee. That means some controls the user experiences as “proxy behavior” actually live in session pools, retry logic, crawler concurrency, and tiered fallback policies. citeturn11view0turn12view0turn38search2turn13search0

| Control area | Public surface and names | Defaults / options / ranges | Access path | Evidence |
|---|---|---|---|---|
| Authentication and endpoint | Username parameters against `proxy.apify.com:8000`; password from environment / API / console | Proxy password defaults from `APIFY_PROXY_PASSWORD` in platform contexts | Native proxy auth, SDK init | citeturn11view1turn11view5turn12view1 |
| Proxy groups | `groups` username parameter; SDK `groups` / `groups=['RESIDENTIAL']` | If not provided, proxy selects groups automatically; datacenter can use `auto`; residential uses `RESIDENTIAL`; SERP uses `GOOGLE_SERP` | Username, JS SDK, Python SDK, proxy dashboard | citeturn11view0turn11view1turn13search3turn14search9 |
| Geotargeting | `country` in username; JS `countryCode`; Python `country_code`; US state targeting via `subdivisionCode` / `subdivision_code` | If omitted, all available countries may be used; US state targeting only for `US_XX` / subdivision fields | Username, JS SDK, Python SDK | citeturn11view0turn11view1turn11view5 |
| Session persistence | Username `session`; SDK `sessionId` / `session_id`; `newUrl(sessionId)` / `new_proxy_info(session_id)` | Session IDs max 50 chars of `[0-9a-zA-Z._~]`; no session means randomly assigned proxy | Username, JS SDK, Python SDK | citeturn11view0turn12view0turn12view1 |
| Custom proxy sources | `proxyUrls`, `newUrlFunction`, `new_url_function`, `tieredProxyUrls`, `tiered_proxy_urls` | Rotates static list; custom function decides URL; tiered list supports hierarchical fallback | JS SDK, Python SDK, Crawlee | citeturn12view1turn13search0turn13search1 |
| Access checking | `initialize({ checkAccess })`; `checkAccess` can be set `false` | Default is effectively `true` unless disabled | JS SDK / Actor helper | citeturn11view3turn13search4 |
| Proxy inspection | `newProxyInfo`, `new_proxy_info`, `proxyInfo` object in crawler handlers | Returns host, port, username, password, sessionId, groups, countryCode, proxyTier where relevant | JS SDK, Python SDK, Crawlers | citeturn11view2turn11view5turn12view0turn12view1 |
| Concurrency | `minConcurrency`, `maxConcurrency`, `autoscaledPoolOptions` | Scale-up automatic; explicit warning that too-high values can crash or slow crawlers | Crawlee / browser crawlers | citeturn37search2turn37search6turn37search14 |
| Retry and session rotation | `maxRequestRetries` default `3`; `maxSessionRotations` default `10`; per-request `maxRetries` | Session rotations do not count toward request retries | Crawlee / requests | citeturn38search0turn38search1turn38search4turn38search5 |
| Session pool and cookie affinity | `useSessionPool`; SessionPool stores cookies/auth tied to IPs | SessionPool removes blocked sessions and helps keep cookies/headers bound to an IP | Crawlee / SDK | citeturn38search2turn38search9turn38search16 |
| Browser automation integration | `PuppeteerCrawler`, `PlaywrightCrawler`, `proxyConfiguration` | Proxy can be injected into browser crawlers directly | Crawlee / Apify SDK | citeturn37search2turn38search18turn14search18 |
| Provider limitation worth noting | Free plan includes Apify Proxy but only inside the platform, not external clients | Publicly documented plan limitation | Pricing | citeturn41search1 |

**Analytical take:** Apify is the most convincing option when “proxy control” means **session-aware crawling behavior**, not just routing headers. The lower-level proxy surface is intentionally small: groups, country, session, endpoint choice. The richer knobs live in Crawlee, where they become part of a complete anti-blocking control plane. citeturn11view0turn12view0turn38search2turn38search21

### Scrape.do

Scrape.do exposes one of the cleanest managed scraping control surfaces in the market. Instead of asking the user to manage sessions, retries, TLS fingerprints, and CAPTCHA solvers separately, it compresses them into a single request model and a well-documented parameter table. That makes it highly productive, but less suitable if you want transparent low-level proxy behavior. citeturn17view0turn16view1

| Control area | Public surface and names | Defaults / options / ranges | Access path | Evidence |
|---|---|---|---|---|
| Core endpoint and auth | API mode at `https://api.scrape.do/`; async jobs at `POST https://q.scrape.do/api/v1/jobs`; `token` or `X-Token` | Token generated in dashboard | Dashboard, API mode, async API | citeturn17view0turn16view1 |
| Proxy mode | `proxy.scrape.do:8080`, username = token, password = encoded parameters | Supports HTTP or HTTPS proxy usage; all API params may be passed in password string; `customHeaders=true` by default in proxy mode | Proxy mode | citeturn19search0 |
| Proxy pool selection | `super`, `geoCode`, `regionalGeoCode`, `sessionId`, `device` | `super=false` default; `geoCode` default empty; `device=desktop` default | API mode / async API / proxy mode | citeturn17view0turn16view1 |
| Header handling | `customHeaders`, `extraHeaders`, `forwardHeaders` | All default `false`; `extraHeaders` uses `Sd-` prefixed headers; `forwardHeaders=true` uses only user headers | API mode / proxy mode | citeturn17view0turn18search1turn18search4turn18search6turn18search8 |
| Cookies | `setCookies`, `pureCookies` | `pureCookies=false`; `setCookies` may not be combined with header mode in some cases | API mode / async API | citeturn17view0turn16view1turn18search2 |
| Redirect and transport behavior | `disableRedirection`, `transparentResponse`, `returnJSON`, `showFrames`, `showWebsocketRequests` | All default `false`; `showFrames` and `showWebsocketRequests` require `render=true` and `returnJSON=true` | API mode / async API | citeturn17view0turn16view1 |
| Timeouts and retries | `timeout=60000`, `retryTimeout=15000`, `disableRetry=false` | `retryTimeout` not working with `render=true`; automatic retries otherwise enabled | API mode / async API | citeturn17view0turn16view1 |
| Rendering and page-load controls | `render=false`, `waitUntil=domcontentloaded`, `customWait=0`, `waitSelector`, `width=1920`, `height=1080`, `blockResources=true` | Defaults explicitly documented | API mode / async API | citeturn17view0turn16view1 |
| Screenshots and browser actions | `screenShot=false`, `fullScreenShot=false`, `particularScreenShot`, `playWithBrowser` | `playWithBrowser` executes ordered actions; documented actions include Click, Wait, Wait Selector, Scroll, Fill, Execute, Screenshot, WaitForRequestCompletion | API mode | citeturn17view0turn18search3turn18search7 |
| Output shaping | `output=raw|markdown` | Default `raw`; markdown explicitly aimed at LLM-friendly use | API mode / async API | citeturn17view0turn16view1 |
| Webhooks and async orchestration | `WebhookURL`, `WebhookHeaders` | Async API runs in separate concurrency pool | Async API | citeturn16view1turn19search4 |
| Managed anti-bot behavior | Automatic proxy rotation, TLS/header mimicry, CAPTCHA handling, retries | User does not toggle these individually except through higher-level request parameters | Provider-managed | citeturn16view0 |
| Plan and concurrency controls | Main API concurrency depends on plan; Async API gets a separate 30% pool | Free/Hobby 5, Pro 15, Business 40, Advanced 200 main concurrency; async pool separate | Pricing / docs | citeturn16view0turn19search4 |

**Analytical take:** Scrape.do is unusually strong for teams that want a **thin client and fat provider**. Most of the difficult anti-bot controls are implicit and managed by the service, while the user-facing knobs mostly shape request identity, rendering behavior, and output. That is excellent for velocity, but weaker if you need auditable low-level routing semantics or deterministic proxy assignment beyond `sessionId`, `super`, and geo selectors. citeturn16view0turn19search0

### Decodo

Decodo combines a classic backconnect residential proxy network with a newer higher-level Site Unblocker product. Its strongest differentiator is **session-duration control**: the public docs explicitly allow custom sticky duration values from 1 minute to 24 hours for residential and mobile proxies. citeturn21view1turn22search7

| Control area | Public surface and names | Defaults / options / ranges | Access path | Evidence |
|---|---|---|---|---|
| Core residential endpoint | `gate.decodo.com:7000` | Backconnect entry node for residential parameterized access | Native proxy / dashboard endpoint generator | citeturn22search7turn21view1 |
| Authentication | Username/password or whitelisted IP | Both methods documented; whitelisted-IP method can also carry session parameters in hostnames when relevant | Native proxy / dashboard | citeturn22search7turn21view1 |
| Rotation and sticky sessions | `session`, sticky vs rotating modes, `sessionduration` | Default sticky session time `10` minutes; dashboard presets `1`, `10`, `30`, `60` minutes; custom integer `1-1440` minutes | Dashboard, username params, whitelisted IP form | citeturn21view1turn20search4 |
| Geo targeting | `country`, `state`, `city`, `continent`, `zip code`, `asn` | ZIP only for USA; ASN cannot be combined with city/state/continent/ZIP targeting | Username params / dashboard setup | citeturn20search0turn21view2 |
| Protocols | Endpoint:port, HTTP, HTTPS, SOCKS5 | SOCKS5 sticky use requires `session`; some products also document `socks5h` for proxy-side DNS | Native proxy / integration guides | citeturn22search1turn21view5turn22search3turn22search4 |
| Static / dedicated port behavior | ISP/static products use `isp.decodo.com:10000` for rotating; `10001-63000` for static sessions; dedicated datacenter uses rotating port `10000` | Product-dependent | Native proxy / dashboard | citeturn22search6turn20search12 |
| Site Unblocker endpoint | `unblock.decodo.com:60000` | Proxy-like endpoint with generated username/password and dashboard playground | Site Unblocker | citeturn21view3 |
| Site Unblocker request controls | URL, JS rendering on/off, location, `locale`, headers, forced headers/cookies, `session_id`, HTTP method, custom status codes, cookies, request body, markdown | `session_id` keeps same proxy connection up to 10 minutes; forcing headers/cookies may reduce success and failed forced-header requests are still charged | Dashboard playground / Site Unblocker request surface | citeturn21view3turn21view4 |
| Dashboard endpoint generation | Proxy setup page lets users select sticky duration and protocol formats | Explicit dashboard workflow documented | Dashboard | citeturn21view1turn22search1 |
| SDK / API | Web Scraping API has parameter overview and official TypeScript SDK org presence | Public docs show API parameters; SDK shape for proxy products is otherwise unspecified | Web Scraping API / GitHub org | citeturn20search2turn22search17 |
| Pricing-related switches | Site Unblocker supports Pay/GB and Pay/Req plans | Choice of billing model is a first-order product decision | Pricing / Site Unblocker docs | citeturn21view3turn40search2turn40search11 |

**Analytical take:** Decodo’s proxy controls are more operationally explicit than Scrape.do’s and simpler than Bright Data’s. For teams that care about **sticky-session tunability** and straightforward backconnect semantics, it is one of the easiest products to reason about. Its Site Unblocker then gives a migration path for hard targets without forcing a full provider change. citeturn21view1turn21view3

### Zyte

Zyte is the most API-centric provider in this comparison. Its design assumption is that users should not normally tune every proxy attribute manually. Instead, Zyte exposes higher-level request fields and lets the service choose anti-ban tactics, including geolocation and IP type, unless the user overrides them. That produces a very rich API surface and a comparatively thin raw-proxy surface. citeturn24view0turn24view2turn24view1

| Control area | Public surface and names | Defaults / options / ranges | Access path | Evidence |
|---|---|---|---|---|
| Core API and auth | `POST https://api.zyte.com/v1/extract`; Basic auth uses API key as username and empty password | Required on every request | HTTP API | citeturn24view0 |
| Proxy bridge | Proxy mode at `api.zyte.com:8011`; HTTPS proxy interface at `api.zyte.com:8014` | Main endpoint handles both HTTP and HTTPS targets; CA certificate required for HTTPS proxy interface | Proxy mode | citeturn24view1turn27view3 |
| Geolocation and IP type | `geolocation`, `ipType` | `ipType`: `datacenter` / `residential`; if omitted, Zyte chooses the IP type and geolocation that best avoids bans / locale problems | HTTP API; proxy headers `Zyte-Geolocation`, `Zyte-IPType` | citeturn25view1turn25view0turn27view0 |
| Request headers | `requestHeaders.referer` for browser requests; `customHttpRequestHeaders[]` for HTTP requests | Browser `requestHeaders` currently only supports `Referer`; custom HTTP header array up to 200 items | HTTP API | citeturn26view0 |
| Cookies | `cookieManagement`, `requestCookies[]`, `responseCookies` | `cookieManagement` default `auto`, enum `auto` / `discard`; `requestCookies` up to 100 items | HTTP API | citeturn25view4turn26view2 |
| Browser outputs | `browserHtml`, `screenshot`, `screenshotOptions.format`, `screenshotOptions.fullPage` | `browserHtml=false`, `screenshot=false`; screenshot format `png` / `jpeg`, default `jpeg`; `fullPage=false` | HTTP API | citeturn25view3 |
| Browser actions | `actions[]` with `click`, `doubleClick`, `evaluate`, `goto`, `hide`, `hover`, `interaction`, `keyPress`, `reload`, `scrollBottom`, `scrollTo`, `searchKeyword`, `select`, `setLocation`, `type`, `waitForNavigation`, `waitForRequest`, `waitForResponse`, `waitForSelector`, `waitForTimeout` | `onError`: `continue` or `return`, default `return`; click navigation timeout `0-20` sec, default `0` | HTTP API | citeturn25view5turn26view2 |
| Sessions | Client-managed `session.id`; server-managed `sessionContext` + `sessionContextParameters` | Client-managed sessions expire after 15 min from creation, 2 min idle, or 3 consecutive bans; expired sessions cannot be reused for 5-10 min; server-managed sessions expire after 4 hours or 3 bans | HTTP API; proxy header `Zyte-Session-ID` for proxy mode | citeturn25view2turn24view2turn28view1 |
| Network capture | `networkCapture[]` filters with `filterType=url`, `matchType=startsWith|endsWith|contains|exact`, max 10 responses and 5 MiB total bodies | `matchType` default `contains`; up to 10 captured responses | HTTP API | citeturn26view2 |
| Device emulation | `device=desktop|mobile` | Default desktop emulation | HTTP API and proxy header `Zyte-Device` | citeturn26view2turn27view4 |
| Tags and job tracking | `tags`, `jobId`; proxy header `Zyte-Tags`, `Zyte-JobId` | `Zyte-Tags` must be valid ASCII below 512 bytes in proxy mode | HTTP API and proxy mode | citeturn26view0turn27view0turn28view0 |
| Redirect behavior | Redirects followed by default; disable with `Zyte-Disable-Follow-Redirect` in proxy mode | Explicit default follow behavior | Proxy mode | citeturn24view2turn27view5 |
| Header override caveat | `Zyte-Override-Headers` required to override auto `Accept`, `Accept-Encoding`, `User-Agent` headers | Overriding these may break ban avoidance | Proxy mode | citeturn28view0 |
| Unsupported / absent in proxy mode | No screenshots, browser actions, network capture, automatic extraction, or server-managed sessions in proxy mode | These features require HTTP API, not proxy mode | Proxy mode comparison matrix | citeturn24view1turn28view4 |

**Analytical take:** Zyte is ideal when you want **one API call to own routing, ban handling, rendering, extraction, and session management**. It is weaker if your procurement or platform strategy requires a conventional proxy pool with large numbers of explicit peer-selection knobs. Zyte intentionally pushes users toward “declare outcome, not route.” citeturn24view0turn24view2

## Implementation guidance and recommended defaults

The recommendations below are product-management recommendations, not vendor defaults. They are grounded in the documented control surfaces above and tuned for typical scraping patterns.

### High-throughput collection

Use **per-request rotation** unless the target requires account continuity, cart continuity, or multi-step navigation. On the raw-proxy providers, that means no sticky session or using rotating ports (`7777` on Oxylabs residential, no `session` on Apify Proxy, non-sticky mode on Decodo, Bright Data zones/presets tuned for rotation). On API-centric providers, minimize rendering and browser behaviors because render, screenshots, and actions tend to consume more credits, bytes, or provider-side resources. Scrape.do explicitly defaults `render=false` and blocks static resources by default; Zyte lets you keep to HTTP-body extraction where possible; Oxylabs and Bright Data both price raw residential mostly by GB, so unnecessary browser artifacts add cost quickly. citeturn17view0turn32view0turn11view0turn21view1turn41search0turn40search1turn23search5

Recommended baseline:
- **Bright Data / Oxylabs / Decodo raw proxies:** rotating mode, country-only targeting, no city/state unless required, no forced header overrides, and DNS resolved on the side that best matches your stack requirements. citeturn1view0turn9view1turn32view0turn21view2
- **Apify/Crawlee:** `maxRequestRetries=3` and `maxSessionRotations=10` are reasonable starting defaults because they are also Crawlee’s documented defaults; let AutoscaledPool scale concurrency unless you already profiled memory/CPU. citeturn38search0turn38search1turn37search6
- **Scrape.do / Zyte / Decodo Site Unblocker:** keep rendering off unless a page is demonstrably JavaScript-dependent; only add screenshots/network capture when debugging. citeturn17view0turn24view1turn21view3

### Stealth and anti-bot evasion

Prefer providers that control more of the full browser/request surface. Scrape.do explicitly states it manages TLS and HTTP fingerprinting and solves CAPTCHAs automatically. Zyte improves on its own older Smart Proxy Manager by using an actual browser when needed and supports browser actions and server-managed sessions. Bright Data exposes browser-shaping controls like `timezone`, `resolution`, `webrtc`, and UA-related toggles in Proxy Manager. Oxylabs exposes OS filtering and IP-version selection, which is useful when you need your network identity to align with your browser fingerprint. citeturn16view0turn24view2turn9view1turn32view0

Recommended baseline:
- Do **not** override `User-Agent`, `Accept`, and similar core headers unless the provider documents a safe override path. Zyte explicitly warns this can break ban avoidance; Decodo warns forced headers can reduce success and still be billable; Scrape.do distinguishes between additive and full-forward header modes for similar reasons. citeturn28view0turn21view4turn18search4
- For browser-based collectors, keep session cookies tied to IP/session entities. Crawlee SessionPool exists for exactly this reason; Zyte, Scrape.do, and Decodo all document cookie/session controls that make this coupling possible. citeturn38search2turn26view2turn17view0turn21view3

### Geo-specific collection

Start with **country-level targeting**, then only increase granularity if the target demonstrably localizes by state, city, ASN, or ZIP. City/ASN/state targeting often reduces available pool size, which can worsen ban rates or latency. Oxylabs, Bright Data, and Decodo all support increasingly specific selectors; Apify supports country and US state; Zyte prefers letting the system choose by default unless you know the target needs a forced country. citeturn32view0turn9view1turn21view2turn11view1turn24view2turn25view0

Recommended baseline:
- Country only for catalog, price, and SERP coverage.
- State or city only for genuinely region-locked inventory or legal-compliance checks.
- ASN selection only if the target behaves differently by carrier / network and you have evidence the reduced pool size is worth it. Decodo explicitly prohibits mixing ASN with city/state/continent/ZIP in the same request. citeturn20search0turn21view2

### Session-based flows

For login flows, carts, or paginated actions that expect a consistent IP, keep sessions short and purposeful. Decodo defaults to 10-minute stickiness and allows up to 24 hours; Oxylabs exposes sticky sessions and extended session control; Apify session IDs are lightweight and work well with SessionPool; Zyte client-managed sessions expire after fixed ban/time thresholds; Site Unblocker and Scrape.do both expose session IDs to hold the same upstream identity. citeturn21view1turn31search2turn12view0turn25view2turn16view1turn21view3

Recommended baseline:
- Start with **10–30 minute** session windows, not 24-hour sessions, unless you truly need prolonged continuity.
- Rotate the session immediately after a login/account action completes or when geo requirements change.
- In browser stacks, persist cookies per session and retire sessions aggressively on ban signals. Apify/Crawlee’s SessionPool is particularly well-suited to this model. citeturn21view1turn38search2turn38search9

## Pricing controls and how they affect design choices

The most important pricing distinction is **per-GB vs per-request vs mixed consumption**. Bright Data residential is sold primarily per GB, while Bright Data also sells higher-level APIs per request tiers. Oxylabs residential is GB-based and emphasizes unlimited concurrent sessions. Decodo Site Unblocker explicitly offers **Pay/GB and Pay/Req** plans. Scrape.do charges in credits that vary by request complexity and only charges on documented success classes. Zyte notes additional usage-based costs for advanced features, and Apify’s free plan includes proxy only for on-platform use. citeturn41search0turn41search3turn40search1turn40search2turn16view0turn23search5turn41search1

| Provider | Pricing-related control or limit | Design implication |
|---|---|---|
| Bright Data | `bw_limit` on Proxy Manager ports; residential priced per GB; static products priced per IP | Use bandwidth limits to prevent runaway spend in shared environments; avoid screenshots/rendering when bytes matter; prefer static/IP-priced products for account workflows with low bandwidth per identity |
| Oxylabs | Residential GB billing with unlimited concurrent sessions; some ISP concurrency behavior tied to monthly per-IP usage | High concurrency is cheap in connection terms but not in transferred data; set aggressive response-size discipline and avoid unneeded browser rendering |
| Apify | Proxy free on-platform only in free tier; platform economics include compute + proxy + actor design | If you already run on Apify, proxy is operationally convenient; if you need external direct proxy usage, pricing and plan eligibility become gating factors |
| Scrape.do | Credits vary by request type; concurrency depends on plan; only specific response classes are billable | Push as much success detection and request simplification into the provider as possible; use async pool for burst shaping |
| Decodo | Site Unblocker offers Pay/GB and Pay/Req; proxy products mix GB and IP models | Choose Pay/Req when payload size is small but anti-bot complexity is high; choose Pay/GB for larger page/data payloads |
| Zyte | Advanced features may incur additional usage-based costs | Use `httpResponseBody` / extraction-only modes where possible; reserve screenshots, browser actions, and richer rendering paths for targets that truly need them |

The practical rule is this: on **GB-based products**, optimize bytes; on **per-request or credit products**, optimize request success and avoid retries/rendering that inflate effective request count; on **IP-priced products**, optimize session longevity and identity reuse because the marginal cost driver is the number of IPs, not transfer volume. citeturn34search2turn40search1turn16view0turn40search2turn41search3turn40search7

## Undocumented, stale, and community-reported issues

A recurring risk in this market is **documentation drift across surfaces**. Decodo’s official GitHub README still states sticky sessions “up to 60 minutes,” while the current help center documents `sessionduration` values up to 1440 minutes, with a default sticky time of 10 minutes. For product evaluation, the current help center should be treated as the authoritative source, and the GitHub repo as stale marketing/developer collateral. citeturn22search12turn21view1

Apify/Crawlee has a real-world nuance that matters for PMs evaluating “retry on block” claims. A 2025 issue reports that `retryOnBlocked: true` behaved differently between `CheerioCrawler` and `PlaywrightCrawler`, with `CheerioCrawler` accepting a `403` as a correct result in that case, while `PlaywrightCrawler` retried. This is not a reason to reject Apify, but it is a reminder that **runtime behavior in the SDK stack can diverge from conceptual retry semantics** and should be validated per crawler type. citeturn38search7

Crawlee’s `tieredProxyUrls` is another version-sensitive feature. The changelog shows it was added in 2024, so teams reading older blog posts, sample code, or installers can easily get mismatched expectations about proxy-tier fallbacks. In other words, with Apify you must version-pin docs and SDKs more carefully than with simpler proxy-only vendors. citeturn13search10turn13search11

Bright Data also shows evidence of configuration drift over time. Its release notes state that the rarely used “Cache proxy” option was removed from zone settings in 2025. Any internal runbooks or third-party tutorials that still mention it are outdated. In Bright Data specifically, this matters because the product has multiple historical control planes: zone settings, Proxy Manager, raw proxy username parameters, and newer API products. citeturn35search14turn9view1

Zyte’s proxy mode is intentionally not feature-equivalent with the HTTP API. The docs explicitly say proxy mode lacks screenshots, browser actions, network capture, automatic extraction, and server-managed sessions, and also warn that proxy mode is not optimized for browser automation tools. For migrations, that means “it works as a drop-in proxy” is true only if you do not rely on the richer HTTP API features. citeturn24view1turn28view4turn27view5

Scrape.do’s proxy mode has a separate operational caveat: the client environment must trust the Scrape.do CA certificate or disable SSL verification, because proxy mode upgrades and forwards requests in a way that otherwise creates certificate issues on HTTPS verification. That is an implementation risk many teams miss during pilot testing. citeturn19search0

Overall, the least risky way to evaluate any provider is to treat **public docs as primary, current changelogs as tie-breakers, and GitHub/community evidence as a way to detect drift, edge cases, and rollout risk** rather than as authoritative product specification. citeturn21view1turn22search12turn38search7turn35search14
