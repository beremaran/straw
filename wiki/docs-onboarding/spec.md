# Spec — comprehensive documentation: three onboarding paths

Opened 2026-11-28. Baseline `main` = `bdfea356`. Sources: [docs audit 2026-11-28](../docs-audit-2026-11-28.md)
(subagent audit of all 58 Markdown files), user decisions recorded in [docs-onboarding](../docs-onboarding.md).

## Problem Statement

A person new to Straw cannot reliably reach their first success from the repository's documentation, on any of
the three journeys:

- **End user** (application developer routing traffic through Straw): the CLI page's first command fails
  (wrong build path), the SDK page blesses a Go tag that does not exist on the module path shown two lines
  above it, and two API reference pages (admin, receipts) are unreachable from any other document.
- **Operator** (deploys and runs Straw): the local-stack README's two make invocations fail (wrong working
  directory), the canonical compatibility matrix disagrees with its own list and with `go.mod` pins, and the
  "one required check" the docs mandate silently excludes the only end-to-end stack test.
- **Developer** (contributes code): there is no root contribution entry point, the contributor handbook
  describes a PR workflow that the repository's agent guide forbids (trunk-based direct push is the recorded
  practice), and the toolchain instructions point at `go.mod` lines instead of the actual `.tool-versions` pin.

The existing manual (`server/docs/public`, 18 pages) is deep and — per the audit — accurate in its claims;
the failures are at the seams: entry points, cross-links, a small number of stale claims, and the absence of
any verification of the documented examples.

## Solution

Restructure the documentation into a single top-level `docs/` tree organized by persona (user decision,
2026-11-28), so each of the three journeys has one front door that reaches a working outcome:

```
docs/
  index.md                      # router: three paths + manual map
  architecture.md               # shared runtime design
  end-users/
    index.md                    # choose an interface → first request
    quickstart.md  request-api.md  proxy-ingress.md  cli.md
    sdk-go.md  sdk-python.md  receipts.md  egress-worker.md
  operators/
    index.md                    # deploy → configure → secure → operate
    installation.md  configuration.md  operations.md  security.md
    runtime-administration.md  admin-api.md  object-storage-receipts.md
  developers/
    index.md                    # clone → toolchain → first change → release
    development.md  test-strategy.md  documentation-policy.md
    decisions/                  # ADRs 0001–0004 (moved from server/docs/decisions)
```

The existing manual moves into this tree (expand–contract: new tree built beside the old, all links rewired
in one atomic commit, old tree deleted). In place of the move, the three persona `index.md` pages and the
router are written as first-success paths. All audited rot is fixed. CI's stack job starts executing the
shipped examples against the Compose stack, so documented commands cannot rot silently.

## User Stories

1. As an end user, I want to clone the repo and send my first request through the local stack by following one
   page, so that I can see Straw work before I commit to integrating it.
2. As an end user, I want the CLI page's first command to actually work when I copy-paste it, so that I never
   start my onboarding with a failure.
3. As an end user, I want the SDK page to name only versions that exist for the module path it shows, so that
   I can install with confidence.
4. As a Go end user, I want a Go SDK usage guide (install, request options, streaming, receipts) on its own
   page, so that I don't have to read through the Python material.
5. As a Python end user, I want a Python SDK usage guide on its own page, so that I can find the REST client
   examples for my language directly.
6. As an end user who discovers receipts, I want the receipts workflow page to point at the receipts REST API
   reference, so that I can call the endpoints without hunting.
7. As an end user who discovers runtime administration, I want the admin workflow page to point at the admin
   API reference, so that the API surface is one click away.
8. As an end user, I want to choose between the REST request API, the forward-proxy/CONNECT ingress, the SDKs,
   and the CLI from one comparison page, so that I pick the interface that fits my application.
9. As an end user, I want the quickstart's "next steps" to include the CLI, so that every shipped interface is
   reachable from the happy path.
10. As an operator, I want the local-stack README to give me commands that work from the directory it tells me
    to run them in, so that `docker compose` comes up on the first try.
11. As an operator, I want a single operator front door that takes me deploy → configure → secure → monitor →
    upgrade, so that I don't have to guess which of six pages to open first.
12. As an operator validating an upgrade, I want the compatibility matrix to agree with the code, its own
    profile list, and the `go.mod` pins, so that the canonical doc is worth trusting.
13. As an operator, I want the docs to state exactly which jobs the required `CI / ok` check aggregates and
    which jobs are advisory, so that my confidence in a green build matches its actual coverage.
14. As an operator, I want the release documentation to tell me that the compatibility matrix must be updated
    in the same commit that cuts a tag, so that the matrix never ships stale.
15. As a developer, I want a root CONTRIBUTING.md that is the first thing I find, so that I don't have to
    discover the 3-line pointer buried in `server/`.
16. As a developer, I want the contributor workflow documented to match the repository's actual trunk-based
    practice (commit and push to main), so that I don't open a pull request the team never asked for — or
    push directly when the docs told me not to.
17. As a developer, I want the toolchain section to name the actual pin (`.tool-versions`) and the exact tools
    `make generate` needs (buf, protoc, protoc-gen-go), so that my first regeneration works.
18. As a developer changing the protocol, I want one page that states the full cross-project contract-change
    flow (edit `proto/` → regenerate → commit bindings → update COMPATIBILITY.md → published-deps check →
    release ordering), so that I don't have to reconstruct it from four files.
19. As a developer, I want the ADRs linked from the developer path and the architecture page, so that the
    recorded decisions (trust boundary, required services, stream invariants, receipts) are findable.
20. As a developer, I want the test strategy page to describe the CI jobs truthfully, so that I know what a
    green run proves.
21. As a maintainer, I want the shipped examples executed by CI against a booted stack, so that a broken
    example is caught at merge time instead of onboarding time.
22. As a maintainer, I want the docs-link check to keep passing on every commit, including mid-restructure,
    so that the reorganization never ships a dead link.
23. As a maintainer, I want the code↔docs contract check (public surface) to keep passing against the new
    docs tree, so that the strongest docs guardrail survives the move.
24. As a maintainer, I want the doc-writing agent skill, the server agent guide, and the documentation issue
    template to reference the new documentation locations, so that future doc updates land in the right place.
25. As any reader, I want the root README to point at the documentation front door, so that the repo's front
    page routes to the manual instead of restating it.

## Implementation Decisions

- **New top-level `docs/` tree, persona-organized** (user decision 2026-11-28). `server/docs/public` content
  moves into `docs/{end-users,operators,developers}` per the map above; `server/docs/decisions` moves to
  `docs/developers/decisions`. `server/docs` is deleted in the same commit.
- **Pages move with identity preserved.** Each manual page keeps its title, front matter (`slug:`), and
  content, except where an audited defect requires a change: `cli.md` build path (D1), `sdk.md` version claim
  (D2, plus the split into `sdk-go.md`/`sdk-python.md`), `development.md` rewrite (D7 trunk-based workflow,
  D13 toolchain pin, cross-project flow), `test-strategy.md` ok-job sentence (D5), `deploy/local/README.md`
  working directory (D3), `COMPATIBILITY.md` profile count (D4), pin/matrix wording (D6), matrix-update
  process note (D10), `proto/README.md` duplicated sentence (D9), root README CI section (D5 stale job count).
  No other page is rewritten as part of the restructure.
- **Trunk-based development is the documented workflow.** Root `AGENTS.md` is canonical and the wiki records
  the team's actual practice (direct push, main protection removed 2026-11-27). `development.md` and
  `.forgejo/pull_request_template.md` are aligned to it: direct push to main is the norm; the PR template
  remains as an optional mechanism, rewritten to match.
- **`COMPATIBILITY.md` states 76 profiles** ("adapts 76 profile definitions from `tls-client` v1.15.1"),
  matching its own list and the code. The sdks/go → bindings/go pin mismatch is documented as-is: sdks/go
  v0.5.0 pins bindings/go v0.5.0; v0.5.1 is the canonical no-code re-release; the pin bump rides the next
  sdks/go release (deferred; no releases in this work).
- **`CI / ok` aggregation is not changed in this work.** The 2026-11-27 sprint decision explicitly deferred
  promoting the advisory `stack` job into the required check until it proves stable on a live runner (runner
  provisioning was in progress at that time). Instead, the docs describe the real aggregation: `ok` =
  `libraries` + `server`; `stack` runs on deploy/CI-related changes and is advisory. Promoting `stack` into
  `ok` (with skip-tolerant aggregation) is a recorded follow-up, gated on runner stability.
- **Guardrail (user decision): CI executes the shipped examples.** The `stack` job's smoke script runs the
  curl and CLI examples from `server/examples/` against the booted Compose stack; a failing example fails the
  job. The Go example stays compile-checked (needs module wiring); the Python example stays syntax-checked in
  the libraries job. The `server/Makefile` `scripts-check` multi-operand `bash -n` trap is fixed (loop over
  files).
- **Restructure is one atomic commit** (expand–contract): new tree + link rewrites + inbound-link updates +
  `server/docs` deletion land together, so every commit on `main` passes `scripts/check-doc-links.sh`.
- **Inbound references updated in the move commit:** root README, COMPATIBILITY.md, `server/AGENTS.md`,
  `server/README.md`, `server/CONTRIBUTING.md`, `server/.agents/skills/update-straw-documentation/SKILL.md`
  (its IA section), `.forgejo/ISSUE_TEMPLATE/documentation.yml` (if it names paths), and
  `server/scripts/verify-public-surface.py` (docs paths; the code↔docs contract check must keep passing).
- **Medium and delivery:** spec and tickets live in this wiki (no Forgejo API token; wiki is the established
  planning medium). Delivery is small commits to `main` + push (trunk-based; no PRs, no feature branches).
  Subagents work in detached worktrees under `/tmp/opencode/` and never push; the chief reviews, runs focused
  checks, and commits each workstream as one verifiable unit.
- **New content is limited to:** root `CONTRIBUTING.md`, the four `docs/**/index.md` path pages, and the
  `sdk-go.md`/`sdk-python.md` split. Everything else is move + fix.

## Testing Decisions

- **Docs verification per commit:** `scripts/check-doc-links.sh` via `make docs-links` (covers every `.md` in
  the repo, including the wiki). The move commit additionally runs `make -C server check` (includes
  `public-surface-check` against the new paths) and root `make check` before push.
- **Example execution:** the extended stack job is run locally with Docker before the commit (Docker 29.8.2
  on this box) and is the CI acceptance. A deliberately broken example must fail the job (verified by
  mutation before restoring).
- **Prior art:** W1 docs-sweep (2026-11-27) established the docs-links guardrail; `verify-public-surface.py`
  is the existing code↔docs contract check (server-scoped); `stack-smoke.sh` is the existing end-to-end seam.
  All are reused, none is newly invented.

## Out of Scope

- **Releases.** No tags are cut; the bindings pin bump and the Python v0.3.0 release remain deferred
  follow-ups (2026-11-27 decision).
- **`CI / ok` aggregation change** (deferred per 2026-11-27 decision; see follow-up).
- **Deduplicating the product-boundary statement** (stated consistently in 6 places; drift risk noted in the
  audit, dedup is churn for zero current defect).
- **Docs site hosting/build.** Pages keep their `slug:` front matter; deploying a site is a separate concern.
- **Orphan-page and anchor checks** (user did not select them; the link checker's known blind spots are
  recorded in the audit).
- **The `wiki/` tree stays internal** tribal knowledge; no public-doc inbound links are added to it.
- **Go example execution in CI** (module wiring; stays compile-checked).

## Further Notes

- Defect references (D1–D14, D5-docs, D7, D10, D13) are from the [audit](../docs-audit-2026-11-28.md); the
  audit's verified-OK spot checks mean most pages move verbatim.
- Runner status on the Forge instance is unknown as of 2026-11-28 (2026-11-27: none active; user
  provisioning). If no runner exists when CI work lands, acceptance is local Docker run + a pending live-
  run observation, recorded in the tracking page.
- Known traps from the 2026-11 sprint (see decisions page): `PATH` must include `~/.local/bin` before make
  targets; an empty `/tmp/.git` directory breaks `go build` (verify before dispatching); after deleting
  package contents run `find . -type d -empty` (Python namespace detection); `check-generated` ordering does
  not apply (no proto changes in this work).
