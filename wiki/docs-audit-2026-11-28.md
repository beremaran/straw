# Straw monorepo — documentation audit

Date: 2026-11-28. Read-only audit of `/mnt/warehouse/projects/straw-monorepo` (58 Markdown files, 4,622 lines).
Method: full reads of all public docs, READMEs, changelogs, workflow files, and Makefiles; spot-checks of
claims against Go sources, compose files, CI scripts, and git tags. No builds were run beyond `bash -n` /
`make scripts-check` / `scripts/check-doc-links.sh` (all cheap, read-only).

---

## 1. INVENTORY

Flag legend: **solid** = current, internally consistent, matches code · **thin** = short/minimal but not wrong ·
**stale-likely** = contradicts code, tags, or sibling docs · **broken** = contains a command or claim that fails
if followed literally.

| # | Path | Lines | Topic | Flag | Notes |
|---|------|-------|-------|------|-------|
| 1 | `README.md` | 117 | Repo map, workspaces, CI, releases, install | solid (with 2 warts) | CI section says "runs both jobs" though 3 check jobs list `.forgejo/**`; "one required check" claim is misleading (D5). `github.com/beremaran` mention at :113 is intentional (pre-v0.5.0 paths) |
| 2 | `AGENTS.md` | 45 | Agent working agreement | solid | Trunk-based policy (no branches/PRs) conflicts with development.md and PR template (D7) |
| 3 | `COMPATIBILITY.md` | 118 | Versioning, supported matrix, rollout, fingerprint list | **stale-likely** | "all 79 profile definitions" vs 76 listed vs 76 in code (D4); Go binding tag v0.5.1 vs sdks/go pin v0.5.0 (D6); Python row lags main's proposed v0.3.0 (D10) |
| 4 | `ROADMAP.md` | 8 | Product boundary, pointer to server roadmap | thin | OK as pointer |
| 5 | `SECURITY.md` | 27 | Vulnerability reporting, deployment responsibility | solid | |
| 6 | `CODE_OF_CONDUCT.md` | 37 | Contributor Covenant-style CoC | solid | |
| 7 | `.forgejo/pull_request_template.md` | 22 | PR checklist | solid (context-stale) | Reinforces PR workflow that root AGENTS.md forbids (D7) |
| 8 | `proto/README.md` | 17 | `straw-protos` purpose, generate/check | **broken (cosmetic)** | Lines 13–14 are the same sentence duplicated verbatim (D14) |
| 9 | `proto/CHANGELOG.md` | 53 | Protocol + bindings release history | solid | Unreleased entries match server/CHANGELOG and sdks/go/CHANGELOG |
| 10 | `proto/straw/v1/README.md` | 8 | Canonical protocol dir notice | thin | OK |
| 11 | `bindings/go/README.md` | 21 | Go bindings usage, generate, fixture-skip note | solid | |
| 12 | `bindings/go/straw/v1/README.md` | 4 | Generated-file notice | thin | OK |
| 13 | `bindings/python/README.md` | 22 | `straw-protos` dist usage, install-from-tag note | solid | |
| 14 | `sdks/go/README.md` | 30 | Public Go client + egress worker SDK | solid | Routing/replayable claims verified against `sdks/go/types.go` |
| 15 | `sdks/go/API.md` | 24 | API boundary, `WithTimeout`/`WithHTTPClient` precedence | solid | Matches `sdks/go/client.go` |
| 16 | `sdks/go/CHANGELOG.md` | 67 | SDK release history | solid | v0.5.0 move from `github.com/beremaran/straw-sdk-go` documented correctly |
| 17 | `sdks/go/AGENTS.md` | 34 | SDK dev guidelines | solid | |
| 18 | `sdks/python/README.md` | 44 | REST-only Python client | solid | REST-only stance consistent with COMPATIBILITY.md |
| 19 | `sdks/python/API.md` | 21 | `Client`/`Request`/`ReceiptDownload` boundary | solid | Streaming `download_receipt` matches `client.py:338+` |
| 20 | `sdks/python/CHANGELOG.md` | 26 | "Unreleased (proposed v0.3.0)" | solid | Documents worker + `straw-protos` removal |
| 21 | `sdks/python/AGENTS.md` | 31 | Python dev guidelines | solid | |
| 22 | `server/README.md` | 98 | Server overview, links into docs/public | solid | |
| 23 | `server/AGENTS.md` | 52 | Server agent guide, repo map, verification | solid | |
| 24 | `server/CONTRIBUTING.md` | 3 | Pointer to development.md | thin | Only CONTRIBUTING in repo; root has none (discoverability, G15) |
| 25 | `server/ROADMAP.md` | 25 | Pre/after-1.0 priorities | solid | |
| 26 | `server/CHANGELOG.md` | 193 | Server release history | solid | |
| 27 | `server/THIRD_PARTY_NOTICES.md` | 35 | tls-client BSD-4 provenance | solid | Linked from COMPATIBILITY.md:107 |
| 28 | `server/.agents/skills/update-straw-documentation/SKILL.md` | 41 | Internal agent skill: which docs to touch | solid (internal) | Only external in-repo reference to `cli.md` (D8) |
| 29 | `server/deploy/local/README.md` | 20 | Local Compose stack | **broken** | "From the repository root: `make dev`" / "`make down`" — root Makefile has no such targets (D3) |
| 30 | `server/deploy/production/README.md` | 17 | Production example usage | solid | `.env.example` exists; `operations.md#deploy` anchor resolves |
| 31 | `server/docs/decisions/0001-deployment-trust-boundary.md` | 8 | ADR | thin + orphaned | No doc links into the tree (D8) |
| 32 | `server/docs/decisions/0002-required-and-optional-services.md` | 7 | ADR | thin + orphaned | (D8) |
| 33 | `server/docs/decisions/0003-protocol-and-stream-invariants.md` | 8 | ADR | thin + orphaned | (D8) |
| 34 | `server/docs/decisions/0004-runtime-state-and-receipts.md` | 9 | ADR | thin + orphaned | (D8) |
| 35 | `server/docs/public/index.md` | 56 | Manual front page | solid (nav gap) | "Start here" links 9 of 21 public pages; sdk/cli/proxy-ingress/receipts/egress_worker/api-admin/api-receipts not in nav (D8/G15) |
| 36 | `server/docs/public/quickstart.md` | 71 | Local run + first request + proxy | solid | `cd server && make dev` matches `server/Makefile:41`; health endpoints verified (`health.go`) |
| 37 | `server/docs/public/installation.md` | 99 | Released builds / binaries | solid | Consistent with release.sh artifacts |
| 38 | `server/docs/public/architecture.md` | 182 | Runtime design | solid | |
| 39 | `server/docs/public/configuration.md` | 443 | Config reference (env names, fields) | solid | `STRAW_*` env names verified against `internal/config/config.go` + `cmd/control/runtime.go` |
| 40 | `server/docs/public/operations.md` | 643 | Deployment, monitoring, HA, receipts ops | solid | Alert table matches `deploy/monitoring/prometheus-alerts.yml`; `#deploy`/`#local-development` anchors exist |
| 41 | `server/docs/public/security.md` | 137 | Threat model, hardening | solid | |
| 42 | `server/docs/public/sdk.md` | 171 | Go/Python SDK guide | **stale-likely** | Install v0.5.0 (line 8) but "The exact `v0.4.0` Go tag supports the fields shown above" (line 48); no `sdks/go/v0.4.0` tag exists (D2). Python v0.2.1 claims accurate |
| 43 | `server/docs/public/cli.md` | 57 | CLI flags and behavior | **broken** | Build path `go build -o ./bin/straw ./cmd/straw` "from the repository root" fails — package is `server/cmd/straw` (D1). All 16 documented flags verified against `internal/cli/cli.go` (incl. `--timeout-ms`, line 80) |
| 44 | `server/docs/public/proxy-ingress.md` | 120 | Absolute-form + CONNECT behavior | solid | |
| 45 | `server/docs/public/runtime-administration.md` | 188 | `/api/v1/admin/*` + dashboard | solid | Does not link to `api/admin.md` (D8) |
| 46 | `server/docs/public/object-storage-receipts.md` | 174 | Receipt lifecycle, S3/local | solid | |
| 47 | `server/docs/public/egress_worker.md` | 215 | Worker deployment, pools, proxies, custom workers | solid | `#custom-workers` anchor (linked from sdk.md:164) exists |
| 48 | `server/docs/public/api/requests.md` | 223 | Request API contract | solid | Routes match `internal/control` handler registrations |
| 49 | `server/docs/public/api/admin.md` | 106 | Admin API reference | solid + orphaned | Linked from **no** other doc, incl. index (D8) |
| 50 | `server/docs/public/api/receipts.md` | 43 | Receipt API reference | thin + orphaned | Linked from **no** other doc (D8); object-storage-receipts.md covers the workflow but never points here |
| 51 | `server/docs/public/development.md` | 78 | Contributor handbook | solid (with conflicts) | PR-based workflow contradicts root AGENTS.md trunk policy (D7); "Go at the exact version declared by go.mod" ambiguous, `.tool-versions`/buf/protoc never mentioned (D13) |
| 52 | `server/docs/public/test-strategy.md` | 26 | CI/verification overview | stale-likely (one sentence) | "The `ok` job aggregates the jobs that ran" — false for the stack job (D5). Job-step descriptions otherwise match `ci.yml` exactly |
| 53 | `server/docs/public/documentation-policy.md` | 8 | Issue template + analytics policy | thin | Linked issue template `.forgejo/ISSUE_TEMPLATE/documentation.yml` exists |
| 54 | `server/examples/README.md` | 13 | Runnable examples index | solid | Examples compile/syntax-checked in CI, never executed (G11) |
| 55 | `server/internal/egress/profilecatalog/README.md` | 27 | tls-client snapshot provenance | solid | |
| 56 | `wiki/index.md` | 17 | Internal tribal-knowledge index | internal | Orphaned tree: no doc outside `wiki/` references it (D8) |
| 57 | `wiki/repo-overview.md` | 57 | Dated repo overview | internal, stale-likely | Repeats the "79 fingerprint profiles" figure (D4); commit-pinned by design |
| 58 | `wiki/review-2026-11-27.md` + `wiki/sprint-2026-11-improvements.md` + `wiki/decisions/2026-11-27-sprint-decisions.md` | 64+72+40 | Review, sprint, decisions | internal | Documents the pivot to direct-push-on-main (context for D7) |

No stale `github.com/beremaran` references remain outside intentional historical mentions
(root README:113, sdks/go/CHANGELOG.md:14, proto/CHANGELOG.md:32).

---

## 2. PERSONA JOURNEYS

### 2.1 End user (application developer: "I want to route my HTTP traffic through Straw")

1. **Entry**: root README → "To install" (Go `go get …@v0.5.0` with `GOPRIVATE`; Python package index). Correct and consistent with `sdk.md`.
2. **Docs front page** → quickstart: `git clone`, `cd straw-monorepo/server`, `make dev`, curl a request. Verified working instructions (target exists, ports and health endpoints match code). **Path intact.**
3. **SDK page** (`sdk.md`): install command says `@v0.5.0` but the next code block is blessed by "The exact `v0.4.0` Go tag supports the fields shown above" (D2). A version-picky user who checks tags finds `sdks/go/v0.5.0` but no `sdks/go/v0.4.0` (only the legacy `straw-sdk-go/v0.4.0`) — moment of confusion at the exact point of adoption.
4. **CLI**: not listed in the docs index "Start here" and not linked from quickstart (quickstart's "try the CLI and SDKs" links only `sdk.md`). A user who finds `cli.md` by browsing is told to build "from the repository root" with `go build -o ./bin/straw ./cmd/straw` — **fails**: there is no `cmd/` at the root; the package is `server/cmd/straw` (D1). First command in the doc is broken.
5. **API reference**: `api/requests.md` is linked and complete. But the receipt and admin API references (`api/receipts.md`, `api/admin.md`) are unreachable from any page — a user who discovers receipts via `object-storage-receipts.md` never gets pointed at the REST endpoint reference (D8).

**Net**: the happy path (local stack → REST → SDK) works end to end. Breaks at the CLI build command, the SDK version sentence, and receipt/admin API discoverability.

### 2.2 Operator (runs Straw for a team: deployment, monitoring, upgrades)

1. **Entry**: docs index → operations.md (643 lines) + installation.md. Deep and accurate: env names (`STRAW_AUTH_TOKEN`, `STRAW_ADMIN_TOKEN`, `STRAW_RECEIPT_SIGNING_KEY`, `STRAW_S3_*`), port overrides, and the Prometheus alert table all verified against `internal/config/config.go`, `cmd/control/runtime.go`, `deploy/local/docker-compose.yml`, and `deploy/monitoring/prometheus-alerts.yml`.
2. **Local stack README** (`server/deploy/local/README.md`): says "From the repository root: `make dev`" and "stop it with `make down`". The **root Makefile has neither target** — both live in `server/Makefile` (`dev` at :41, `down` at :44). quickstart.md and development.md both correctly say `cd straw-monorepo/server` first. An operator who treats the directory README as authoritative gets `No rule to make target 'dev'` (D3).
3. **Production example** (`server/deploy/production/README.md`): `.env.example` exists, `docker compose … config` instruction is sound, and its `operations.md#deploy` link resolves. **Path intact.**
4. **Upgrades/rollout**: COMPATIBILITY.md is the canonical matrix and is mostly right, but the fingerprint section claims "all 79 profile definitions" while listing 76 names that match the code's 76-entry `MappedTLSClients` exactly (D4), and the matrix's "Go binding `v0.5.1` — Exact tag in `go.mod`" is not satisfied by any in-repo `go.mod` (sdks/go pins v0.5.0; server pins nothing by design) (D6). An operator validating an upgrade against the canonical doc hits two unexplained discrepancies.
5. **Required check**: README says "make `CI / ok` the one required check". The `ok` job aggregates only `libraries` and `server`; the `stack` job (the only end-to-end Compose smoke) is excluded, so a broken stack can merge green (D5).

**Net**: operations/installation/production paths are strong. Breaks at the local README's two wrong make invocations, two COMPATIBILITY.md discrepancies, and the false confidence of the required check.

### 2.3 Developer (contributes code)

1. **Entry**: root README "Common tasks" (`make generate`, `make check`) → server/CONTRIBUTING.md (3-line pointer) → development.md. There is **no root CONTRIBUTING.md**; the pointer chain is one hop longer than it needs to be, and nothing at root points to it (G15).
2. **Setup**: development.md says "Go at the exact version declared by `go.mod`" — but three modules declare three different Go lines (server 1.26.5, bindings/go 1.25.0, sdks/go 1.25.0) and the canonical pin is `.tool-versions` (1.26.5), which development.md never mentions; neither are buf/protoc (needed for `make generate`) (D13).
3. **Workflow contradiction**: development.md describes a PR process ("Branch from the current default branch", "Open an issue before a large behavior change", "before opening a pull request"), `.forgejo/pull_request_template.md` is fully fleshed out, and CI runs on `pull_request`. But root AGENTS.md mandates trunk-based development: "commit and push directly to main. Do not create feature branches or pull requests." The wiki decisions record the team in fact pushes directly (main protection removed 2026-11-27). A new contributor receives two mutually exclusive workflows (D7).
4. **Cross-project changes**: the real flow (edit `proto/` → `make generate` → commit regenerated bindings → update COMPATIBILITY.md → `published-deps-check`) is split across root AGENTS.md, root README, COMPATIBILITY.md, and development.md. development.md is server-centric ("change the server") and never explains the bindings/SDK release ordering ("Release bindings before an SDK when its pinned dependency changes" appears only in root README:103).
5. **Verification**: development.md's checklist (`make check`, `make production-deploy-check`) matches the Makefiles; `make check` = test + lint + public-surface + examples + scripts (format is enforced via golangci-lint and pre-commit fmt hooks). Consistent.

**Net**: setup instructions are workable but vague on versions; the branch/PR contradiction is the single largest developer-confusion point; cross-project change flow is scattered across four files.

---

## 3. DEFECTS

### 3.1 Code-contradicting and stale claims (spot-checked)

**D1 — `server/docs/public/cli.md:6` — broken build path.**
Doc: "Build the CLI from the repository root: `go build -o ./bin/straw ./cmd/straw`". There is no `cmd/` directory at the root; the package is `server/cmd/straw` (`server/cmd/straw/main.go`). From the root the command fails (`directory cmd/straw does not exist`). The maintained example does it correctly: `server/examples/cli/request.sh` resolves `root=server/` and builds `"$root/cmd/straw"`. Fix: build from `server/`, or use `./server/cmd/straw`.

**D2 — `server/docs/public/sdk.md:48` — stale Go SDK version claim.**
Line 8: `go get …/sdks/go@v0.5.0`. Line 48: "The exact `v0.4.0` Go tag supports the fields shown above plus `Body`, `FingerprintProfile`, `TimeoutMs`, `Replayable`, and `ResponseBodyMode`." Tag inventory shows only `sdks/go/v0.5.0` on the new module path (plus legacy `straw-sdk-go/v0.1.0…v0.4.0`); COMPATIBILITY.md:13 declares Go SDK `v0.5.0` as the supported exact tag. The field list itself is current (verified in `sdks/go/types.go:195-202`), so only the version is stale — but it names a tag that does not exist for the module path shown two lines above it.

**D3 — `server/deploy/local/README.md:5-7,18` — wrong working directory for make targets.**
"From the repository root: `make dev`" and "stop it with `make down`". The root Makefile has no `dev`/`down` targets (its targets: generate, check-generated, python-lint, docs-links, check-libraries, published-deps-check, check). Both targets are in `server/Makefile` (:41 `dev`, :44 `down`). quickstart.md:17-19 and development.md:11-16 correctly say `cd straw-monorepo/server` first.

**D4 — `COMPATIBILITY.md:75` — "all 79 profile definitions" vs 76 in doc list and code.**
The normative fingerprint section says "Straw adapts all 79 profile definitions from `tls-client` v1.15.1", but its own name list (:82-99) contains exactly 76 names, and `MappedTLSClients` in `server/internal/egress/profilecatalog/profiles.go:66-143` contains exactly those 76 entries (verified by set comparison: zero in either direction). `wiki/repo-overview.md` repeats "79". The list and code agree; the prose count is wrong (or upstream has 79 and Straw adapts 76 — the word "all" is wrong either way).

**D5 — `.forgejo/workflows/ci.yml:170-182` — `ok` required check excludes the `stack` job.**
`ok` has `needs: [libraries, server]`; `join(needs.*.result)` therefore never sees the `stack` job (the only end-to-end Compose smoke: REST + CONNECT via `scripts/ci/stack-smoke.sh`). A stack failure cannot fail `CI / ok`. Root README:82-83 ("fails if any of the jobs it aggregates failed, so make `CI / ok` the one required check") is literally true but misleading; README:79 "a change to the workflow file itself runs both jobs" is stale — **three** jobs (`libraries`, `server`, `stack`) list `.forgejo/**`. test-strategy.md:11 goes further: "The `ok` job aggregates the jobs that ran" — false for stack. Note the `stack` job is also path-filtered to `server/deploy/**`, `scripts/ci/**`, `.forgejo/**`, so server-code changes skip it entirely.

**D6 — `sdks/go/go.mod:8` — binding pin disagrees with the supported matrix.**
`sdks/go/go.mod` requires `bindings/go v0.5.0`; COMPATIBILITY.md:12 declares the supported Go binding as `v0.5.1` with the rule "Exact tag in `go.mod`". `server/go.mod` pins no in-repo modules (intentional, workspace-only, documented in root README:30-31). No in-repo go.mod therefore satisfies the matrix's own rule, and a standalone `go get` of the Go SDK would pull bindings v0.5.0 while main-branch SDK code already assumes the post-v0.5.1 change set (proto/CHANGELOG.md Unreleased: handwritten validation removed from bindings; sdks/go/CHANGELOG.md Unreleased: validation moved into the egress SDK).

**D7 — PR workflow vs trunk-based policy contradiction.**
- `server/docs/public/development.md:41,38,45`: "Branch from the current default branch.", "Open an issue before a large behavior change…", "Run the checks below before opening a pull request."
- `.forgejo/pull_request_template.md`: complete PR checklist.
- `ci.yml:6`: CI runs on `pull_request: branches: [main]`.
- vs root `AGENTS.md`: "Use trunk-based development: commit and push directly to main. Do not create feature branches or pull requests."
- `wiki/decisions/2026-11-27-sprint-decisions.md:6-9` records the team actually merging/pushing direct (main protection removed same day).
The docs and the practice disagree; the PR template and development.md are the stale side.

**D8 — Orphaned pages and trees (discoverability).**
- `server/docs/public/api/admin.md` (106 lines) — linked from **zero** markdown files (verified by grep); `runtime-administration.md`, which describes the same admin surface, never links it; index.md omits it.
- `server/docs/public/api/receipts.md` (43 lines) — linked from **zero** markdown files; `object-storage-receipts.md` never points at the REST reference.
- `server/docs/public/cli.md` — linked only from the internal agent skill `server/.agents/skills/update-straw-documentation/SKILL.md:23`; not in index.md nav, not linked from quickstart (whose "try the CLI and SDKs" goes to sdk.md only).
- `server/docs/decisions/` (4 ADRs, 32 lines total) — no doc links into the tree; `server/ROADMAP.md:23` mentions "architecture decisions" as a word only.
- `wiki/` (5 files) — no file outside `wiki/` references it. Intentional tribal knowledge, but invisible to anyone browsing the repo.
- index.md "Start here" lists 9 of the 21 pages under `docs/public`; sdk.md, cli.md, proxy-ingress.md, egress_worker.md, object-storage-receipts.md, test-strategy.md, documentation-policy.md, api/admin.md, api/receipts.md are reachable only via secondary links or by browsing (the secondary links do exist for all except api/admin, api/receipts, and cli).

**D9 — `proto/README.md:13-14` — duplicated sentence.**
Lines 13 and 14 are identical: "`v0.x` tags are reproducible source snapshots; compatibility rules and the supported matrix are documented in" (the second copy feeds the link on line 15). Copy-paste defect in the protocol project's front page.

**D10 — `COMPATIBILITY.md:14` — Python row lags main.**
Matrix: Python SDK `v0.2.1` / binding `v0.4.0`. Main's `sdks/python/pyproject.toml` is at `version = "0.3.0"` with the worker package and the `straw-protos` dependency removed (sdks/python/CHANGELOG.md "Unreleased (proposed v0.3.0)"). The matrix is right for the *tagged* release, but will be wrong the day v0.3.0 is tagged unless updated; nothing in the release workflow forces a COMPATIBILITY.md edit.

**D13 — `server/docs/public/development.md:8` — ambiguous toolchain pin.**
"Required for all changes: Go at the exact version declared by `go.mod`" — three modules declare different Go lines (server/go.mod `go 1.26.5`; bindings/go and sdks/go `go 1.25.0`), and the actual repo pin is `.tool-versions` (golang 1.26.5, uv 0.9.26, buf 1.50.0, protoc 33.5, protoc-gen-go 1.36.10, golangci-lint 2.12.2). development.md never mentions `.tool-versions`, and never mentions buf/protoc, which `make generate` requires.

**Verified-OK spot checks** (no defect found):
- `STRAW_AUTH_TOKEN` warning and receipt auth (`cmd/control/runtime.go:78,140-142`), `STRAW_ADMIN_TOKEN`/`STRAW_RECEIPT_SIGNING_KEY`/`STRAW_S3_ACCESS_KEY`/`STRAW_CONTROL_INSTANCE_ID` defaults (`internal/config/config.go:366-444`) — match configuration.md/operations.md/security.md exactly.
- All 16 CLI flags in cli.md:13-28 vs `internal/cli/cli.go:73-92` (including `--timeout-ms`, :80, and repeatable `--route-tag`/`--header`).
- control/egress `-config`/`-healthcheck` flags (cli.md:56) vs `cmd/control/main.go:94-95`, `cmd/egress/main.go:103-104`.
- Health endpoints `/healthz`, `/readyz` on metrics port 9090 (quickstart.md:61-62) vs `cmd/control/health.go:27-32`.
- Receipt routes (`POST/GET/DELETE /api/v1/receipts…`, `/api/v1/receipt-objects/{id}`) in `internal/control/receipt_handler.go:39-46` match api/receipts.md and object-storage-receipts.md.
- sdk.md Python v0.2.1 claims vs `sdks/python` source and tags (v0.2.1 is the latest tagged release; 0.3.0 unreleased).
- Prom alerts table vs `deploy/monitoring/prometheus-alerts.yml` (all 5 alert names/exprs match).
- Anchors `operations.md#deploy`, `operations.md#local-development`, `egress_worker.md#custom-workers`, `README.md#releases`, `COMPATIBILITY.md#repository-workspaces-and-toolchains` — all resolve to real headings.
- release.sh behavior vs root README release claims: version-tag match check, `make check` before publish, Go module resolution from the tag, `check-published-deps.sh` for both SDKs, 12 server binaries + SBoM + SHA256SUMS + 2 images — all match.

### 3.2 `scripts/check-doc-links.sh` — exact coverage

Verified by running it (exit 0) and reading it:
- **Scope**: every `*.md` in the repo (`find . -name '*.md'`), excluding only `.git`, `.venv`, `node_modules`, `.ruff_cache`, `*.egg-info`. So `wiki/`, `docs/decisions/`, and all READMEs **are** covered.
- **What it checks**: existence of the target of each **relative** markdown link.
- **What it skips**: `#anchor`-only fragments (anchor rot is invisible — relevant since 5+ docs use cross-file anchors, currently all resolving), `mailto:`, `http(s)://` URLs (so the `git.kwilabs.net/…/src/branch/main/…` links in egress_worker.md and the issue-template URL in documentation-policy.md are never checked), and anything inside code fences/code spans (stripped before parsing).
- Net: the script is sound for file-level links; all 58 files pass today. It cannot catch D8 (orphans are not broken links) or anchor drift.

### 3.3 Duplicates

- proto/README.md:13-14 verbatim duplicate line (D9).
- The "no tenants/RBAC/quotas/billing" product boundary is stated in 6 places (root ROADMAP.md, server/ROADMAP.md, index.md:21-23, server/AGENTS.md, wiki/repo-overview.md, server/CHANGELOG-era docs) — consistent today, but each copy is a future drift site; none links to a single canonical statement.
- CI job descriptions duplicated between root README:75-83 and test-strategy.md:5-14 (with D5's disagreement on `ok`).
- The dev-stack quickstart steps duplicated in quickstart.md, development.md, and deploy/local/README.md — with D3's disagreement on working directory.

### 3.4 Dead ends

- `server/CONTRIBUTING.md` → development.md is fine, but there is **no root-level contribution entry point** (no CONTRIBUTING.md at root, none in root README).
- `api/admin.md` and `api/receipts.md`: no inbound links (dead ends in the doc graph; D8).
- Root README:20-22 points to "import scripts, `repos.tsv`, `branches.tsv`" that live **only in git history** — a reader cloning the repo cannot see them (accurate, but a dead end without a commit pointer).
- `server/docs/decisions/`: no inbound links (D8).

### 3.5 Orphaned trees

`wiki/` and `server/docs/decisions/` (D8). `server/.agents/skills/` is likewise reachable only by agent tooling (by design). There is no root `examples/` directory — examples are split across `server/examples/{curl,cli,go}` and `sdks/{go,python}/examples`; `server/examples/README.md:12` cross-references the Python example by relative path, which works, but a newcomer looking for "the examples" at root finds nothing.

---

## 4. VERIFY (cheap verification inventory)

### 4.1 `server/Makefile` vs quickstart

| Target | Exists? | Matches docs? |
|---|---|---|
| `dev` (:41) | yes → `deploy/local/scripts/dev-up.sh` | quickstart.md:19 ✓ (from `server/`); development.md:14 ✓; **deploy/local/README.md:6 ✗ (claims repo root)** |
| `down` (:44) | yes | quickstart.md:66 ✓ (from `server/`); **deploy/local/README.md:18 ✗ (claims repo root)** |
| `check` (:39) | yes = test + lint + public-surface-check + examples-check + scripts-check | test-strategy.md:12-14 calls it "format, test, lint, public-surface, examples, and shell-script checks" — no explicit format target; formatting rides on golangci-lint. Minor overstatement |
| `fuzz-smoke` (:29-34) | yes, 5 targets × 3s | matches CI `server` job ✓ |
| `production-deploy-check` (:12-13) | yes → `deploy/production/check-compose.sh` | CI ✓, development.md ✓ |
| `diagnostic-bundle` (:36-37) | yes | documented in operations.md ✓ |
| `examples-check` (:18-20) | yes: `go test ./examples/go` + `py_compile` of the Python example | examples are **compiled/syntax-checked, never executed** in CI |
| `scripts-check` (:22-24) | yes; **ran it — passes** | Note: `bash -n examples/*.sh` matches no file at `server/examples/` top level, yet the target exits 0 — `bash -n` with multiple operands checks only the first file (verified empirically), so only `scripts/collect-diagnostics.sh` is actually syntax-checked. The other operands are silently ignored |
| root `dev` | **no** | see D3 |

### 4.2 CI (`.forgejo/workflows/ci.yml`) vs claims

- `libraries` (path-filtered): `make check-libraries` (= check-generated + python-lint + docs-links + per-project `make check`) + Python bounds 3.9 and 3.14 for bindings/python and sdks/python. Matches README/test-strategy ✓.
- `server` (path-filtered): `make -C server check`, `make -C server fuzz-smoke`, `make -C sdks/go fuzz-smoke`, `make -C server production-deploy-check`. Matches test-strategy.md:8-9 word-for-word ✓.
- `stack` (docker runner): `stack-smoke.sh` builds/starts the local compose stack on 14222/18222/18080/19090, waits for health + a registered worker, sends **one** REST request and **one** CONNECT request, tears down. Matches README:80-81 and test-strategy.md:9-10 ✓ — **but its result never reaches `ok` (D5).**
- **Examples are never run in CI** — not the curl/cli/go/python examples, not against a booted stack. Only compile/syntax checks via `server check`.
- No job runs `make published-deps-check` (it runs only in `release.sh`); root `make check` also omits it (consistent with README, but worth knowing).
- `release.yml` triggers on `server/v*`, `bindings/{go,python}/v*`, `sdks/{go,python}/v*` → `scripts/ci/release.sh`; behavior verified against README claims (D-list 3.1 "Verified-OK").

### 4.3 Pre-commit (`.pre-commit-config.yaml`)

Exactly two local hooks: `golangci-lint fmt` (files `\.go$`) and `ruff format --force-exclude` (files `^(bindings/python|sdks/python|server)/.*\.py$`). **Zero documentation checks** — no link check, no public-surface check, no changelog lint. Docs are verified only in CI.

### 4.4 Doc verification beyond `check-doc-links.sh`

Yes, one more: `server/scripts/verify-public-surface.py`, run by `make -C server public-surface-check` (part of `server check`, hence the CI `server` job). It extracts source-declared public surfaces — JSON config fields from `internal/config/config.go`+`snapshot.go`, HTTP routes from `*handler.go` + `cmd/control/runtime.go`, metric names from `internal/{control,egress}/metrics.go`, and flags from `internal/cli/cli.go` + `cmd/{control,egress}/main.go` — and fails if any is absent from `docs/public/**.md`. This is a genuine code↔docs contract check; it is server-scoped only (no SDK coverage) and is the only mechanism that could catch a flag/route/metric/env-field dropping out of the docs.

---

## 5. TOP 15 GAPS RANKED BY ONBOARDING IMPACT

1. **[End user, first command fails] `cli.md:6` build path is wrong.** `go build -o ./bin/straw ./cmd/straw` "from the repository root" cannot work; the package is `server/cmd/straw`. Every copy-paste of the CLI page's first command fails. (D1)
2. **[Operator, required-check illusion] `ok` CI job excludes the `stack` job** (`ci.yml:171`), so the repo's only end-to-end smoke test can fail while the mandated `CI / ok` stays green; README:82-83 and test-strategy.md:11 both describe the aggregation as covering everything that ran. Merges with broken stacks are invisible to anyone who follows the docs. (D5)
3. **[Developer, contradictory workflow] development.md (PRs: branch, issue-first, "before opening a pull request") + `.forgejo/pull_request_template.md` + CI `pull_request` trigger vs root AGENTS.md's "commit and push directly to main. Do not create feature branches or pull requests."** A newcomer gets two incompatible contribution models; the wiki shows the team uses direct push. (D7)
4. **[Operator, first command fails] `server/deploy/local/README.md:5-7,18`** says "From the repository root: `make dev`" / "stop it with `make down`"; the root Makefile has no such targets (they are `server/` targets). quickstart.md and development.md do it right, so the local-stack README is the outlier that traps whoever opens it first. (D3)
5. **[End user, version confusion at install] `sdk.md:48`** blesses "The exact `v0.4.0` Go tag" two lines after telling the reader to install `@v0.5.0`; no `sdks/go/v0.4.0` tag exists. The canonical compatibility doc says v0.5.0. (D2)
6. **[Operator, canonical doc distrust] `COMPATIBILITY.md:75` "all 79 profile definitions"** vs 76 names listed in the same section and 76 entries in `MappedTLSClients` (doc list and code match 1:1). The fingerprint list is a trust surface for anti-detection users; the prose count is wrong. (D4)
7. **[End user + SDK consumers, dependency mismatch] `sdks/go/go.mod:8` pins `bindings/go v0.5.0`** while COMPATIBILITY.md:12 declares `v0.5.1` as the supported tag under the "Exact tag in go.mod" rule — and main-branch SDK code already assumes the post-v0.5.1 binding behavior. Standalone SDK installs get an unpinned-by-matrix binding. (D6)
8. **[End user, API discoverability] `api/admin.md` and `api/receipts.md` are linked from zero documents** (not even by index.md or by the workflow pages that describe the same surface). Receipt and admin REST references are dead ends. (D8)
9. **[End user, CLI discoverability] `cli.md` is absent from index.md "Start here" and from quickstart's "Next" links** (quickstart's "try the CLI and SDKs" resolves to sdk.md only); its only in-repo inbound link is an internal agent skill. Combined with gap 1, the CLI is both hard to find and broken on arrival. (D8)
10. **[Developer, toolchain ambiguity] development.md:8 "Go at the exact version declared by `go.mod`"** with three different `go` directives across modules and no mention of `.tool-versions` (the actual pin) or of buf/protoc required by `make generate`. First-time `make generate` will fail for anyone installing "the version in go.mod" of the wrong module. (D13)
11. **[Repo-wide, invisible rot] No documentation check in pre-commit** (only gofmt + ruff-format), and `check-doc-links.sh` skips anchors, absolute URLs, and code-span content — while cross-file anchors are used in at least 5 places and external `git.kwilabs.net` source links are used in egress_worker.md. All five checked anchors resolve today, but nothing would catch drift. (D9-verify/§4.3)
12. **[Developer, scattered cross-project flow] the proto→bindings→SDK→server change procedure (regenerate, commit bindings, update COMPATIBILITY.md, `published-deps-check`, release ordering "bindings before SDKs")** is split across root AGENTS.md, root README:103, COMPATIBILITY.md, and development.md, with development.md (the page a contributor is pointed to) covering only the server. No single page states the full contract-change flow. (Journey §2.3)
13. **[Operator, matrix drift at release time] COMPATIBILITY.md:14 pins Python SDK `v0.2.1`** while main's `pyproject.toml` is at proposed `v0.3.0` with the worker/`straw-protos` removal; nothing in the release workflow enforces a matrix update, so the next Python tag ships the matrix stale unless a human remembers. (D10)
14. **[Trust, cosmetic but canonical] `proto/README.md:13-14` duplicate sentence** on the protocol project's front page, and root README:79's "runs both jobs" (three jobs list the workflow path). Small, but both sit on the most-cited governance pages. (D9, D5)
15. **[Everyone, front-door gaps] no root `CONTRIBUTING.md`** (only the 3-line `server/CONTRIBUTING.md` pointer), and index.md "Start here" omits 9 of 21 public pages (sdk, cli, proxy-ingress, egress_worker, object-storage-receipts, test-strategy, documentation-policy, api/admin, api/receipts); the four ADRs in `server/docs/decisions/` and the whole `wiki/` tree have zero inbound links. First impressions: no contribution entry point, and the manual's table of contents is half-empty. (D8, journey §2.3)
