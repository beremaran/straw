# Sprint 2026-11: address review defects

Started 2026-11-27 by the chief-of-staff session. Baseline `main` = `48a5554c`.
Goal: fix every item in [review-2026-11-27](review-2026-11-27.md) "Defects".
Decisions in [2026-11-27 sprint decisions](decisions/2026-11-27-sprint-decisions.md).

## Workstreams

| ID | Branch | Scope | Status |
| --- | --- | --- | --- |
| W1 docs-sweep | `fix/docs-sweep` | COMPATIBILITY.md version matrix → real tags; root README cross-check; `scripts/check-doc-links.sh` + root Makefile `docs-links` target in `check-libraries` | pending |
| W2 control-fixes | `fix/control-auth-warning` | startup warning on empty STRAW_AUTH_TOKEN (+ docs); unexport test-only `InsecureSkipVerify`; move orphaned CHANGELOG bullet into Unreleased | pending |
| W3 sdk-parity | `feat/sdk-parity` | Python streaming `download_receipt`; Go `WithTimeout`; egress-worker example in sdks/go; all sdks/* doc-rot fixes; missing Python type hint | pending |
| W4 hygiene | (git ops, no commit) | delete 520 merged local branches; prune origin (merged + `t3/*`,`haiku/pr-*`,`drain/*`,`tmp/*`,`worktree-wf_*`); remove import remotes + stale remote-tracking refs; delete dead `server/integration/` and stray `__pycache__`/`egg-info` | pending |
| W5 protocol-surface | `feat/remove-dormant-policy-fields` | remove `DestinationPolicy` fields 10/11 + both enums from wire (reserved), regenerate bindings, update server code/docs/conformance fixtures/changelogs (cross-project commit) | pending — after W1–W4 merge |
| W6 ci-improvements | `feat/ci-path-filters-smoke` | job-level `paths` filters in ci.yml; stack-smoke job (docker runner: compose up → REST+proxy+CONNECT assertions → down); update README CI section + test-strategy.md to match | pending — after W1–W4 merge |

Merge order: W1, W2, W3, W4 (each merged to main + pushed individually), then W5 ∥ W6, then final `make check`.

## Conventions for this sprint

- Subagents work in worktrees under `/tmp/opencode/straw-*`, never push; chief-of-staff merges + pushes.
- Every code change runs its project's `make check` (PATH must include `~/.local/bin`) before commit.
- Python changes formatted with `uv run ruff format .` from repo root before commit.
- Changelog entries required for behavior changes (server, sdks, proto as applicable).

## Log

- 2026-11-27: sprint opened; wiki created; workstreams defined; W1–W4 dispatched.
