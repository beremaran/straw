# Straw Monetization Decision

Date: 2026-07-29

## Decision

Build the router business first, using a staged commercial model:

1. Keep Straw OSS free and self-hosted.
2. Sell a paid, dedicated bring-your-own-provider control plane.
3. Add optional unified provider procurement only after demand, routing data, and commercial agreements justify it.
4. Add managed outcome products later only for narrow workloads where Straw can prove superior economics.

The proposed category is:

> Straw is the vendor-neutral control plane for web egress. Bring your providers; Straw decides which route to use, verifies the outcome, and keeps cost and reliability under control.

The core differentiator is not one API for many providers. It is independent routing intelligence that optimizes **cost per valid outcome** across heterogeneous egress providers.

## Documents

- [Monetization decision](01-monetization-decision.md) — the recommendation, comparison, decision model, and reversal conditions.
- [Router USP and business model](02-router-usp-and-business-model.md) — the product promise, differentiation, moat, packaging, pricing, and revenue model.
- [Go-to-market and validation plan](03-go-to-market-and-validation.md) — the initial customer, MVP, provider sequence, 90-day plan, experiments, and stage gates.
- [Risks, assumptions, and evidence](04-risks-assumptions-and-evidence.md) — what is known, what remains hypothetical, operating risks, and source inventory.

## Supporting Artifacts

- [Weighted decision model](decision-model.csv)
- [Canonical analytical artifact](artifact.json)
- [Product and market assessment](../straw-product-market-assessment.md)
- [Market-readiness roadmap](../straw-market-roadmap.md)
- [Security and reliability findings](../straw-security-reliability-findings.md)
- [API and SDK findings](../straw-api-sdk-findings.md)
- [Provider feature inventory](../proxy-provider-features.md)

## Scope

These documents record the monetization findings and recommendations developed on July 29, 2026. They are a strategic decision record, not a revenue forecast. Pricing, willingness to pay, provider discounts, retry economics, and customer demand still require direct validation.
