# Straw roadmap

Straw remains a small, self-hosted HTTP/HTTPS egress proxy. One deployment is one trust boundary. The optional
`runtime_admin` profile ships `/api/v1/admin/*` and `/admin/` as deployment-scoped controls for a single operator. NATS
is the only required backing service; JetStream and object storage are optional profiles. Hosted tenants, RBAC, quotas,
billing, multi-deployment administration platforms, and required databases are outside the product boundary.

## Before 1.0

- prove the default and optional deployment profiles continuously against isolated owned infrastructure;
- stabilize and version the REST, configuration, receipt, administration, CLI, metrics, and worker contracts;
- exercise signed reproducible releases, compatibility order, upgrades, rollback, recovery, and support workflows;
- use real adopter evidence to prioritize maintained examples and deployment recipes;
- tighten failure-path, concurrency, cancellation, retry, idempotency, fuzz, and cross-version coverage.

## After a stable release baseline

- improve operator visibility and safe diagnostics from observed incidents;
- refine policy and routing only where self-hosted deployments demonstrate a need;
- add optional telemetry exporters and community-maintained deployment integrations without expanding required state;
- prepare a deliberate 1.0 compatibility commitment after pre-1.0 users validate the stable surfaces.

Delivered behavior belongs in the root [CHANGELOG.md](../CHANGELOG.md), public documentation, and architecture
decisions. The
[release checklist](../docs/operators/installation.md#release-checklist) defines promotion criteria; this roadmap describes only future
outcomes and is not evidence that a feature has shipped.
