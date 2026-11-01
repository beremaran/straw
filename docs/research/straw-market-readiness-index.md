# Straw Market Readiness Assessment

Assessment date: 2026-07-28

This document set records the findings and recommendations from comparing Straw with the proxy and managed-unblocking market described in [`proxy-provider-features.md`](proxy-provider-features.md), followed by a static review of the Straw runtime, protocol repositories, and Go and Python SDKs.

No runtime tests were executed as part of this assessment. Findings are based on the checked-out source, tests, workflows, deployment files, and public documentation.

## Documents

| Document | Purpose |
|---|---|
| [`straw-product-market-assessment.md`](straw-product-market-assessment.md) | Product category, architecture, implemented capabilities, market gaps, positioning, and scope recommendations |
| [`straw-security-reliability-findings.md`](straw-security-reliability-findings.md) | Security, reliability, operations, deployment, and release-engineering findings ordered by severity |
| [`straw-api-sdk-findings.md`](straw-api-sdk-findings.md) | REST API, protobuf, Go/Python SDK, package publishing, compatibility, and developer-experience findings |
| [`straw-market-roadmap.md`](straw-market-roadmap.md) | Prioritized remediation, product roadmap, release gates, commercial requirements, and proposed v1 contract |

## Executive Conclusion

Straw should not attempt feature-for-feature parity with Bright Data, Oxylabs, Decodo, Scrape.do, Zyte, or Apify. Those products combine proxy supply, managed anti-bot systems, browser infrastructure, commercial controls, and support operations that are outside Straw's current architecture and declared trust model.

Straw's strongest defensible category is:

> A self-hosted, vendor-neutral egress control plane that gives trusted engineering teams one endpoint for routing traffic across direct workers and external proxy providers, with centralized policy, sticky affinity, failover, transport controls, and operational visibility.

The codebase already has stronger foundations than many pre-1.0 projects:

- Bounded protocol and body handling.
- Distributed Control and Egress architecture.
- Target, pool, country, region, IP-type, and tag routing.
- Sticky worker and provider-session affinity.
- Strong intended SSRF controls.
- Prometheus metrics, health endpoints, runtime administration, and HA support.
- Detailed documentation and explicit protocol compatibility practices.
- Reproducible releases, SBOMs, provenance, image signing, and security scanning.

The immediate problem is not missing browser automation. It is that several security and reliability claims are stronger than the implementation. Runtime snapshot authorization, worker identity, exact destination-policy enforcement, dependency-aware readiness, and worker routing must be corrected before presenting Straw as a production security boundary.

## Recommended Sequence

1. Correct the trust-boundary, readiness, routing, and memory-safety blockers.
2. Stabilize and publish the REST API and Go/Python REST SDKs.
3. Add verified provider adapters, configurable retries, session intelligence, and route/provider usage telemetry.
4. Integrate with Crawlee and Playwright rather than replacing managed browser stacks.
5. Add hosted-service controls only if Straw intentionally adopts a multi-tenant commercial model.

## Highest-Priority Blockers

| Priority | Finding | Primary evidence |
|---|---|---|
| Critical | NATS snapshot messages can bypass durable Admin API authorization | `straw-oss/internal/control/admin.go:268-371` |
| Critical | Worker registration signatures and identities are not verified | `straw-oss/internal/control/worker_registry.go:158-215` |
| Critical | Narrow private CIDR overrides can widen access to an entire private-address class | `straw-oss/internal/control/destination_policy.go:182-190` |
| High | CNAME enforcement fails open and uses a weak resolver path | `straw-oss/internal/egress/execution_error.go:193-212` |
| High | Control can report ready after losing mandatory NATS connectivity | `straw-oss/cmd/control/health.go:23-44` |
| High | Go workers can remain ready after assignment serving or heartbeats fail | `straw-sdk-go/egress/runtime.go:239-283` |
| High | Per-request router construction defeats intended round-robin balancing | `straw-oss/internal/control/dispatch.go:413-436` |
| High | Large receipt request bodies are fully buffered by workers | `straw-sdk-go/egress/bodyref.go:23-86` |
| Resolved | Python worker runtime was not viable against the documented production profile; issue #59 removes it from current source | `sdks/python/straw/egress/runtime.py` before issue #59 |

## Proposed Market Claim

> Straw normalizes policy-controlled egress across direct infrastructure and external proxy providers. It keeps provider credentials at the edge while centralizing routing, sticky affinity, safety controls, failover, and operational visibility.

Until the security blockers are resolved, use the narrower claim:

> Straw is a distributed internal HTTP egress gateway with experimental bring-your-own upstream-proxy routing.
