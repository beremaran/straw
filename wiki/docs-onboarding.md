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
| 04 | [manual-move](docs-onboarding/tickets/04-manual-move.md) | expand–contract: manual → `docs/` per spec IA map; ADRs → `docs/developers/decisions`; all link rewrites; inbound updates (AGENTS, skill, issue template, verify-public-surface.py); delete `server/docs` | blocked by 01, 02, 03 |
| 05 | [persona-paths](docs-onboarding/tickets/05-persona-paths.md) | `docs/index.md` router; end-users/operators/developers `index.md` first-success path pages; root README front-door pointer | blocked by 04 |
| 06 | [ci-examples](docs-onboarding/tickets/06-ci-examples.md) | stack job executes curl + CLI examples against the Compose stack; fix `scripts-check` multi-operand `bash -n` trap; D5-docs: root README CI section + test-strategy.md ok wording to match the real aggregation | **landed** `e51221fb` + `8cb473b3` (live-run acceptance pending) |
| — | final gate (chief) | root `make check` green; wiki updates (this page, index, repo-overview supersede note) | pending |

## Conventions for this workstream

- Subagents work in detached worktrees under `/tmp/opencode/straw-docs-*`, never push; chief reviews, runs
  focused checks, and commits + pushes each workstream as one small unit to `main` (trunk-based).
- `export PATH="$HOME/.local/bin:$PATH"` before any make target (wiki trap, 2026-11-27).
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
