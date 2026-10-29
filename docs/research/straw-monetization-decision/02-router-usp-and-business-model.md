# Router USP and Business Model

Date: 2026-07-29

## Executive Summary

- **USP:** one egress endpoint that automatically chooses the lowest-cost route that actually works across a customer's proxy providers, managed unblockers, and regional infrastructure.
- **Buyer:** an engineering team already using at least two egress providers and maintaining routing, fallback, session, or cost logic itself.
- **First revenue:** software subscriptions for a dedicated BYOP control plane, not a markup on bandwidth.
- **Long-term expansion:** optional unified procurement with a transparent routing fee, followed by narrow managed-outcome products where Straw has proven performance.

## The One-Sentence Proposition

> Straw is the vendor-neutral control plane for web egress. Bring your providers; Straw decides which route to use, verifies the outcome, and keeps cost and reliability under control.

An outcome-oriented version is:

> One egress endpoint that chooses the lowest-cost route that actually works.

The first line defines the category and trust model. The second communicates the economic benefit.

## The Customer Problem

Teams that use several proxy or scraping providers usually accumulate:

- Provider-specific credentials and routing syntax.
- Target-specific provider preferences.
- Hand-written fallback and retry logic.
- Inconsistent geo and session behavior.
- Separate telemetry and invoices.
- No neutral view of effective cost per successful result.
- Switching costs when a provider degrades or changes price.

Straw should replace that internal routing layer without requiring the customer to surrender its existing contracts.

## What Makes the Router Different

### 1. Outcome-aware routing

The router should not optimize nominal price per request or price per GiB. It should optimize:

```text
cost per valid outcome =
  provider cost for all attempts
  + rendering or escalation cost
  + allocated routing cost
  ------------------------------------------------
  number of responses that satisfy the workload's validity policy
```

A valid outcome is workload-specific. It may require:

- An accepted HTTP status.
- No block or challenge signature.
- Expected content markers.
- A verified exit country or ASN.
- Session continuity.
- A latency ceiling.
- A rendered page or extracted result.

The application or customer policy must be able to define validity. Straw should not claim universal block detection.

### 2. Neutral cross-provider evidence

Straw can compare providers using the same measurement model:

- Success and block/challenge classification.
- End-to-end and upstream latency.
- Bytes transferred.
- Estimated provider cost.
- Number and reason for attempts.
- Retry amplification.
- Requested and observed geography.
- Session continuity and health.
- Availability and error class.

Providers can report their own capabilities. Straw's value is distinguishing those claims from what was selected, delivered, verified, and observed.

### 3. Verified routing

The normalized evidence model should separate:

| Layer | Meaning |
|---|---|
| Requested | What the caller asked for |
| Advertised | What the provider or configured route claims |
| Selected | What Straw chose |
| Effective | What was actually configured for the attempt |
| Verified | What independent checks confirmed, such as exit geography |
| Observed | What happened at the destination |

This model is more defensible than a generic provider adapter interface because it makes routing decisions auditable.

### 4. Session-aware failover

Failover must understand sessions rather than rotate blindly:

- Preserve the same provider session when retrying within a compatible pool.
- Retire unhealthy sessions based on explicit policy.
- Change identity only when escalation policy permits it.
- Record when a failover breaks session continuity.
- Bound attempts, elapsed time, and total estimated cost.

### 5. Customer-controlled trust

The customer should initially retain:

- Provider contracts and invoices.
- Provider credentials, stored at the deployment or worker edge.
- A dedicated Straw deployment or supported self-hosted instance.
- Traffic and target-domain visibility.
- Routing and data-residency policy.

This is particularly valuable to teams that do not want target history or credentials mixed into a shared SaaS control plane.

## The Defensibility Flywheel

The moat is a target-provider performance matrix built from normalized outcomes:

```text
target class + geography + session mode + capability request
                              |
                              v
                  provider and route selection
                              |
                              v
          success + latency + cost + verification evidence
                              |
                              v
                    better routing policy
```

The flywheel becomes stronger through:

- More workloads and route observations.
- Better priors for new customers and targets.
- Faster degradation detection.
- More accurate cost and success estimates.
- Customer-specific policy layered on cross-customer aggregates.

Cross-customer learning must be opt-in, privacy-preserving, and stripped of sensitive target or tenant details. A proprietary dataset is not worth destroying the neutral trust proposition.

## Competitive Frame

| Product category | Primary promise | Straw's relationship |
|---|---|---|
| Raw proxy networks | Access to IP inventory and low-level routing controls | Straw can route across them |
| Managed unblockers/scraping APIs | A successful page, rendered page, or extracted result | Straw can treat them as higher-level route types |
| In-house proxy middleware | Custom routing and fallback for one team | Straw replaces this maintenance burden |
| Simple proxy aggregator | One interface and resold capacity | Straw should compete on verified outcomes and policy, not merely aggregation |

Zyte, Scrape.do, and similar products should not be forced into the same transport abstraction as raw HTTP CONNECT providers. Their rendering, session, retry, and success semantics should be represented as managed route types.

## Product Packaging

### Straw OSS

Free and self-hosted:

- Stable routing and proxy surfaces.
- Direct and external provider pools.
- Core policy, affinity, and observability.
- Community adapters and documented extension points.

OSS drives adoption, trust, integration coverage, and a low-friction path into the commercial product.

### Straw Team

Pricing hypothesis: **$299–$999 per month**.

Candidate package:

- Dedicated managed deployment.
- A small set of verified provider adapters.
- Hosted control-plane upgrades and backups.
- Outcome telemetry and basic cost policies.
- Bounded failover rules.
- Standard support.

### Straw Scale

Pricing hypothesis: **$2,000–$5,000 per month**.

Candidate package:

- Higher routing-volume bands.
- Multiple environments or regions.
- Advanced routing and budget policies.
- Longer telemetry retention and exports.
- Custom validity rules and alerts.
- Priority support.

### Straw Enterprise

Pricing hypothesis: **$25,000–$100,000+ ARR**.

Candidate package:

- Customer VPC or supported on-premises deployment.
- SSO, RBAC, audit logs, and policy controls outside the OSS runtime boundary.
- Contractual SLA and support.
- Private provider adapters.
- Data residency, custom retention, and security review.

These are discovery ranges, not validated prices. Final packaging should follow customer value and operating cost rather than the number of features that can be placed in each tier.

## Revenue Model

### Phase 1: BYOP platform subscription

Charge for:

- The routing control plane.
- Dedicated hosting or enterprise deployment management.
- Verified adapters.
- Decision telemetry.
- Policy, budgets, alerts, and support.

Meter by routing-volume or deployment bands. Bytes may be an infrastructure guardrail, but customer pricing should not look like a hidden resale markup while provider spend remains customer-owned.

The cleanest early model is recurring software revenue with high gross margin and no working-capital exposure to provider usage.

### Phase 2: Optional unified procurement

After customers explicitly ask Straw to consolidate contracts and invoices:

- Offer prepaid Straw Credits or invoiced provider usage.
- Show provider pricing and Straw's fee transparently.
- Test a **5–10% routing/platform fee** on pass-through spend.
- Negotiate wholesale discounts or partner revenue share.
- Preserve BYOP so procurement convenience does not become forced lock-in.

The margin model can combine:

```text
platform subscription
+ transparent routing fee
+ retained share of negotiated provider discount
- payment, fraud, support, and supplier-reconciliation costs
```

Provider payments must never buy a better route rank. The optimizer should follow customer policy and observed performance.

### Phase 3: Managed outcome routes

Package narrow, measurable outcomes as separate SKUs only after Straw has evidence that it can deliver them reliably. Examples:

- Retail product-page retrieval.
- Search-results retrieval.
- Geo-verification checks.
- Browser-rendered page retrieval.
- A target-specific extraction route.

Price these per successful result or outcome bundle. Keep the scope explicit; do not convert the entire router into an unbounded promise to unblock any destination.

## How to Price the First Product

Anchor price to measurable customer value:

- Reduced provider spend.
- Fewer failed jobs and incident hours.
- Less engineering time spent maintaining adapters and fallback logic.
- Faster provider switching.
- Better compliance and auditability.

A useful discovery test is whether the monthly fee captures a minority of the value created while remaining material software revenue. For example, a team already spending tens of thousands per month on providers has a plausible economic reason to pay four figures for reliable optimization; a team using one inexpensive provider usually does not.

Avoid success-only pricing in the first phase. Straw does not yet control every dependency required to guarantee success, and outcome disputes would make billing ambiguous.

## Messaging

### Homepage headline

> One reliable egress endpoint across every provider.

### Supporting line

> Connect the proxy and scraping services you already use. Straw routes each workload by cost, success, geography, and session health—then shows you what actually happened.

### Three proof points

1. **Bring your contracts.** Keep provider ownership and credentials under your control.
2. **Route on outcomes.** Optimize cost per valid response, not advertised price.
3. **Verify every decision.** Compare what was requested, selected, delivered, and observed.

### Claims to avoid initially

- Guaranteed unblocking.
- Universal CAPTCHA handling.
- Full browser fingerprint emulation.
- Guaranteed geo delivery without independent verification.
- Automatic savings percentages without customer evidence.
- Support for a provider merely because a generic proxy profile can connect to it.

## Business Model Principles

1. Charge for routing intelligence before bandwidth.
2. Keep BYOP available even after unified procurement launches.
3. Separate raw proxy routes from managed API routes.
4. Make route ranking neutral and explainable.
5. Never allow unbounded retries or costs.
6. Treat provider resale rights as a launch gate.
7. Add managed outcomes only where success semantics and unit economics are measurable.
