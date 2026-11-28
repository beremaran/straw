# Straw monorepo — overview

As of 2026-11-27 at `straw-monorepo@48a5554c` (main, in sync with origin).

## What it is

Straw is a self-hosted HTTP/HTTPS egress proxy. An application calls **Control** (REST `POST /api/v1/requests`,
absolute-form forward proxy, or CONNECT), Control dispatches over **NATS** to an **Egress worker**, the worker
executes the outbound request under a strict destination policy, and frames stream back with credit-based
backpressure. One deployment = one trust boundary; NATS is the only required backing service; JetStream (durable
config, HA) and object storage (large-body receipts) are optional profiles. Explicitly no tenants/RBAC/quotas/billing (ADR 0001).

Pre-1.0 by explicit design (`COMPATIBILITY.md`, `server/ROADMAP.md`).

## Layout (as of 48a5554c)

Superseded for documentation layout: as of `21196c9d` (2026-11-28) the manual lives in top-level `docs/`,
organized by persona (end users / operators / developers), with the front door at `docs/index.md`;
`server/docs/` was deleted. See [docs onboarding 2026-11](docs-onboarding.md). The table below otherwise
stands as of 48a5554c.

| Path | What | Notes |
| --- | --- | --- |
| `server/` | Control + Egress + CLI (Go, go 1.26.5) | ~36k non-test lines; 274 test functions; 5 fuzz targets |
| `proto/` | `straw.v1` protocol + conformance fixtures | buf/protoc generation; reserved field numbers+names on removals |
| `bindings/{go,python}` | Generated bindings, validation-free | Go v0.5.1 / Python v0.4.0 tags |
| `sdks/go` | REST client + full worker SDK (register/heartbeat/run, streams, tunnels, receipts) | v0.5.0; pins `bindings/go v0.5.0` |
| `sdks/python` | REST client only, stdlib-only, py≥3.9 | v0.2.1 released; manifest at 0.3.0 (unreleased) |
| `.forgejo/workflows/` | CI (`ci.yml`: libraries/server/ok jobs) and release (`release.yml` on `<project>/v*` tags) | ok-job aggregates results |
| `scripts/ci/` | `install-tools.sh` (pinned direct downloads), `release.sh` (cross-compile + SBoM + multi-arch images), `check-published-deps.sh` | |

Monorepo imported from six former repos in 2026; tags renamed `<old-repo>/<tag>`; Apple projects (Swift bindings,
iOS/macOS/iPad apps) moved to `straw-apple`. History predates 2026 (imported, from 2020).

## Key invariants (from ADRs 0001–0004, all accepted 2026-07-13)

- Ordered header pairs; bounded streams/bodies/credits everywhere.
- NATS only required; default profile runs on Core NATS alone.
- JetStream = durable config + expiring HA coordination; receipts verified (size + SHA-256) before readiness and at consumption.

## Toolchain

Pinned in `.tool-versions` / `.python-version`: go 1.26.5, uv 0.9.26, buf 1.50.0, protoc 33.5, protoc-gen-go 1.36.10,
golangci-lint 2.12.2, Python 3.13 (CI also tests 3.9 and 3.14 for Python packages).
Local box (2026-11-27): go 1.26.5 at /usr/local/go, buf/protoc/protoc-gen-go/golangci-lint/uv in `~/.local/bin`,
Docker 29.8.2 available. `export PATH="$HOME/.local/bin:$PATH"` is required before make targets.

## Release flow

Tag `<project-path>/v<version>` on main → `release.yml` → `scripts/ci/release.sh <tag>`:
tag must sit on main, version must match the project manifest, project checks run, then publish to
`git.kwilabs.net/api/packages/straw` (server: 4-platform × 3-binary, CycloneDX SBoM, SHA256SUMS, multi-arch images;
Go: tag is the module version, `GOPRIVATE=git.kwilabs.net` needed by consumers; Python: `uv publish` to registry).
`check-published-deps.sh` proves SDKs build against their released in-repo pins outside the workspaces.

## Auth model (as of 48a5554c)

- Control request API: single deployment bearer token from `STRAW_AUTH_TOKEN` (SHA-256, constant-time compare).
  **Empty token = auth disabled** (documented; no startup warning logged — see sprint).
- Admin API: separate `STRAW_ADMIN_TOKEN`, must be non-empty.
- Worker identity: NATS credentials only (registration signing deliberately removed, server CHANGELOG Unreleased).
  `Register` replaces an existing session.
