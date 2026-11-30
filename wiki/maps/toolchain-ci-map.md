# Map: toolchain & CI enforcement system

Baseline `ae0032a` (main, 2026-11-28). Produced read-only for the architecture-entropy-reduction workstream.
Every claim below is pinned to a file/line at `ae0032a` or to an observation dated 2026-11-28. Forgejo instance
version as of the 2026-11-28 API query: `15.0.10+gitea-1.22.0` (`GET /api/v1/version`).

## 1. Machine-enforced constraints inventory

### Root Makefile (`Makefile`)

| Target | Lines | Runs | Entropy class prevented |
| --- | --- | --- | --- |
| `generate` | 10–11 | local | — (producer, not a check) |
| `check-generated` | 15–17 | local + CI (via `check-libraries`) | generated-code drift: regenerates both bindings with pinned buf/protoc and fails on any diff vs HEAD (`git diff --exit-code`, plus untracked-file scan at :17) |
| `python-lint` | 19–21 | local + CI | Python style/lint drift: `ruff format --check` + `ruff check`, frozen lock (`--frozen`) |
| `docs-links` | 23–24 | local + CI + pre-commit (`.md` files) | doc rot, dead relative links only (see script notes below) |
| `check-libraries` | 26–27 | CI `libraries` job | aggregates the three above + per-project `make check` for proto, bindings/go, bindings/python, sdks/go, sdks/python (`LIBRARIES`, :6) |
| `published-deps-check` | 29–30 | **local only**; also invoked by `scripts/ci/release.sh:40` for Go projects at release time | dependency-pin/registry drift: SDKs must build+test against the *tagged* in-repo versions they pin, outside the workspaces. **Not part of root `check` (:32–33) and not in CI** — see finding 10 |
| `check` | 32–33 | local | check-libraries + `make -C server check` |

### Per-project Makefiles

| Project | Check (lines) | What it does |
| --- | --- | --- |
| `proto/Makefile` | 3–6 | `buf format --diff --exit-code`; `buf lint` (STANDARD, `proto/buf.yaml:6-8`); `python3 -m json.tool` over `conformance/fixtures/v1/*.json` (syntax only) |
| `bindings/go/Makefile` | 5–7 | `golangci-lint run` + `go test ./...` — the tests include the conformance-fixture wire tests (`straw/v1/fixture_test.go`) |
| `bindings/python/Makefile` | 5–7 | `unittest discover tests` + `uv build --no-sources` (packaging) |
| `sdks/go/Makefile` | 3–6 | `go vet` + `golangci-lint run` + `go test`; `fuzz-smoke` 8–9 runs 2 fuzz targets ×3s (also called from CI, `ci.yml:144`) |
| `sdks/python/Makefile` | 3–5 | `unittest discover tests` + `py_compile examples/request.py` + `uv build --no-sources` |
| `server/Makefile` | 45 (`check:`) | `test lint public-surface-check examples-check scripts-check`; CI additionally runs `fuzz-smoke` (35–40, 5 targets ×3s), `production-deploy-check` (12–13 → `deploy/production/check-compose.sh`) via `ci.yml:142-145` |

### `.golangci.yml` (single config for all Go modules; lint rules live here per root `AGENTS.md`)

- Linters: `default: none` + 34 explicit linters (`:8-41`, incl. `errcheck`, `errorlint`, `gosec`, `staticcheck`, `unused`, `depguard`).
- Formatters: `gci` (std/default/`prefix(git.kwilabs.net/straw/straw-monorepo)`) + `gofumpt` (`:148-157`).
- **depguard package-direction rules** (`:44-146`), all `list-mode: lax`, all denying `server/internal` except the allow-list, all scoped to non-test files of one directory:

| Rule | Applies to (files) | Allowed `server/internal/*` imports |
| --- | --- | --- |
| `control-command` :46–59 | `cmd/control/*.go` | config, control, fingerprint, logging, natsx, objectstore, receipt |
| `egress-command` :60–69 | `cmd/egress/*.go` | egress, config, logging, natsx, upstreamproxy |
| `straw-command` :70–75 | `cmd/straw/*.go` | cli |
| `cli` :76–79 | `internal/cli/*.go` | (none — leaf) |
| `config` :80–88 | `internal/config/*.go` | proxytemplate, netpolicy, upstreamproxy |
| `control` :89–98 | `internal/control/*.go` | config, fingerprint, natsx, netpolicy, receipt |
| `egress` :99–109 | `internal/egress/*.go` | egress (self), fingerprint, natsx, netpolicy, proxytemplate, upstreamproxy |
| `profile-catalog` :110–116 | `internal/egress/profilecatalog/*.go` | egress (exact `$`) |
| `fingerprint` :117–122 | `internal/fingerprint/*.go` | egress/profilecatalog |
| `natsx` :123–126 | `internal/natsx/*.go` | (none — leaf) |
| `proxytemplate` :127–130 | `internal/proxytemplate/*.go` | (none — leaf) |
| `upstreamproxy` :131–136 | `internal/upstreamproxy/*.go` | proxytemplate |
| `receipt` :137–142 | `internal/receipt/*.go` | objectstore |
| `objectstore` :143–146 | `internal/objectstore/*.go` | (none — leaf) |

Coverage holes: rules are file-scoped to enumerated directories, so a new internal package not listed has no
direction constraint; every `*_test.go` is exempt from every rule. See finding 8.

### Pre-commit hooks (`.pre-commit-config.yaml`, opt-in via `pre-commit install`)

| Hook | Lines | Scope | Prevents |
| --- | --- | --- | --- |
| `golangci-lint fmt` | 6–10 | `\.go$` | Go format drift (gofumpt+gci only — no lint) |
| `ruff format` | 11–15 | `^(bindings/python\|sdks/python\|server)/.*\.py$` | Python format drift |
| `docs-links` | 16–20 | `\.md$` | dead relative md links (same script as CI) |

No hook exists for generated-code drift, linting, or tests. As of 2026-11-28 the local macOS toolchain was
partially broken (see §4), which made even these hooks unreliable on the primary dev box.

### Scripts

- `scripts/check-doc-links.sh` (106 lines): resolves every relative markdown link target in all `*.md`
  (scope :93–101, excludes `.git`, `.venv`, `node_modules`, caches, egg-info); skips http(s)/mailto/anchors and
  strips fragments/titles/code spans (:46–49). One-way existence check only; same-file heading anchors are not
  validated. Runs in CI (`libraries`), locally (`docs-links`), and pre-commit.
- `scripts/check-published-deps.sh` (45 lines): Go path :13–22 asserts every in-repo require in the SDK's
  `go.mod` exists as a tag on origin (`git ls-remote`), then builds+tests with `GOWORK=off`; Python path :24–33
  builds the wheel and runs its tests against the built artifact from the package index. `bindings/*` are
  no-ops (:40). Not in CI, not in root `check`.
- `scripts/ci/install-tools.sh` (60 lines): installs uv/buf/protoc/protoc-gen-go/golangci-lint at pinned
  versions into `~/.local/bin`; **Linux x86_64-only URLs** (:32, :36, :41–42, :50–51); skip-if-pinned probe
  :25–29; final smoke of every binary :56–60. Used by CI `libraries`/`server` jobs (`ci.yml:70,141`) and
  `release.yml:30`. See §4.
- `scripts/ci/release.sh` (90 lines): semver shape check :18–19; tag-must-sit-on-main :21–22; manifest-version
  match :24–26 + call sites; project checks before publish (`make -C <project> check`, `check-published-deps.sh`
  for Go, `uv build`/import probe for Python); publishes to the Forgejo package registry.
- `scripts/ci/stack-smoke.sh` (121 lines): compose up of `server/deploy/local/docker-compose.yml`, waits for
  health + registered worker, one REST request, one CONNECT tunnel, runs shipped curl+CLI examples; always tears
  down (:26–30).
- `scripts/ci/runner-status.sh` (44 lines): infers runner liveness from the anonymous runs API (no runners
  endpoint exposed anonymously); observation aid only — no enforcement.
- `server/scripts/verify-public-surface.py` (40 lines): fails when source-declared public surfaces (JSON config
  fields, routes, metrics, flags, error codes) are absent from `docs/**/*.md`. One direction only (source→docs);
  see finding 9.

### Protocol conformance fixtures and consumers

- Fixtures: `proto/conformance/fixtures/v1/envelope.json`, `streaming.json` (as of `ae0032a`).
- Consumers: `bindings/go/straw/v1/fixture_test.go` (deterministic wire-hex equality for the envelope + unknown-field
  round-trip preservation; skips outside a monorepo checkout, :70–78) and
  `server/internal/egress/request_wire_test.go:34` (streaming fixture).
- Enforcement of the fixtures themselves in `proto/Makefile:6` is JSON *syntax* only. Semantic staleness is caught
  only where a test asserts wire bytes — `envelope.json`'s `deterministic_wire_hex` pins exact encoding, so any
  shape change to those messages breaks the test and forces a fixture update; fixtures without such a consumer can
  drift silently (finding 11).

## 2. CI job graph (`.forgejo/workflows/ci.yml`, as of `ae0032a`)

Triggers: push to `main` (:4–5), pull_request to `main` (:6–7), `workflow_dispatch` (:8–10, added in `bdbbea9`,
2026-11-28). Concurrency group `ci-${{ github.ref }}` with `cancel-in-progress: true` (:15–17) — a newer push to
the same ref cancels the older run.

```
push/PR/dispatch ─┬─> libraries   (ubuntu-latest, 20m, job-level paths :34-47)
                  │     checkout → setup-go(.tool-versions) → GOCACHE/GOMODCACHE env (:54-56)
                  │     go cache restore (:57-64) → tools cache restore ~/.local/bin (:65-69)
                  │     install-tools.sh (:70) → uv cache restore (:71-78)
                  │     make check-libraries (:79)
                  │     Python bounds loop: 3.9 & 3.14 × {bindings/python, sdks/python} (:80-86)
                  │     cache saves, push-only (:87-105)
                  ├─> server      (ubuntu-latest, 20m, job-level paths :110-118)
                  │     same toolchain preamble → make -C server check (:142)
                  │     make -C server fuzz-smoke (:143) → make -C sdks/go fuzz-smoke (:144)
                  │     make -C server production-deploy-check (:145) → cache saves (:146-157)
                  ├─> stack       (runs-on: docker, 20m, job-level paths :169-173)
                  │     checkout → setup-go(cache-dependency-path) → install-docker.sh (:180)
                  │     stack-smoke.sh (:181)        [ADVISORY — not in ok's needs]
                  └─> ok          (ubuntu-latest, 5m, needs [libraries, server], if: always() :183-187)
                        join(needs.*.result); case *" failure "*|*" cancelled "* → exit 1 (:189-195)
                        [BLOCKING — the required check]
```

- `ok` treats skipped as pass, failed/cancelled as fail (:193–194). It aggregates only `libraries` and `server`;
  `stack` is deliberately advisory per the header comment (:20–30) and the sprint record
  (`wiki/sprint-2026-11-improvements.md`, Follow-ups, 2026-11-27).
- Job-level `paths:` keys (:34, :110, :169) are **not part of the GitHub Actions schema** (path filters only exist
  under triggers) and were merged in `12b9c307` (W6, 2026-11-27) with live acceptance still pending. See §3 — as of
  the 2026-11-28 observations there is direct evidence they do not filter on this instance.

`release.yml`: push of tag `<project>/v*` (:3–10) → single `publish` job (`runs-on: docker`, 90m, :19–21):
checkout `fetch-depth: 0` → setup-go → install-tools.sh (:30) → `release.sh "$GITHUB_REF_NAME"` with
`PACKAGES_USER`/`PACKAGES_TOKEN` (:31–34). No concurrency cancel; separate pipeline from CI.

## 3. CI health diagnosis (observations dated 2026-11-28, anonymous read API)

Verified run states (`GET /repos/straw/straw-monorepo/actions/runs[/{id}]`):

| Run | Head | Created (UTC) | Final state | Note |
| --- | --- | --- | --- | --- |
| 83946–83951, 83953, 83954, 83962 | wiki/docs/server pushes 2026-11-28 03:51–07:58 | — | `cancelled` | each run's `updated` timestamp equals the *next* run's `created` → cancelled by `cancel-in-progress` (:15–17) while queued/active |
| 83963 | `f01f15e` (wiki-only, on top of `bdbbea9` dispatch commit; both pushed together 08:05:22Z) | 08:05:24Z | `cancelled` at 10:48:46Z | **active for 2h43m** before the superseding push. The workstream brief reported this run as `failure`; the API reports `cancelled` (updated == 83966's created, i.e. cancel-by-supersede). Treat the brief's status as stale. |
| 83966 | `ae0032a` (sdks/python test change) | 10:48:46Z | **`failure`** at 10:53:05Z | ran ~4m19s — a real execution failure, not an instant config rejection |

Job-level detail is not accessible unauthenticated: `/actions/runs/{id}/jobs` → 404 and the run's web page → 404
(both checked 2026-11-28). Last successful run in the returned history: **83071, 2026-11-02T07:20Z** — i.e. no
green CI for ~26 days as of `ae0032a`.

Corroborating repo record (dated): `wiki/docs-onboarding.md` at `b49ef64` (2026-11-28) states "Run 83954 (wiki
commit, mid-setup) failed in all three jobs — presumed setup-related … the anonymous API exposes no job logs."
83954's head was a wiki-only commit.

### Ranked hypotheses for the failures

**H1 (most likely): job-level `paths:` is unsupported by Forgejo Actions 15 and silently ignored, so every push
dispatches all three check jobs regardless of changed files.**
- Hinges on: `ci.yml:34` (first occurrence; also :110, :169).
- Evidence: the `b49ef64` record — a wiki-only push (no path in any job's list) "failed in all three jobs"; 83963
  stayed active 2h43m, consistent with `stack` (`runs-on: docker`, :167) queueing for a docker-labelled runner that
  was not online while the ubuntu jobs ran/failed; `README.md:83-85` and the `ci.yml:20-27` header assert filter
  behaviour that, per the observation, does not exist on this instance.
- Consequence for 83966: libraries+server+stack all ran on a freshly configured runner; at least one failed within
  ~4m19s — most plausibly `stack` (docker socket/compose/`install-docker.sh`, :180–181) or a toolchain step,
  consistent with the "mid-setup" character of 83954's failures.
- Sub-case ruled out: if Forgejo *rejected* the unknown key at load time, runs would fail within seconds —
  contradicted by 83963's multi-hour active lifetime and 83966's ~4-minute execution.

**H2: the `ok` aggregation expression is GHA-specific and misbehaves on Forgejo 15.**
- Hinges on: `ci.yml:191` — `${{ join(needs.*.result, ' ') }}` uses the `needs.*` wildcard + `join()`. If the
  evaluator doesn't support it, `ok` either fails spuriously (the required check goes red even when libraries and
  server pass) or renders a literal/empty string that vacuously passes (required check silently meaningless).
- Cannot be confirmed without job logs; ranked below H1 because the `b49ef64` observation shows the three check
  jobs themselves failing, not just `ok`.

**H3: fresh-runner toolchain/environment instability (proximate cause of the job failures).**
- Hinges on: `ci.yml:70,141` (`install-tools.sh`), `ci.yml:80-86` (uv-managed CPython 3.9/3.14 downloads for the
  bounds loop), `ci.yml:180-181` (docker socket + compose on the new runner). The runner was configured
  mid-stream on 2026-11-28 (`b49ef64`: "Forgejo runner back online (user configured it)"), and 83954's failures
  were recorded as "presumed setup-related". Likely the actual failing step in 83966, but a runner-state problem
  rather than a repo defect; not diagnosable from workflow files alone.

**H4 (unlikely): `workflow_dispatch` unsupported → load-time rejection.**
- Hinges on: `ci.yml:10`. Ruled out by behaviour: 83963 (the first push containing it) queued for hours instead of
  failing in seconds, and Forgejo (Gitea lineage) has supported manual dispatch well before v15.

## 4. Toolchain install gap (`scripts/ci/install-tools.sh`)

As of `ae0032a` the script is Linux x86_64-only: it hardcodes `uv-x86_64-unknown-linux-gnu.tar.gz` (:32),
`buf-Linux-x86_64` (:36), `protoc-$v-linux-x86_64.zip` (:41–42) and `golangci-lint-$v-linux-amd64` (:50–51); only
`protoc-gen-go` is portable (`go install`, :47–48). On a macOS arm64 box the `pinned()` probe (:25–29) hits
exec-format, re-downloads the *same* Linux assets into `~/.local/bin`, and the final smoke (:56–60) exits non-zero —
leaving a half-installed, non-executable toolchain that had to be manually replaced with pinned darwin-arm64 builds
(as happened on this box on 2026-11-28). Nothing in the repo installs Go itself: CI gets it from `setup-go`
(`ci.yml:50`) and `.tool-versions` (`golang 1.26.5`) is read only by that action, so local macOS development needs a
separate manual Go install. Minimal safe fix shape: detect platform once at the top (`uname -s/-m`) and select
per-platform asset URLs in a small case (uv, buf and golangci-lint all publish darwin-arm64 releases; verify protoc's
osx asset for 33.5), keep the `pinned()` skip logic and final smoke unchanged, and either install Go through the same
pattern or document it as a manual prerequisite — no restructuring of the CI cache keys (`ci.yml:69`) is needed since
they already hash `.tool-versions` + the script itself.

## 5. Entropy findings (ranked by value-to-complexity)

1. **[high] Job-level `paths:` filters do not exist on this Forgejo instance, yet three files assert they do.**
   What: every push to main dispatches all three check jobs; the W6 "path filter" design is inert and its acceptance
   has no detection mechanism. Where: `ci.yml:34,110,169`; `ci.yml:20-27` (header comment); `README.md:83-85`.
   Property: enforceability (a documented CI invariant that is false) + doc truthfulness.
   Fix direction: prove it with one wiki-only `workflow_dispatch` run, then either drop the keys (accept full runs,
   fix docs) or re-implement filtering in a supported way.

2. **[high] The required check's aggregation rests on an unverified GHA-specific expression.**
   What: `ok`'s verdict comes from `join(needs.*.result)`; if Forgejo 15 doesn't evaluate it, the one blocking check
   either fails spuriously or passes vacuously. Where: `ci.yml:189-195`. Property: enforceability.
   Fix direction: compare `${{ needs.libraries.result }}` and `${{ needs.server.result }}` explicitly — no wildcard,
   no `join`, trivially portable.

3. **[high] No effective CI gate on main as of `ae0032a`: last green run 83071 (2026-11-02); everything since is cancelled or failed.**
   What: trunk-based "push straight to main" (root `AGENTS.md`, Working agreement) advanced ~26 days without a single
   passing required check; regressions can land unverified and nobody is told. Where: API run history (2026-11-28
   query); `ci.yml:15-17` (cancel-in-progress turns queued runs into cancellations, hiding "never ran").
   Property: enforceability (the gate exists on paper only).
   Fix direction: land one green run (resolve findings 1/4), then make branch protection require `CI / ok`.

4. **[high] Local toolchain bootstrap is Linux-only, so the whole local enforcement layer (make check, pre-commit) is broken on macOS until manual surgery.**
   What: `install-tools.sh` installs non-executable Linux binaries on arm64 mac and fails at its own smoke; Go is never installed by any script. Where: `scripts/ci/install-tools.sh:32,36,41-42,50-51,56-60`; `.tool-versions` (`golang 1.26.5`).
   Property: enforceability (checks are unrunnable on the primary dev machine — see §4 for fix shape).

5. **[high] `buf breaking` rules are declared but never invoked.**
   What: protocol-breaking changes (field removal/type change) are caught only by the wire-hex fixture tests that
   happen to cover those messages and by manual review; the declared FILE breaking rules run nowhere. Where:
   `proto/buf.yaml:10-12`; zero callers in any Makefile/script/CI (grep, 2026-11-28). Property: enforceability
   (dormant rule) — protocol drift.
   Fix direction: add a `buf breaking --against <base>` step to `proto/Makefile` check or the libraries job with an
   explicit base-ref strategy (previous tag / HEAD~1).

6. **[medium-high] Changelog discipline is convention-only and already stale at baseline.**
   What: no check requires a changelog entry for behavior changes; `sdks/python/CHANGELOG.md` has no `v0.2.1`
   section although the tag exists, `COMPATIBILITY.md:14` lists v0.2.1 as supported, and the gap was already noted on
   2026-11-27 (`wiki/sprint-2026-11-improvements.md`, Follow-ups) — still unfixed at `ae0032a`. Where:
   `sdks/python/CHANGELOG.md` (jumps Unreleased→v0.2.0); root `AGENTS.md` ("Changelog entries required").
   Property: enforceability + doc truthfulness.
   Fix direction: add the missing section, plus a cheap script asserting every `<project>/v*` tag has a matching
   `## v*` heading in that project's changelog, wired into `check-libraries`.

7. **[medium-high] The COMPATIBILITY.md version matrix is free text with no tie to tags or manifests.**
   What: W1 corrected it by hand on 2026-11-27 (`45bb74d1`); nothing prevents re-staleness — `check-published-deps.sh`
   proves pins are tagged but never compares them to the matrix, and the file itself anticipates upcoming drift
   (the pin-bump note). Where: `COMPATIBILITY.md:9-18`; `scripts/check-published-deps.sh:13-22`. Property:
   enforceability — version-matrix staleness.
   Fix direction: extend the published-deps script (or a small sibling) to assert matrix rows equal latest tags /
   manifest versions.

8. **[medium] depguard coverage holes: unlisted packages and all test files are unconstrained.**
   What: every rule is scoped to an enumerated directory with `!**/*_test.go` exclusions; a new internal package has
   no direction rule at all, and tests can import anything (smuggling cross-package deps via test helpers). Where:
   `.golangci.yml:46-146` (e.g. the leaf rule at :76–79 shows the scope pattern). Property: enforceability —
   dependency-direction violations.
   Fix direction: add a catch-all rule denying `server/internal` for any Go file not matched by a specific rule
   (strict allow-list per package), keeping test exemption if desired but explicit.

9. **[medium] Public-surface doc check is one-way: docs can claim surfaces that no longer exist.**
   What: `verify-public-surface.py` fails only when source→docs is missing; stale claims in `docs/` rot silently, and
   the regex extraction (e.g. `json:"..."` at :21) can over-match tags inside comments or strings. Where:
   `server/scripts/verify-public-surface.py:33-40`. Property: doc truthfulness (half of drift enforced).
   Fix direction: add the reverse direction for the highest-value kinds (routes, error codes): documented value not in
   source → fail.

10. **[medium] `published-deps-check` is absent from CI and from root `check`.**
    What: a commit that pins an SDK to an untagged in-repo version lands on main green and only fails at release time,
    when the tag no longer matches. Where: `Makefile:29-30` (target exists) vs `Makefile:32-33` (`check` omits it) and
    `ci.yml:79` (libraries runs only `check-libraries`). Property: enforceability — failure deferred to release.
    Fix direction: add `scripts/check-published-deps.sh` to the libraries job (origin is reachable from checkout;
    `git ls-remote` needs no credentials for this public repo).

11. **[medium] Conformance fixtures are syntax-checked only, and out-of-workspace consumers skip them.**
    What: `proto/Makefile:6` validates JSON parseability; semantic staleness is caught only where a test asserts wire
    bytes (envelope hex in `fixture_test.go`, streaming via `request_wire_test.go:34`), and the Go fixture test skips
    itself when built outside the monorepo (`fixture_test.go:70-78`) — so published-module consumers never validate
    conformance. Where: `proto/Makefile:3-6`; `bindings/go/straw/v1/fixture_test.go`. Property: enforceability —
    protocol drift (partial coverage).
    Fix direction: extend fixture assertions to the remaining wire-critical messages, or add schema-level validation
    of fixtures against the buf-built descriptor in `proto` check.

12. **[medium] Pre-commit is opt-in and format-only; combined with finding 4 it is largely theoretical on macOS.**
    What: no hook for generated drift, lint, or tests; the only content hooks are formatters plus docs-links. Where:
    `.pre-commit-config.yaml:3-20`; root `AGENTS.md` ("Run `pre-commit install` once per checkout"). Property:
    enforceability (opt-in, partial).
    Fix direction: add a `check-generated` hook (generation is local and pinned — cheap) so the highest-value drift
    check runs at commit time on any machine.

13. **[low-medium] `ok` cannot distinguish cancel-by-supersede from a real cancellation.**
    What: with `cancel-in-progress` on every main push, the required check's history is dominated by cancellations;
    any future branch protection must special-case them or the group semantics change. Where: `ci.yml:15-17` and
    `:193-194`. Property: enforceability (semantics of the gate).
    Fix direction: when wiring branch protection, treat cancelled-as-superseded as neutral (or scope the concurrency
    group so supersede-cancels don't poison the required-check record).

14. **[low-medium] The stack job's live acceptance has been "pending" since 2026-11-27 with no owner or deadline, and its acceptance vehicle keeps getting cancelled.**
    What: `f01f15e`'s commit message says acceptance "rides on this run"; that run (83963) was cancelled, and nothing
    re-arms the check. Where: `ci.yml:24-27,184`; `wiki/sprint-2026-11-improvements.md` (Follow-ups, 2026-11-27).
    Property: process entropy (unresolved pending state).
    Fix direction: after finding 1 is resolved, run one `workflow_dispatch`, record the outcome in the wiki, then
    either promote `stack` into `ok`'s needs or document why it stays advisory.

15. **[low] Runner liveness has no alerting; a 26-day CI blackout went unnoticed until manual checking.**
    What: state is inferable only by running `runner-status.sh` by hand; its own header documents that the runners
    endpoint isn't exposed anonymously, so inference from runs is the ceiling. Where: `scripts/ci/runner-status.sh:14-43`.
    Property: observability (enforceability of "CI is alive").
    Fix direction: a scheduled workflow that pings and reports staleness to an issue/channel, or accept and document
    the manual check cadence.

16. **[low] `check-doc-links.sh` leaves anchor rot uncaught while its pre-commit scope has wide blast radius.**
    What: same-file heading anchors are stripped and never validated (:46–49), so broken in-page links pass; yet the
    hook fires on any `.md` commit repo-wide (wiki included), so one stale wiki link can block an unrelated commit.
    Where: `scripts/check-doc-links.sh:46-49,93-101`; `.pre-commit-config.yaml:16-20`. Property: enforcement precision.
    Fix direction: validate same-file anchors against actual headings; consider scoping the hook to `docs/` + root
    manuals if wiki churn is the main source of noise.

### Entropy-class coverage summary (as of `ae0032a`)

| Entropy class | Caught by | Gap |
| --- | --- | --- |
| Protocol drift | `buf lint` (STANDARD) + wire-hex fixture tests (partial) | `buf breaking` declared, never run (finding 5); fixtures syntax-only (finding 11) |
| Dependency-direction violations | depguard rules | unlisted packages + all test files unconstrained (finding 8) |
| Doc rot — dead links | `check-doc-links.sh` (CI + pre-commit) | anchors unvalidated (finding 16); factual claims unverified except one-way surface check (finding 9) and the CI description, which is currently wrong (finding 1) |
| Generated-code drift | `check-generated` (CI + local) | no pre-commit hook (finding 12) |
| Version-matrix staleness | — | nothing (finding 7); tag-existence of pins only via `check-published-deps.sh`, which is itself outside CI/`check` (finding 10) |
| Changelog discipline | — | nothing; already stale at baseline (finding 6) |
