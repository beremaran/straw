# Sprint 2026-11: address review defects

Started 2026-11-27 by the chief-of-staff session. Baseline `main` = `48a5554c`.
Goal: fix every item in [review-2026-11-27](review-2026-11-27.md) "Defects".
Decisions in [2026-11-27 sprint decisions](decisions/2026-11-27-sprint-decisions.md).

## Workstreams

| ID | Branch | Scope | Status |
| --- | --- | --- | --- |
| W1 docs-sweep | `fix/docs-sweep` | COMPATIBILITY.md version matrix → real tags; root README cross-check; `scripts/check-doc-links.sh` + root Makefile `docs-links` target in `check-libraries` | **merged 2026-11-27** (`45bb74d1` → main `5a2bf41c`) |
| W2 control-fixes | `fix/control-auth-warning` | startup warning on empty STRAW_AUTH_TOKEN (+ docs); unexport test-only `InsecureSkipVerify`; move orphaned CHANGELOG bullet into Unreleased | **merged 2026-11-27** (`e48b6c80`, `make -C server check` green) |
| W3 sdk-parity | `feat/sdk-parity` | Python streaming `download_receipt`; Go `WithTimeout`; egress-worker example in sdks/go; all sdks/* doc-rot fixes; missing Python type hint | **merged 2026-11-27** (`3a360f70`) |
| W4 hygiene | (git ops, no commit) | delete 520 merged local branches; prune origin (merged + `t3/*`,`haiku/pr-*`,`drain/*`,`tmp/*`,`worktree-wf_*`); remove import remotes + stale remote-tracking refs; delete dead `server/integration/` and stray `__pycache__`/`egg-info` | **done 2026-11-27** |
| W5 protocol-surface | `feat/remove-dormant-policy-fields` | remove `DestinationPolicy` fields 10/11 + both enums from wire (reserved), regenerate bindings, update server code/docs/conformance fixtures/changelogs (cross-project commit) | **merged 2026-11-27** (`fb9ecefa`, root `make check` green) |
| W6 ci-improvements | `feat/ci-path-filters-smoke` | job-level `paths` filters in ci.yml; stack-smoke job (docker runner: compose up → REST+proxy+CONNECT assertions → down); update README CI section + test-strategy.md to match | **merged 2026-11-27** (`12b9c307`); runner acceptance pending live CI run |

Merge order: W1, W2, W3, W4 (each merged to main + pushed individually), then W5 ∥ W6, then final `make check`.

## Conventions for this sprint

- Subagents work in worktrees under `/tmp/opencode/straw-*`, never push; chief-of-staff merges + pushes.
- Every code change runs its project's `make check` (PATH must include `~/.local/bin`) before commit.
- Python changes formatted with `uv run ruff format .` from repo root before commit.
- Changelog entries required for behavior changes (server, sdks, proto as applicable).

## Follow-ups

- **User decision needed**: 7 unmerged branches remain on origin (not agent-workflow patterns, so kept):
  `docs/issue-119`, `docs/issue-130`, `fix/round-robin-tie-break`, `hotfix/admin-test-current`,
  `hotfix/unused-strings-import`, `lean-out`, `repo/issue-99`. ~35 local unmerged branches also remain
  (harvester/playwright/migration/issue lineage); deletion manifests in /tmp/opencode/w4-*.
- **sdks/go pins bindings/go v0.5.0** — the tag whose release run failed (v0.5.1 is the canonical
  no-code re-release). Bump the pin to v0.5.1 at the next sdks/go release (needs a release, deferred).
- **CI runner acceptance of job-level `paths:` keys is unverified** (W6). Run 83914 (W6 push) was
  cancelled by cancel-in-progress before it ran (the W3 push superseded it). The next run (W3 push,
  head 937b974c, sdks/** only) is the live test: expect libraries+server to run and `stack` to be
  skipped; a config-level failure would mean the key is unsupported → fallback is to drop job-level
  paths (jobs always run) and keep the stack job. Watcher automation: aut_21b0802c1001FxW2YrgLzZx2NU.
- **Stack job is advisory**: not in `ok`'s `needs` yet; add once it proves stable on the real runner.
- **sdks/python/CHANGELOG.md is missing a `v0.2.1` section** (tag sdks/python/v0.2.1 exists) —
  noted by W3, out of its scope; small follow-up.
- **Trap (environmental): empty leftover dirs are invisible to git but break Python namespace
  detection.** The removed worker left an empty `sdks/python/straw/egress/` dir on the main checkout
  (git tracks no empty dirs); `tests/test_public_surface.py` asserts
  `find_spec("straw.egress") is None` and it FAILED on the main checkout while passing in fresh
  worktrees. Deleted 2026-11-27. Rule: after deleting package contents, `find . -type d -empty`
  before running Python checks.

## Log

- 2026-11-27: sprint opened; wiki created; workstreams defined; W1–W4 dispatched.
- 2026-11-27: W1 merged (matrix fixed to v0.5.1/v0.5.0, README fixed, docs-links check added to
  check-libraries; tree had zero broken md links). W4 done: 519 local + 118 origin merged branches deleted
  (the unmerged agent-workflow population was local-only; 0 pattern matches on origin), 2 import remotes +
  3 stale remote-tracking refs removed, dead `server/integration/`, `server/examples/python/`, all stray
  `__pycache__`/`egg-info`/`.ruff_cache` removed. Local `drain/pr237` + `drain/tmp` force-deleted after
  verifying their unique commits duplicate already-merged PR work.
- 2026-11-27: W5 + W6 + W3 merged; root `make check` green on the merged tree after deleting the empty
  `sdks/python/straw/egress/` ghost dir (W4 left it; Python namespace detection broke the public-surface
  test on the main checkout only — see Trap note).
- 2026-11-27: W5 retro run. Pursued: deleted stray empty `/tmp/.git` (Go buildvcs trap, hit by W2/W3/W5),
  added a one-line diagnostic hint to `check-generated`'s failure path, recorded throwaway-Go-program note.
  Rejected: gofmt pre-gate (existing gci guardrail already worked).
- 2026-11-27 (corrected): **No runners were active on the Forge instance** — that is why CI runs
  83909–83917 never executed (cancel-in-progress cancelled each superseded run while waiting; an earlier
  "congested queue" interpretation was wrong). The user is setting up runners. Run 83918 (push eea1d576,
  Makefile+wiki only) stays `waiting` until a runner is up; it is the live test of the job-level `paths`
  keys (expect libraries to run, server+stack skipped). Runner requirements: labels `ubuntu-latest`
  (libraries/server jobs) and `docker` (stack job + release workflow), outbound internet (Docker Hub,
  proxy.golang.org, example.com). Watcher: aut_21b245a07001icp5emdGmwbHNF (12h expiry — re-arm if the
  runner lands after 23:54).
