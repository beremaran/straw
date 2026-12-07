# Agent guide

Straw is a Go distributed HTTP/HTTPS egress proxy. One deployment is one trust boundary. The optional `runtime_admin`
profile ships `/api/v1/admin/*` and `/admin/` as deployment-scoped controls for a single operator. NATS is the only
required backing service; do not add tenants, RBAC, quotas, billing, or required databases.

## Start here

- `README.md` and `ROADMAP.md` define the public product boundary.
- The repository root `COMPATIBILITY.md` defines cross-project compatibility and release guidance.
- `../docs/architecture.md` explains the runtime.
- `../docs/operators/configuration.md` and `../docs/end-users/request-api.md` define public behavior.
- `../docs/operators/operations.md` and `../docs/operators/security.md` cover operator guidance.
- `../docs/developers/development.md` is the contributor handbook; `CONTRIBUTING.md` points to it.

## Repository map

- `cmd/control`, `internal/control`: Control API and dispatch pipeline
- `cmd/egress`, `internal/egress`: official worker and executor
- `internal/config`, `internal/natsx`: configuration and NATS connection lifecycle
- `cmd/straw`, `internal/cli`: public CLI; Go client and worker SDKs and the Python REST client live in `../sdks`
- `deploy/local`: supported local Compose stack
- `deploy/production`: adaptable production example
- `../docs`: public manual

## Working agreement

- Keep changes inside the requested outcome and existing package boundaries.
- Prefer the standard library and existing dependencies. Stop before adding a dependency.
- Add the smallest test that fails for real behavior, then the smallest implementation that passes.
- Update public docs and the root `CHANGELOG.md` when behavior changes.
- Preserve user changes in a dirty worktree.
- Never use `git commit --no-verify`, lint suppressions, or `.golangci.yml` changes to evade findings.

Python SDK tests live in `../sdks/python` and use the monorepo's root `uv.lock`. See the root `AGENTS.md` for how
projects connect.

The root `SECURITY.md` and `CODE_OF_CONDUCT.md` hold canonical project policies. `.agents/skills` is the canonical
source for repository-specific agent skills. Do not copy those skills into tool-specific directories; add a generated
projection and parity check only when a real consumer requires one.

## Verification

Run before completion:

```sh
make check
```

Also run `make production-deploy-check` for deployment/configuration changes. For public documentation changes, use
focused checks where applicable and `make check`.
Live behavior can be verified with `make dev`; never run destructive commands against infrastructure you do not own.
