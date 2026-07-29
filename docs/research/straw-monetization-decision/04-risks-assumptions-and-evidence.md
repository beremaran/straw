# Risks, Assumptions, and Evidence

Date: 2026-07-29

## Executive Summary

- **The recommendation is evidence-informed but not demand-validated.** It is grounded in Straw's architecture, product gaps, provider economics, and commercial constraints; it is not yet supported by customer usage or willingness-to-pay data.
- **The largest near-term risks are trust, routing semantics, and go-to-market focus.** A router that cannot explain validity, cost, session behavior, and verification becomes a thin adapter layer.
- **The largest later-stage risks are commercial.** Resale rights, provider concentration, abuse, fraud, reconciliation, and retry-driven margin loss appear when Straw owns supply.
- **The decision should be revisited after the paid design-partner program.**

## Evidence Classification

### Directly supported

- Straw is designed as a self-hosted egress control plane with one deployment per trust boundary.
- The OSS boundary excludes tenants, accounts, RBAC, billing, quotas, and a mandatory analytics database.
- Straw supports direct egress and configured upstream HTTP CONNECT providers.
- Current internal assessments identify gaps in success semantics, geo verification, browser state, usage controls, provider validation, and production security/reliability.
- Proxy and managed scraping products use heterogeneous pricing and capability models.
- Provider resale can require separate written commercial authorization.

### Strategic inference

- A staged BYOP router is the best near-term monetization path.
- Normalized outcome evidence can become a defensible asset.
- Teams already using multiple providers are the strongest initial customer.
- Dedicated deployments are a better first commercial boundary than shared multi-tenancy.
- A platform subscription is cleaner than bandwidth arbitrage at the current stage.

### Unvalidated hypothesis

- Customers will pay the proposed Team, Scale, or Enterprise price ranges.
- Cross-provider routing will materially improve cost per valid outcome.
- Five to ten design partners can be recruited within 90 days.
- Customers will later prefer unified Straw procurement.
- A 5–10% routing fee will cover marketplace operating costs.
- Cross-customer performance data can be collected in a useful, privacy-preserving way.

## Product Risks

| Risk | Why it matters | Recommended control |
|---|---|---|
| Thin aggregation | Provider adapters and one API are easy to copy | Build outcome verification, route explanations, policies, and learning |
| Ambiguous success | HTTP success is not necessarily a useful page | Let workloads define validity; record transport and outcome separately |
| Incorrect geo claims | Requested country may differ from delivered exit | Add independent verification and surface mismatches |
| Session-breaking failover | Rotation can corrupt logged-in or stateful workflows | Model session continuity, retirement, and escalation explicitly |
| Retry explosion | Extra attempts can erase savings and overload targets | Bound attempts, time, cost, and replay eligibility |
| Lowest-common-denominator API | Raw proxies and managed APIs lose important semantics | Use typed route capabilities and separate managed route types |
| Weak cost estimates | Provider pricing varies by product, bytes, credits, and success | Version cost models and reconcile estimates against invoices |
| Poor cold start | A new target has no outcome history | Use explicit defaults, customer policy, exploration budgets, and safe fallbacks |

## Commercial Risks

| Risk | When it appears | Recommended control |
|---|---|---|
| Provider resale restriction | Unified credits or managed service | Require executed agreements before launch |
| Supplier concentration | A few providers dominate valid outcomes | Track concentration and preserve direct/provider diversity |
| Pay-to-rank conflict | Provider rebates or partnerships | Publish neutral ranking rules; never sell route position |
| Working-capital exposure | Straw prepays provider capacity | Prefer prepaid customer credits and conservative limits |
| Fraud and abuse | Straw becomes supplier of record | Add KYC, acceptable-use enforcement, anomaly detection, and suspension workflows |
| Invoice mismatch | Internal meter differs from provider bill | Reconcile per product and keep auditable rating versions |
| Refund and retry loss | Customer pays for outcomes but Straw pays for failures | Launch outcome pricing only with measured failure distributions |
| Support burden | Target-specific failures become Straw incidents | Scope supported route types and managed SKUs explicitly |

## Trust and Privacy Risks

- Provider credentials are high-value secrets and should remain isolated at the deployment or worker edge where possible.
- Target domains, traffic patterns, and outcome history may reveal sensitive business activity.
- Cross-customer learning should be opt-in and use aggregation, access controls, retention limits, and tenant isolation.
- Hosted routing requires a deliberate multi-tenant security model rather than silently extending the OSS runtime.
- Route explanations and telemetry must not expose credentials, full sensitive URLs, or customer payloads.

The production launch dependencies are tracked in [Straw security and reliability findings](../straw-security-reliability-findings.md).

## Go-to-Market Risks

### The category can sound abstract

“Router for proxy providers” describes mechanism, not value. Lead with lower cost per valid outcome, provider resilience, and the removal of internal routing maintenance.

### The initial market is narrower than a generic proxy API

BYOP is most useful to teams that already have provider complexity. That narrower segment is a benefit during validation because its pain is observable and its baseline is measurable.

### Savings claims can become untrustworthy

Do not advertise a universal savings percentage. Compare against each customer's actual baseline and disclose whether gains came from price, fewer retries, better routing, or less engineering work.

### Free OSS can obscure the paid boundary

The paid product must sell a clearly different operating outcome:

- Managed or enterprise deployment.
- Verified adapters.
- Outcome intelligence and cost policy.
- Organizational controls, support, and SLA.

Avoid withholding essential self-hosted routing solely to manufacture a license boundary.

## Operating Assumptions

The recommendation assumes:

1. Straw remains vendor-neutral.
2. OSS continues to be a credible self-hosted product.
3. The first commercial deployments can be dedicated per customer.
4. Customers can supply provider accounts during the first phase.
5. Straw can measure outcomes without retaining unnecessary sensitive content.
6. Provider cost models can be represented accurately enough for routing.
7. Security and reliability blockers are closed before a broad hosted launch.

If these assumptions fail, the strategy may need to shift toward enterprise-only software, a narrower vertical product, or a non-hosted support model.

## Open Questions

### Demand

- How many teams actively route across two or more providers?
- Which workloads have enough spend and failure cost to support a software subscription?
- Is the primary buying pain savings, reliability, compliance, visibility, or engineering maintenance?

### Product

- Who defines a valid outcome: Straw, the caller, a plugin, or a feedback API?
- How much exploration traffic can the optimizer use safely?
- Which provider capabilities can be normalized without hiding important differences?
- What data can be aggregated across customers without compromising trust?

### Economics

- What is provider cost per attempt and per valid outcome by workload?
- How much cost comes from retries, rendering, residential escalation, and support?
- What supplier discounts and commitments are available?
- What payment, fraud, tax, and refund costs would a credit product introduce?

### Commercial structure

- Which providers permit resale, brokering, or referral under executed agreements?
- Can Straw expose transparent prices while retaining partner economics?
- Will customers accept Straw as supplier of record?
- Does one invoice create enough value to justify marketplace complexity?

## Source Inventory

### Straw sources

- [Straw README and declared boundary](../../straw-oss/README.md)
- [Product and market assessment](../straw-product-market-assessment.md)
- [Market-readiness roadmap](../straw-market-roadmap.md)
- [Security and reliability findings](../straw-security-reliability-findings.md)
- [API and SDK findings](../straw-api-sdk-findings.md)
- [Provider feature inventory](../proxy-provider-features.md)
- [Weighted decision model](decision-model.csv)
- [Canonical analytical artifact](artifact.json)

### External primary sources

- [OpenRouter provider routing](https://openrouter.ai/docs/guides/routing/provider-selection)
- [OpenRouter BYOK](https://openrouter.ai/docs/guides/overview/auth/byok)
- [OpenRouter pricing](https://openrouter.ai/pricing)
- [Bright Data License Agreement](https://brightdata.com/license)
- [Bright Data Solution Partner Program](https://brightdata.com/partners/solution-partner)
- [Bright Data residential proxy pricing](https://brightdata.com/pricing/proxy-network/residential-proxies)
- [Oxylabs pricing](https://oxylabs.io/pricing)
- [Zyte pricing](https://www.zyte.com/pricing/)
- [Scrape.do pricing](https://scrape.do/pricing/)
- [Scrape.do request costs](https://scrape.do/documentation/request-costs/)

Provider pricing and terms change. Re-check them before financial modeling, contracting, or launch.

## Decision Review Trigger

Update these documents after the first 90-day validation cycle or earlier if any of the following occurs:

- A provider offers or refuses material reseller terms.
- Customer interviews contradict the multi-provider ICP.
- The paid beta cannot demonstrate measurable value.
- A narrow managed-outcome use case shows clearly better economics.
- Hosted trust requirements materially change the architecture.
- Retry, fraud, support, or supplier costs invalidate the proposed margin model.
