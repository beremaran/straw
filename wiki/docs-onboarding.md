# Docs onboarding (2026-11)

Opened 2026-11-28 by the chief-of-staff session. Baseline `main` = `bdfea356`.
Goal: comprehensive documentation for the three onboarding journeys — developer, operator, end user — each
reaching first success. Source of truth for the current doc state: [docs audit 2026-11-28](docs-audit-2026-11-28.md).
Spec: [docs-onboarding/spec.md](docs-onboarding/spec.md). Tickets: [tickets/](docs-onboarding/tickets/).

## User decisions (2026-11-28)

1. **Structure:** new top-level `docs/` tree organized by persona (end users / operators / developers);
   content moved and merged from `server/docs/public`.
2. **Depth:** all three personas to first success; fix all audited rot; major content gaps filled.
3. **Guardrails:** CI runs the shipped examples (stack job executes the curl + CLI examples). No orphan-page
   check, no repo-wide docs-update rule this pass.

## Workstreams

| ID | Ticket | Scope | Status |
| --- | --- | --- | --- |
| 01 | [rot-fixes](docs-onboarding/tickets/01-rot-fixes.md) | D1 cli.md build path; D3 deploy/local README make targets; D4/D6/D10 COMPATIBILITY.md; D9 proto/README duplicate | **landed** `64b31159` |
| 02 | [developer-entry](docs-onboarding/tickets/02-developer-entry.md) | root CONTRIBUTING.md; development.md rewrite (D7 trunk-based, D13 toolchain, cross-project flow); PR template alignment | **landed** `93244435` |
| 03 | [end-user-fixes](docs-onboarding/tickets/03-end-user-fixes.md) | sdk.md → sdk-go.md + sdk-python.md incl. D2 version fix; quickstart Next links (CLI); admin/receipts API inbound links | **landed** `f52a747e` |
| 04 | [manual-move](docs-onboarding/tickets/04-manual-move.md) | expand–contract: manual → `docs/` per spec IA map; ADRs → `docs/developers/decisions`; all link rewrites; inbound updates (AGENTS, skill, issue template, verify-public-surface.py); delete `server/docs` | **landed** `21196c9d` (+ path repair `8655f926`) |
| 05 | [persona-paths](docs-onboarding/tickets/05-persona-paths.md) | `docs/index.md` router; end-users/operators/developers `index.md` first-success path pages; root README front-door pointer | **landed** `5742df1a` |
| 06 | [ci-examples](docs-onboarding/tickets/06-ci-examples.md) | stack job executes curl + CLI examples against the Compose stack; fix `scripts-check` multi-operand `bash -n` trap; D5-docs: root README CI section + test-strategy.md ok wording to match the real aggregation | **landed** `e51221fb` + `8cb473b3` (live-run acceptance pending) |
| — | final gate (chief) | root `make check` green; wiki updates (this page, index, repo-overview supersede note) | **done** 2026-11-28 |

## Conventions for this workstream

- Subagents work in detached worktrees under `/tmp/opencode/straw-docs-*`, never push; chief reviews, runs
  focused checks, and commits + pushes each workstream as one small unit to `main` (trunk-based).
- Make targets assume the pinned tools are on `PATH`; local installs land in `~/.local/bin`, which is
  already on this shell's `PATH` (the old export directive was a stale no-op — retro 2026-11-28, finding 3).
- Every commit keeps `make docs-links` green; ticket 04 additionally runs `make -C server check` + root
  `make check` before push.
- Docs-only changes except ticket 04 (`verify-public-surface.py` paths) and 06 (Makefile + CI script).
- Verify `/tmp/.git` is absent before dispatching Go-touching work (buildvcs trap, 2026-11-27).

## Log

- 2026-11-28: opened. Audit completed (58 md files; defects D1–D14; top-15 gaps ranked). User decisions
  captured (structure/depth/guardrails). Spec written; tickets 01–06 drafted; pending user approval of the
  task graph.
- 2026-11-28: user approved the task graph as-is and confirmed trunk-based as the documented workflow.
  D5-docs scope moved from ticket 01 to 06 (the ticket that owns CI truth, to avoid same-paragraph edits in
  wave 1). Wave 1 (tickets 01, 02, 03, 06) dispatched in parallel detached worktrees.
- 2026-11-28: ticket 01 landed as `64b31159` (all six fixes verified against source by the implementer;
  minimal-diff review passed). Ticket 02 landed as `93244435` (CONTRIBUTING.md new; development.md rewritten
  with toolchain table, trunk-based section, cross-project flow; PR template reframed). Both cherry-picked
  cleanly; `make docs-links` green in both worktrees. 03 and 06 still running.
- 2026-11-28: ticket 03 landed as `f52a747e`. Review passed the three judgment calls: (1) server/README.md
  sdk link fix was unavoidable (repo-wide link checker); (2) egress_worker.md v0.4.0 → v0.5.1/v0.5.0 matches
  the matrix — correct bump; (3) operations.md:431 `v0.4.0` left alone — it is the historical protocol-minor-2
  rollout procedure, accurate as written. Inbound-reference list for ticket 04 verified by grep and appended
  to the ticket (adds SECURITY.md, server/CHANGELOG.md, server/ROADMAP.md, server/examples/README.md,
  scripts/ci/stack-smoke.sh, root CONTRIBUTING.md; confirms root README + COMPATIBILITY.md + issue template
  need no change). 04 dispatched.
- 2026-11-28: ticket 06 landed as `e51221fb` (+ follow-up `8cb473b3`: stack job `paths` filter now includes
  `server/examples/**`, so the guardrail triggers on its own subject — gap flagged by the implementer).
  Verification was strong: local Docker run of the extended smoke script passed (REST, CONNECT, curl + CLI
  examples all 200), both mutation tests confirmed (broken example fails the job; the old `bash -n` trap was
  empirically reproduced before the fix). Setup: the docker runner ships no Go, so the stack job gained a
  pinned `setup-go` step (the CLI example builds `server/cmd/straw`). **Live-run acceptance pending: no
  Forgejo runner is active** (2026-11-28 13:10, run 83950 `waiting`; all recent runs cancelled/stale).
  Watcher automation `aut_2209387a5001eYDnhDW74v7h7D` (30 min cadence, expires 2026-11-29 13:14) will report
  when a runner picks up a run newer than 83950.
- 2026-11-28: ticket 04 landed as `21196c9d` (cherry-pick of worktree commit `ce6daf8a`): 24 pages + 4 ADRs
   moved per the spec IA map, `server/docs` deleted, 12 inbound files updated, `verify-public-surface.py`
   repointed. Chief review passed; the cherry-pick auto-merged `docs/developers/test-strategy.md` and
   `scripts/ci/stack-smoke.sh` (worktree base `a2114b16` predates ticket 06). The gate caught a merge-race
   defect: 06 had written `../../examples/README.md` relative to test-strategy.md's old location, which
   dangled after the move — fixed and folded into the path-repair commit `8655f926`, which also swept the
   residual `docs/public` references (3 code spans in development.md, ~37 Go/comment path refs;
   `server/CHANGELOG.md:68` left as history). `make docs-links` green. Lesson codified: re-run
   `make docs-links` after every cherry-pick that merges work touching the same file at different base
   commits.
- 2026-11-28: mid-workstream retro; five findings, all approved by the user, all applied. (1) The pre-commit
   config existed but was unwired — no local guardrail ran between commit and the public trunk. Added a
   `docs-links` hook to `.pre-commit-config.yaml`, documented `pre-commit install` in development.md and the
   agent guide, and installed + ran the hooks in the main checkout (all three pass repo-wide; both follow-up
   commits went through the new hook). (2) Machine-wide traps lived in this repo's wiki while
   `~/.config/opencode/AGENTS.md` was empty — the two machine facts (the `/tmp/.git` buildvcs trap, tools in
   `~/.local/bin` on `PATH`) now live there. (3) The PATH export directive was a stale no-op (agent shell
   already has `~/.local/bin`; `make docs-links` passes without the export) — replaced with a precondition
   line in development.md and corrected the convention above. (4) CI runner state was behind manual API
   discovery — new `scripts/ci/runner-status.sh` (anonymous runs endpoint; the runners endpoint 404s
   anonymously, the API ignores its `limit` parameter, and dead-runner runs stay `running` forever, so the
   state is inferred from the ten newest runs with a 24 h freshness window) plus a README pointer. (5) The
   invariant "a job's `paths:` must cover every file its steps read or execute" was missing from the
   workflow — stated in the `.forgejo/workflows/ci.yml` header. Repo commits: `e8a1a7db` (pre-commit wiring +
   setup docs) and `fdd1313b` (runner-status + invariant + README pointer); machine notes written outside the
   repo.
- 2026-11-28: landed worktrees 01–04 and 06 removed. Ticket 05 (the last ticket) dispatched in a fresh
  worktree `/tmp/opencode/straw-docs-05` at `b82f9c43` (includes the retro fixes); session
  `ses_ddf21f504ffeaufMtkngYJ7fCy`. Its arrival triggers the chief's final gate.
- 2026-11-28: ticket 05 landed as `5742df1a` (cherry-pick of worktree commit `78eaecc1`). Chief review
  re-verified independently of the implementer's report: own orphan grep (all 26 non-router pages linked from
  `docs/index.md`), all 11 cross-file anchors against actual headings (including the `####`-level
  `#scrape-and-alert-examples`), the Go 1.26.5 pin against `.tool-versions`, the quickstart "no language
  toolchain or database" claim against quickstart.md:11, and release order against the agent guide. Judgment
  calls accepted: manual map grouped by location; front-page mermaid kept; the dropped boundary paragraph's
  content is covered by What Straw does/does not do + ADR 0002/0004; interface comparison as a list in the
  manual's prevailing style. `make docs-links` green after the cherry-pick.
- 2026-11-28: chief's final gate. Root `make check` green — after one false alarm: golangci-lint's result
  cache (`~/.cache/golangci-lint`) replayed issues from the deleted `/tmp/opencode/straw-docs-04` worktree,
  failing with dead-path references and generated-file issues the `generated_file_filter` could no longer
  suppress (it cannot read a file that no longer exists). `golangci-lint cache clean` + full re-run: green.
  Trap recorded in the machine notes (`~/.config/opencode/AGENTS.md`). Wiki close-out: this page, the
  repo-overview docs-layout supersede note; the wiki index already linked this workstream.
- 2026-11-28: Forgejo runner back online (user configured it). Run 83954 (wiki commit, mid-setup) failed in
  all three jobs — presumed setup-related and superseded by the next run; the anonymous API exposes no job
  logs, so its root cause is not recorded. **Ticket 06 live-run acceptance still pending:** the `stack` job
  triggers only on `server/deploy/**`, `.forgejo/**`, `scripts/ci/**`, or `server/examples/**`; no such change
  is planned in this workstream, so acceptance lands with the next push touching those paths (or a manual
  dispatch if a `workflow_dispatch` trigger is ever added). All watcher automations completed.
- 2026-11-28: user approved adding a `workflow_dispatch` trigger to `ci.yml` (on-demand runs, e.g. re-testing
  `stack` without a path-matching change). The push carrying it touches `.forgejo/**`, so it triggers all three
  check jobs plus `ok` — the first live run of the post-restructure CI, and the vehicle for ticket 06's
  live-run acceptance. Note: at push time the previous run (83962, close-out commit) was still `waiting` and
  is superseded by this one via the `cancel-in-progress` concurrency group; the required-check live
  confirmation therefore rides on this run as well.
