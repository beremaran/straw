# Router Go-to-Market and Validation Plan

Date: 2026-07-29

## Executive Summary

- **Start narrowly:** teams already using at least two proxy or scraping providers and maintaining their own routing or fallback logic.
- **Sell a paid dedicated beta:** customer-owned provider accounts, a dedicated deployment, explicit scope, and hands-on support.
- **Build the evidence loop first:** valid-outcome measurement, cost estimates, bounded failover, session health, geo verification, and attempt diagnostics.
- **Use stage gates:** do not add shared credits, provider resale, or broad managed outcomes until customer behavior and unit economics meet written thresholds.

## Initial Ideal Customer Profile

The first customer is an engineering-led team that:

- Uses two or more egress providers in production.
- Spends enough that routing mistakes and provider degradation are material.
- Has target-specific provider selection, fallback, or retry logic.
- Needs geographic, session, or compliance controls.
- Wants to retain provider contracts and credentials.
- Can run a design partnership with measurable workloads.

Likely use cases include:

- Price and catalog monitoring.
- Search or market intelligence.
- Ad and geo verification.
- Travel or ticket availability.
- Large-scale public web data collection.
- Internal browser or agent infrastructure requiring controlled egress.

The strongest early signal is not raw request volume. It is **existing operational pain from multi-provider complexity**.

## Customers Not to Target First

Avoid leading with:

- First-time proxy buyers who only want one inexpensive endpoint.
- Small users with one provider and no failover need.
- Buyers expecting universal browser rendering or CAPTCHA solving.
- Highly adversarial use cases that require mature abuse operations.
- Customers requiring a shared multi-tenant SaaS before Straw closes its documented trust-boundary gaps.

These customers pull Straw toward the proprietary managed-service category before the routing proposition is proven.

## Design-Partner Offer

Recruit **5–10 design partners** and offer:

- A dedicated or customer-controlled Straw deployment.
- Integration with the customer's existing provider accounts.
- Two or three production workloads with explicit validity rules.
- Weekly routing and cost review.
- Hands-on adapter and policy support.
- A paid beta fee or paid proof of value, credited toward an annual contract.

The beta should promise measurable routing and visibility improvements, not guaranteed unblocking.

## Provider and Route Sequence

### Start with raw proxy adapters

Recommended first set:

1. Bright Data.
2. Oxylabs.
3. Decodo.

These providers expose raw proxy controls that map naturally to Straw's egress model. A verified adapter should mean more than a sample configuration. It should have:

- A documented capability mapping.
- Credential and username-template handling.
- Geo and session tests.
- Error classification.
- Cost-estimation rules.
- Integration tests against the supported provider product.
- Versioned compatibility notes.

### Add managed API route types separately

Treat Zyte and Scrape.do as managed service integrations. Their request, rendering, session, retry, and billing semantics should remain visible rather than being compressed into a generic CONNECT profile.

This distinction lets the router choose between:

- Direct regional infrastructure.
- Raw datacenter, ISP, residential, or mobile proxy routes.
- Browser-rendered or managed-unblocking routes.
- Target-specific extraction routes.

## Minimum Commercial Router

The commercial beta needs:

### Stable request contract

- One REST and HTTP-proxy ingress.
- Explicit route constraints and cost limits.
- Stable errors and attempt diagnostics.
- Idempotency or replay policy where retries may be unsafe.

### Normalized route capabilities

- Country and region.
- IP type and provider product.
- Session behavior.
- Rendering or managed-unblocking capability.
- Data-residency and compliance constraints.
- Estimated cost model.

### Outcome telemetry

- Response and failure classification.
- Validity result supplied by policy or caller feedback.
- End-to-end and upstream latency.
- Bytes, attempts, and retry amplification.
- Estimated provider cost.
- Requested versus observed geography.
- Session continuity and health.

### Bounded routing

- Provider preference and exclusion.
- Maximum attempts.
- Maximum elapsed time.
- Maximum estimated cost.
- Safe-method and replay policy.
- Session-preserving failover.
- Circuit breaking and provider degradation.

### Operator controls

- Per-workload budgets.
- Alerts for cost, failures, and degradation.
- Auditable route decisions.
- Provider credential isolation.
- Exportable telemetry.

## Security and Reliability Gate

No broad production-hosted launch should occur before the critical items in the [security and reliability findings](../straw-security-reliability-findings.md) and Phase 1 of the [market-readiness roadmap](../straw-market-roadmap.md) are closed.

Design-partner work can proceed in narrowly scoped customer-controlled environments, but it must not be used to overstate production security or availability.

## 90-Day Plan

### Days 1–30: secure the base and recruit

- Close critical trust-boundary, readiness, admission-control, and routing defects.
- Interview at least 15 multi-provider teams.
- Recruit 5–10 qualified design partners.
- Define the canonical requested/advertised/selected/effective/verified/observed schema.
- Define a valid-outcome contract that can be supplied by customer policy or application feedback.
- Choose the first three verified raw-provider adapters.
- Establish baseline workloads before enabling optimization.

### Days 31–60: run controlled workloads

- Deploy dedicated beta environments.
- Connect customer-owned provider accounts.
- Capture baseline cost, valid-outcome rate, latency, retries, and incident effort.
- Ship bounded failover, cost estimates, route explanations, and session diagnostics.
- Add geo verification where the workload requires it.
- Review false-positive and false-negative validity classifications.

### Days 61–90: prove value and price

- Compare routed performance with each customer's baseline.
- Test subscription packaging and annual commitments.
- Measure whether customers expand workloads or provider coverage.
- Document provider-specific capability gaps.
- Decide whether the strongest pull is optimization, observability, policy, or procurement.
- Make a written go/no-go decision for the hosted control plane and a separate decision for unified credits.

## Metrics

### Primary value metrics

- Cost per valid outcome.
- Valid-outcome rate.
- P50 and P95 time to valid outcome.
- Provider-spend reduction against the customer's baseline.
- Engineering or incident hours avoided.

### Routing quality

- Share of traffic where dynamic routing beats the customer's static default.
- Failover recovery rate.
- Retry amplification.
- Route-decision accuracy by workload class.
- Geo-verification mismatch rate.
- Session-break rate during failover.

### Commercial validation

- Qualified interviews completed.
- Design partners activated.
- Design partners paying.
- Workloads expanded after the initial pilot.
- Conversion to annual contract.
- Gross retention and routed-volume growth.
- Percentage requesting procurement consolidation.

### Guardrails

- Abuse and policy incidents.
- Unbounded or unexpectedly expensive attempts.
- Provider credential exposure.
- Customer-reported false success.
- Support hours per account.
- Control-plane gross margin.
- Provider concentration by routed cost and valid outcomes.

## Suggested Stage Gates

The exact thresholds should be finalized after baselines are available. Until then, use these as decision hypotheses.

### Gate 1: paid router product

Proceed when:

- At least five qualified teams run production-like workloads.
- At least three pay for the beta or sign a credible paid conversion.
- At least two workloads show material improvement in cost per valid outcome, reliability, or engineering burden.
- The critical security and reliability launch blockers are closed.

### Gate 2: unified procurement

Proceed when:

- Several customers explicitly ask Straw to own provider procurement.
- At least three providers are substitutable for important workloads.
- Provider agreements permit resale or marketplace operation.
- Metering and reconciliation match supplier invoices.
- Expected take rate covers payments, fraud, support, refunds, and supplier risk.

### Gate 3: managed outcome SKU

Proceed when:

- One narrow workload has a stable validity definition.
- Straw has enough observations to forecast success and cost.
- Retries and escalations remain bounded.
- Gross margin survives support and failure costs.
- The SLA can be stated without relying on unsupported browser or CAPTCHA claims.

## Pricing Experiments

Test the following separately:

1. **Paid proof of value:** fixed fee for a scoped workload and baseline comparison.
2. **Team subscription:** $299–$999 per month.
3. **Scale subscription:** $2,000–$5,000 per month.
4. **Enterprise annual contract:** $25,000–$100,000+ ARR.
5. **Optional procurement fee:** 5–10% of pass-through provider spend.

For each test, record:

- Existing monthly provider spend.
- Cost of internal routing maintenance.
- Value attributed to savings, uptime, and policy.
- Price accepted, rejected, or delayed.
- Required security and deployment model.
- Whether the buyer prefers BYOP, one invoice, or both.

Do not combine these into one vague willingness-to-pay question. Ask customers to choose against a concrete package and deployment model.

## Customer Discovery Questions

1. Which providers and provider products are in production today?
2. What decides the first route for a workload?
3. What triggers retry, failover, or escalation?
4. How is a valid result distinguished from an HTTP transport success?
5. Which geo and session guarantees are actually verified?
6. What did provider failures cost in the last quarter?
7. How much engineering time is spent on adapters, routing, and incident response?
8. Would the company allow a hosted traffic path? If not, what deployment is acceptable?
9. Is one provider invoice valuable enough to change procurement?
10. What evidence would justify replacing the current routing layer?

## Decision After 90 Days

The end-of-period decision should choose among four explicit outcomes:

- **Scale the commercial router** because customers pay for routing intelligence.
- **Add procurement** because routing customers also demand one invoice.
- **Develop one managed outcome SKU** because a narrow use case has proven economics.
- **Remain OSS plus enterprise support** because customers value control and self-hosting but reject a hosted control plane.

Do not interpret interest, free pilots, or generic requests for “more providers” as proof of a marketplace.
