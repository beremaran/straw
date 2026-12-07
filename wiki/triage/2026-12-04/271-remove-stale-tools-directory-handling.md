# Triage #271 — [Cleanup]: Remove stale tools directory handling

Date: 2026-12-04
Repo state: straw-monorepo @ 47ee676
Mode: recommend-only for steps 1–3; the maintainer authorised tracker writes mid-pass, so step 5 was applied.
Worker: server-D

## Claim

The issue asserts that the repo has no `tools/` directory but Ruff still excludes it and the published-dependency
checker still treats `tools/*` inputs as a no-op, and asks for both exceptions to be removed.

## Category

enhancement — nothing is broken; this removes two stale build-tooling exceptions. The issue already carries the repo's
own `kind/cleanup` label, which is how this repo expresses the category.

## State recommendation

ready-for-agent
Confidence: high

## Verification

**confirmed.**

At `47ee676` the repository contains exactly **two** references to the path, and nothing else. Verified with an
unrestricted recursive grep over the working tree (excluding `.git`, `.venv`, `dist`, `.ruff_cache`, `wiki`):

- `pyproject.toml` — `[tool.ruff] extend-exclude = ["tools", "*_pb2.py", "*_pb2.pyi"]`
- `scripts/check-published-deps.sh` — the project dispatch case `bindings/* | tools/*) true ;;`

A second grep for the quoted directory name `"tools"` returned only the `pyproject.toml` line. `scripts/ci/install-tools.sh`
has "tools" in its *name* but references no such path.

**What it did, and when it went stale.** Both exceptions predate the directory's removal:

| Event | Commit | Date |
| --- | --- | --- |
| Ruff `extend-exclude` gains `tools` | `81fbf76` "Format and lint the workspace Python code with ruff" | 2026-10-30 |
| Checker gains the `bindings/* \| tools/*` no-op branch | `187bee0` "Gate releases on checks and publish Go modules by tag" | 2026-10-30 |
| `tools/` tree removed (harvester moved out) | `24786ba` "move: remove harvester from monorepo" | 2026-11-01 |

`24786ba` touched the CI workflow, the release workflow, `scripts/ci/release.sh`, `scripts/ci/changed.sh`, the README,
`AGENTS.md`, and `.tool-versions` — but not `pyproject.toml` or `scripts/check-published-deps.sh`. Issue #138
("Move tools/harvester out of the monorepo", **closed**) is the ticket that named that checklist, and its list did not
include these two files. So #271 is the completion of #138, not new speculative work.

**Probed rather than assumed**, per the maintainer's directive about external CLI behaviour:

- `scripts/check-published-deps.sh tools/harvester` → prints `ok   tools/harvester`, exit **0**. A silent success for
  a project it never checks.
- `scripts/check-published-deps.sh bogus/thing` → prints `unknown project bogus/thing` and `FAIL bogus/thing`, exit
  **1**. So after the change a `tools/…` argument takes the same failure path as any other unknown value.
- Callers, checked so the failure-mode change cannot regress anything: the root `Makefile` invokes the script with no
  arguments; `.forgejo/workflows/ci.yml` runs `make published-deps-check`; `scripts/ci/release.sh` passes only a
  project derived from a release tag, and its own dispatch admits only `server`, `bindings/go`, `sdks/go`,
  `bindings/python`, `sdks/python`. Nothing passes a `tools/*` argument.
- `uv run --frozen ruff check --show-settings .` confirms `tools` is in the effective `file_resolver.extend_exclude`,
  and prints ruff's default exclude list, which already contains `.venv`, `dist`, `node_modules`, `site-packages`,
  `.tox`, `.nox`, and the rest — so dropping `tools` cannot pull vendored code into the scan.
- `find . -type d -name tools` (excluding `.git`) returned **nothing**: no directory of that name exists anywhere in
  the working tree, including the ignored ones.
- `uv run --frozen ruff check . --no-cache` → "All checks passed!" at `47ee676`, so the baseline is green and the
  removal is a no-op today.

**Orphaned on-disk state: no, and this was the specific risk to rule out.** This is build-tooling configuration, not
runtime state. Nothing in `server/`, `sdks/`, `bindings/`, `deploy/`, or CI creates or reads a `tools/` directory; no
volume, config path, Compose service, or diagnostic bundle references it. Removing the handling cannot orphan state
for a live deployment, so no migration decision is needed and the issue does not need to be human-gated on that
ground.

## Dead code or unwired feature?

**Dead configuration**, with a clear provenance: two exceptions written on 2026-10-30 while a `tools/` tree existed,
orphaned by a directory removal on 2026-11-01 that swept every other reference but missed these two. Neither is a
half-finished feature. The ruff exclusion is a suppression that now suppresses nothing; the checker branch is a
tolerated-input case that no caller can reach.

One nuance worth keeping: the ruff exclusion is not *harmless* to leave. It is a standing suppression that would
silently exempt a future `tools/` directory from lint and format, which is the opposite of what the root `AGENTS.md`
wants ("Ruff formats and lints the workspace Python code"). That is the real argument for the change, stronger than
the "it's unused" argument in the issue body.

## Redundancy check

Not already done. Both lines are still present at `47ee676`, confirmed by the greps above run on 2026-12-04. Searched
by domain concept — the directory name in both quoted and path form, plus every config, CI, Makefile, script, and doc
file type — rather than by the issue's wording. #138 is closed and did **not** cover these two files, so this is not a
duplicate of completed work.

## Prior-rejection check

**No prior rejection applies.** Two-stage answer, because the state changed during this pass.

When this worker first checked, `.out-of-scope/` did not exist. A sibling worker created it later the same day
(2026-12-04 14:17) with one entry, `unused-public-sdk-api.md`, which rejects removing exported, documented public SDK
API on the grounds that nothing in the monorepo calls it.

Re-checked against that entry: **it does not bite #271.** This change touches no SDK API at all — it removes one
linter exclusion and one script dispatch arm. The entry's two tests do not reach build-tooling configuration.

Worth noting because it is adjacent: the repo does carry stale `tools/harvester/v1.5.2` and
`tools/playwright_stealth/v2.0.3+straw.1` tags from the removed directory. They cannot trigger a release — the
release workflow's tag filter admits only `server/v*`, `bindings/go/v*`, `bindings/python/v*`, `sdks/go/v*` and
`sdks/python/v*` — so they do not affect this issue either way. Recorded as a leftover nobody has ticketed; tag
cleanup is a separate maintainer decision and is not folded into #271.

## Reasoning

The claim is confirmed exactly, the provenance is clean, and the one risk that could have made this a
human decision — orphaning live deployment state — is ruled out by evidence rather than assumption. Nothing creates or
reads the directory, so there is no migration to design and no judgment call for a human.

The one thing the issue gets slightly wrong is its stated end state: it says the checker will "handle only supported
SDK paths", but the `bindings/*` half of the same case is also a silent no-op, and `bindings/go` releases *do* reach
the checker through `release.sh`'s `publish_go`. That is the same class of defect but a separate decision, so it was
flagged to the maintainer in the comment and put explicitly out of scope in the brief rather than folded in.

## Risks and blockers

- **Files touched:** repo-root tooling only — the root Python project configuration and the published-dependency
  checker script. No project package.
- **Project boundary:** none crossed. No `proto/`, `bindings/`, `sdks/`, or `server/` change, so no `make generate`,
  no binding regeneration, and no compatibility-matrix impact.
- **Behaviour change:** a `tools/…` argument to the checker moves from silent `ok` (exit 0) to `unknown project`
  (exit 1). Verified no in-repo caller passes one. External automation is not enumerable from the repo; the script is
  a repo-internal checker invoked by the Makefile, CI, and the release script, all three verified.
- **On-disk or operational state:** none.
- **Test fallout:** none expected. CI gates for this change are `make check-libraries` (which includes `python-lint`)
  and `make published-deps-check`; both were green or unaffected at `47ee676`.
- **Blockers:** none.
- **Overlap:** none with #285, #268, or #272 — those are all Go-side cleanups in `server/`; this touches root Python
  tooling and a shell script. No shared file, no shared symbol.

## Draft agent brief

Applied as a comment on #271 on 2026-12-04. Reproduced here as the audit trail; the tracker comment is the contract.

> *This was generated by AI during triage.*
>
> **Category:** enhancement (cleanup)
> **Summary:** Remove the two build-tooling exceptions that still refer to a repository directory that no longer
> exists.
>
> **Current behavior:**
> The root Python project configuration tells the linter to exclude a `tools` path from its scan, alongside the
> generated-protobuf exclusions. A dependency checker script that builds and tests the public SDKs against the in-repo
> dependency versions they pin accepts a `tools/*` project argument and treats it as a successful no-op, printing `ok`
> for a project it never checks.
>
> Both exceptions were written while a `tools/` directory existed in the repository. That directory was removed when
> the harvester project was moved out, and the move updated the CI workflow, the release script, the change detector,
> the README, the agent guide, and the toolchain file — but not these two. No `tools` directory exists anywhere in the
> working tree today.
>
> **Desired behavior:**
> The linter no longer excludes a `tools` path, so any Python file a future `tools/` directory contains is checked and
> formatted like the rest of the workspace. The dependency checker no longer accepts a `tools/*` project argument; an
> unrecognised project argument continues to fail the run exactly as it does for any other unknown value. Nothing else
> changes: the SDK paths the checker actually validates behave identically, and no protocol, binding, SDK, or server
> code is touched.
>
> **Key interfaces:**
> - The root Python project configuration's linter exclusion list: lose the `tools` entry; keep the generated-protobuf
>   entries.
> - The dependency checker script's project dispatch: lose the `tools/*` alternative from the tolerated-no-op case.
>   The `bindings/*` alternative stays.
> - The checker's unknown-project failure path: unchanged, and now the only route a `tools/…` argument can take.
>
> **Acceptance criteria:**
> - [ ] The root Python project configuration's linter exclusion list no longer contains a `tools` entry, and the
>       generated-protobuf exclusions are unchanged.
> - [ ] `make python-lint` passes from the repository root.
> - [ ] The dependency checker still exits 0 for its default project set, with unchanged per-SDK behaviour.
> - [ ] The dependency checker now exits non-zero with its "unknown project" message when given a `tools/...`
>       argument, where previously it exited 0 with a silent `ok`.
> - [ ] A repository-wide search for the bare path and for the quoted directory name returns no build-configuration
>       reference to the removed directory other than the two edited lines.
> - [ ] `make check-libraries` passes from the repository root.
>
> **Out of scope:**
> - The `bindings/*` tolerated-no-op case in the dependency checker. It is a separate question with a separate
>   maintainer decision: bindings releases reach the checker and currently pass without being validated.
> - Any change to what the checker validates for the Go or Python SDK, or to the dependency pins those SDKs declare.
> - Recreating, reserving, or documenting a `tools/` directory. If one is ever added, the linter should check it —
>   that is the point of this change.
> - The toolchain installer script whose name contains "tools"; it installs language toolchains and references no such
>   path.
> - Protocol, generated bindings, SDK, and server code. This change touches no generated file; do not run binding
>   regeneration.

## Applied 2026-12-04

Label: needs-triage -> ready-for-agent  (via `fj issue edit 271 labels --rm needs-triage --add ready-for-agent`, exit 0)
Comment posted: yes — disclaimer first, then the two-reference inventory, the commit provenance table placing both
exceptions before the directory removal, the explicit "no orphaned on-disk or deployment state" finding, the probe
results for the checker's exit codes and for ruff's effective exclusion list, the `bindings/*` observation flagged as
a separate maintainer decision, and the full agent brief.
Closed: no — `ready-for-agent` leaves the issue open.
Verified label list after write: `GET /api/v1/repos/straw/straw-monorepo/issues/271` returned
`state: open | labels: ['kind/cleanup', 'ready-for-agent']`. `needs-triage` is gone, the new state label is present,
and `kind/cleanup` was preserved.

### Queue-side confirmation

The `fj issue search -l needs-triage -s open --all` cross-check returned `0 issues` after both writes. That is a real
result, not a silent failure: a client-side count over `GET /issues?state=open&limit=50` returned 11 open issues with
state-label counts `ready-for-agent: 8`, `ready-for-human: 2`, `needs-info: 1`, and **no** `needs-triage` on any of
them. The rest of the backlog was cleared concurrently by the sibling workers in this same pass; #271 and #272 are two
of the eight now at `ready-for-agent`.
