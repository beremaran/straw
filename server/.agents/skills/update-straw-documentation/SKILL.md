---
name: update-straw-documentation
description: Write or update Straw's public documentation in the top-level docs/ tree for the self-hosted proxy.
---

# Update Straw documentation

Use this skill for public guides, API references, quickstarts, and deployment documentation.

## Source of truth

Document shipped behavior. Check the relevant implementation, tests, `deploy/local`, `deploy/production`, and
`ROADMAP.md` before writing. One Straw deployment is one trust boundary and NATS is the only required backing
service. Do not document tenants, RBAC, quotas, billing, administration APIs, or mandatory databases as supported.

## Public information architecture

- `docs/index.md`: product boundary and route into the manual
- `docs/end-users/quickstart.md`: clone, `make dev`, first request, stack lifecycle
- `docs/architecture.md`: Control, NATS, Egress, request lifecycle, trust boundary
- `docs/operators/configuration.md`: versioned Control/Egress JSON and environment secrets
- `docs/end-users/request-api.md`: the public REST request contract and error envelope
- `docs/end-users/sdk-go.md`, `docs/end-users/sdk-python.md`, `docs/end-users/cli.md`, `docs/end-users/egress-worker.md`: integration surfaces
- `docs/operators/installation.md`, `docs/operators/operations.md`, `docs/operators/security.md`: install, operate, and secure guidance
- `docs/developers/development.md`: contributor and release workflow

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
