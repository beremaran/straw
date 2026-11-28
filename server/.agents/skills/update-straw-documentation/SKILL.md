---
name: update-straw-documentation
description: Write or update Straw's public documentation under docs/public for the self-hosted proxy.
---

# Update Straw documentation

Use this skill for public guides, API references, quickstarts, and deployment documentation.

## Source of truth

Document shipped behavior. Check the relevant implementation, tests, `deploy/local`, `deploy/production`, and
`ROADMAP.md` before writing. One Straw deployment is one trust boundary and NATS is the only required backing
service. Do not document tenants, RBAC, quotas, billing, administration APIs, or mandatory databases as supported.

## Public information architecture

- `index.md`: product boundary and route into the manual
- `quickstart.md`: clone, `make dev`, first request, stack lifecycle
- `architecture.md`: Control, NATS, Egress, request lifecycle, trust boundary
- `configuration.md`: versioned Control/Egress JSON and environment secrets
- `api/requests.md`: the public REST request contract and error envelope
- `sdk-go.md`, `sdk-python.md`, `cli.md`, `egress_worker.md`: integration surfaces
- `installation.md`, `operations.md`, `security.md`: install, operate, and secure guidance
- `development.md`: contributor and release workflow

## Style

Write from installation through operation. Use task-oriented headings, runnable examples, explicit prerequisites,
defaults, limits, failure behavior, and security boundaries. Label production assets as adaptable examples, not a
turnkey platform. Never use placeholder behavior that the repository does not ship.

## Verification

Run examples against the local Compose stack when behavior changes. Check the pages with:

```sh
make check
```

Use focused checks where applicable when documentation accompanies code or configuration changes.
