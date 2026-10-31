# Straw roadmap

Straw is a small, self-hosted HTTP/HTTPS egress proxy. One deployment is one trust boundary. The optional
`runtime_admin` profile ships `/api/v1/admin/*` and `/admin/` as deployment-scoped controls for a single operator. NATS
is the only required backing service. The product does not include hosted tenants, RBAC, quotas, billing,
multi-deployment administration platforms, or required databases.

See the [server roadmap](server/ROADMAP.md) for project priorities.
