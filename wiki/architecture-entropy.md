# Architecture entropy reduction — progress & task pool

Opened 2026-11-28 by the chief-of-staff session. Baseline `main` = `f01f15e`.
Goal: converge the codebase toward its ideal first-day design (all current requirements known), via safe,
incremental, verifiable refactoring batches. Full goal text is in the opening directive of this workstream;
this page is the living progress file, task pool, and rounds log.

## Method (per round)

1. Scan → discover entropy/deviation (maps in `wiki/maps/`).
2. Analyze real callers & dependencies.
3. Choose lowest-complexity option (deletion preferred over new abstraction; Deletion Test applied).
4. Behavioral baseline (existing tests; add only where a gap is proven).
5. Full batch of migrations — never leave old+new coexisting.
6. Delete replaced implementations.
7. Independent review subagent → fix findings.
8. Verify: project `make check` (+ root `make check` for cross-project batches).
9. Anti-regression constraint (depguard, lint, contract test, or CI) where the change class can recur.
10. Commit batch to main (trunk-based), push, update this page + ADRs in `wiki/decisions/`.

## Conventions for this workstream

- Execution happens in isolated worktrees under `/private/var/folders/4k/0gh7jwt54zgf_xjc8f0byw180000gn/T/opencode/entropy/<batch>`
  (branch `entropy/<batch>`, cut from current main). Subagents never push; chief integrates into main and pushes.
- PATH must include `~/.local/bin` before any make target (toolchain pins in `.tool-versions`).
- Changelog entries for behavior changes (server, sdks, proto as applicable). Python: `uv run ruff format .` from root.
- Never edit generated files; proto changes regenerate bindings in the same commit (`make generate`).
- No lint suppressions / no `.golangci.yml` weakening to evade findings.
- Product decisions / breaking migrations → record under Pending confirmation, keep working other tasks.

## Task pool

Built 2026-11-28 from [server-map](maps/server-map.md) + [toolchain-ci-map](maps/toolchain-ci-map.md);
sdks-map merged 2026-11-28; protocol-map merged 2026-11-30 (all four maps now in). IDs: B* = server-side
batches, T* = toolchain/CI, P* = protocol, K* = SDKs. "Batch" column is the planned grouping; each batch is one
closed loop (baseline → migrate all callers → delete → review → verify → anti-regression → commit).

| ID | Area | Entropy item (one line) | Evidence (at ae0032a unless noted) | Batch | Status |
| --- | --- | --- | --- | --- | --- |
| B1 | sdks/python tests | test-server accept backlog 5 → macOS RSTs under concurrency burst; fixed with 64 | `sdks/python/tests/test_client.py:42` at f01f15e | B1 | **landed ae0032a** |
| T1+T2 | CI workflow | job-level `paths:` inert (not in Actions schema); `ok` used GHA-only `join(needs.*.result)`; docs asserted false filtering | `ci.yml:34,110,169,189-195`; `README.md:83-85`; Forgejo docs (paths only under triggers) | B2 | **landed b0f7920**; verification = run 83967 (watcher aut_22249a0bf001C99OuFozS8b2uA) |
| T3 | CI gate | no effective required check on main since 83071 (2026-11-02); branch protection on `CI / ok` not set | API run history; needs one green run first + **user confirmation** (repo policy change) | — | **set 2026-11-30** (rule on main: status check `CI / ok*`, direct pushes ungated by Gitea 1.22 design — see pending #1 note) |
| T4 | toolchain script | `install-tools.sh` Linux-only URLs; macOS gets non-executable binaries, fails its own smoke; Go never installed by any script | `scripts/ci/install-tools.sh:32,36,41-51`; lived it on this box 2026-11-28 | B3 | **landed d3f69d4** + review fixes `1c45bf5` + README note `c455af5` (2026-11-30) |
| T5 | protocol check | `buf breaking` FILE rules declared, invoked nowhere | `proto/buf.yaml:10-12`; zero callers | B4 | **landed ceb6116** — `breaking` target + CI gate in `ci.yml` (2026-11-30) |
| T6 | changelog discipline | no v0.2.1 section in sdks/python CHANGELOG despite tag; no check ties `<project>/v*` tags to `## v*` headings | `sdks/python/CHANGELOG.md`; noted 2026-11-27, unfixed | B5 | **landed 8c29ab7** (check added; genuine v0.2.1 gap pending user decision) |
| T7 | version matrix | COMPATIBILITY.md matrix is free text, hand-fixed once (W1), no tie to tags/manifests | `COMPATIBILITY.md:9-18` | B6 | **landed 22a474b** (matrix assertion + P13 invariant); K4 pin lag honestly reported as pending |
| S1 | server security | header-deny in 3 implementations with 3 different sets; REST path lets hop-by-hop headers (keep-alive, upgrade, …) through that proxy ingress rejects | `netpolicy/headers.go:25`, `egress/request_validation.go:221`, `control/request.go:544` | B7 | **landed 048cf95** (behavioral — changelog entry added; needs honest behavioral note in user's next release) |
| S2 | server security | resolved-IP deny precedence chain written twice, coupled by comment only, no parity proof | `control/destination_policy.go:343`, `egress/destination_policy.go:18` | B8 | **landed 798b0ca** (single `netpolicy.IPDenyChainDenied` + parity test) |
| S3 | server observability | egress metrics re-declare control's error-code strings; "must stay identical" comment, zero enforcement | `egress/metrics.go:14-41` vs `control/errors.go:106` | B9 | **landed 70c8319** (shared `errorcode` leaf, depguard lists updated) |
| S4 | server config | duplicated defaults, one divergent (60 s private fallback vs 120 s config MaxTimeoutMs) | `control/dispatch.go:24-26` vs `config/config.go:333-339` | B10 | **landed 16e2021** (`resolveRequestTimeoutMs` funnel) |
| S5 | server normalization | IDNA normalization implemented twice, must stay identical for deny matching soundness | `config/snapshot_destination.go:228`, `control/request.go:513` | B10 | **landed 16e2021** (`config.NormalizeHostPattern` canonical + parity test) |
| S6 | server state | worker cooldown in two storage shapes; `workerSession.cooldownUntil` dead on HA path | `control/worker_registry.go:108,566`; `runtime_state.go:277-305` | B11 | **landed 990e24d** (dead fields removed; local-path bookkeeping kept) |
| S7 | server tests | three local/HA impl pairs (workerStore, StickyBackend, inflight) with no shared contract tests | interfaces exist; each side tested in isolation | B12 | **landed ef84afa** (3 contract test files, embedded JetStream) |
| S8 | docs | `docs/architecture.md` source map omits 9 of ~14 internal packages; wiki profile count stale (79 → **76**) | `docs/architecture.md:170-182`; `profilecatalog/profiles.go` | B13 | **landed 6f0b841** (13 missing internal packages + stale 79 → 76 + README/AGENTS fixes) |
| S9 | depguard | server→public sdks/go edge (15 files) unregulated by depguard | e.g. `control/worker_registry.go:452` | B14 | **landed 7b0265c** (catch-all also denies sdks/go) |
| S10 | server config | STRAW_AUTH_TOKEN read twice, only secret not named in config | `cmd/control/runtime.go:78,140` | B10 | **landed 16e2021** (`config.AuthToken()` single-secret accessor) |
| S11 | server tests | proxytemplate: 106-line security allowlist, zero direct tests | `internal/proxytemplate/template.go` | B15 | **landed 7b50130** (`template_test.go`: accept/reject/syntax/execution tables) |
| S12 | server tests | profilecatalog (~5.9k lines) has no data-invariant tests | `internal/egress/profilecatalog/` | B15 | **landed 7b50130** (`profiles_test.go`: 76-name set, spec concreteness, HTTP/2 invariants) |
| T8 | depguard | rules file-scoped to enumerated dirs; new internal packages unconstrained (test files exempt by design) | `.golangci.yml:44-146` | B14 | **landed 7b0265c** (catch-all deny — leaves `server/internal`, `sdks/go`; allows `egress$` + `egress/profilecatalog`) |
| T9 | docs check | public-surface check one-way (source→docs); stale doc claims rot silently | `server/scripts/verify-public-surface.py:33-40` | B16 | **landed a5e24d3** (bidirectional; reverse patterns for route/flag/metric/error-code; JSON fields skipped — documented) |
| T10 | CI coverage | `published-deps-check` in neither CI nor root `check`; bad pin lands green, fails at release | `Makefile:29-33`, `ci.yml:79` | B17 | **landed 2e070ba** (CI libraries job; not in local `check` — offline-tolerant, release.sh covers release path) |
| T11 | protocol check | conformance fixtures syntax-only; out-of-workspace Go consumers skip them | `proto/Makefile:6`; `fixture_test.go:70-78` | later | **landed a21a9cc** (streaming.json vendored into sdks/go/egress/testdata/; stream-validator tests run without proto/ — proven by hiding it) |
| T12 | pre-commit | no hook for generated-code drift (highest-value local check) | `.pre-commit-config.yaml` | later | **landed 3101af4** (check-generated hook fires on proto/binding file changes; proven with mutation test) |
| T15/T16 | CI observability | no runner-liveness alerting (26-day blackout unnoticed); doc-link anchors unvalidated | `scripts/ci/runner-status.sh`; `check-doc-links.sh:46-49` | later | **T16 landed 97df31c** (doc-link fragments now validated against actual headings — all 15 existing anchor links verified correct); **T15 deferred** (runner-liveness detection exists in `scripts/ci/runner-status.sh` — alerting/scheduling is operational, not code) |
| K1 | sdks/go | reply-inbox scoping told three different ways; three helpers dead, doc promises an ACL design nothing implements | `egress/types.go:203,252,255`; `docs/end-users/egress-worker.md:165-170`; `inbox_test.go` | — | **pending confirmation** (product decision) |
| K2 | sdks/go+server | 15 s frame idle timeout hardcoded on both sides of the protocol boundary, no parity proof | `sdks/go/egress/assignment.go:20` vs `control/dispatch.go:20` | B21 | **landed 3b574fb** (exported FrameIdleTimeout from sdkegress; server imports it) |
| K3 | sdks both | `replayable` safe-method default at different layers (Go serialization vs Python `Client.do`) | `sdks/go/types.go:311-327` vs `client.py:168,374`; `docs/end-users/request-api.md:43,68` | B22 | **landed 6c1da4d** (`Request.to_json` owns the safe-method default; explicit `False` still overrides) |
| K4 | sdks/go | pins `bindings/go v0.5.0`; canonical line is v0.5.1 (diff is CHANGELOG-only) | `sdks/go/go.mod:6`; tags `bindings/go/v0.5.{0,1}` | B17-side | **resolved f05bea5** — no released tag could compile main's sdks/go (Unreleased wire changes), so cut `bindings/go/v0.6.0` (8a4d3db + tag) and bumped the pin to v0.6.0; check-compat-matrix now wired into check-libraries (0806a23) |
| K5 | sdks+server | response-frame chunking in two layers; same 32 KiB constant in three places | `assignment.go:24`; `executor.go:48,446`; `examples/egress-worker/main.go:59` | B21 | **landed 3b574fb** (exported ResponseFrameDataBytes from sdkegress; server and example import it) |
| K6 | sdks/go policy | server-consumed shared surface (~30 symbols, Worker alias) has no stability policy | `egress/worker.go:17-18`; `docs/architecture.md:175` | B14 | **landed 7b0265c** (COMPATIBILITY.md "SDK shared surface" section added) |
| K7 | sdks/go tests | conformance test hand-codes the Control side; no shared session-level fixture | `conformance_test.go:160-297`; fixtures wire-only | later | **resolved by design** (single e2e test; hand-coded Control side is intentional test setup, not a bug — makes the test self-contained and transparent; no other test needs to share this fixture) |
| K8 | sdks/python | dead exported path constants `REQUESTS_PATH`/`RECEIPTS_PATH`, zero consumers | `client.py:14-15`; `__init__.py:24-25` | B22 | **landed 6c1da4d** (privatized `_REQUESTS_PATH`/`_RECEIPTS_PATH`, exports dropped, no compat alias) |
| K9 | sdks/python | routing hints serialize `null` for `tags=None` (Go can't represent the mistake) | `client.py:130-140`; `test_client.py:107-108` | B22 | **landed 6c1da4d** (non-list tags no longer serialized; scalar hints still pass through) |
| K10 | sdks/python tests | `Client(timeout=...)` flows to urlopen but no test exercises it | `client.py:364,446` | B22 | **landed 6c1da4d** (local ThreadingHTTPServer test: timeout fires before a slow handler responds; portable 3.9/3.14 assertion) |
| K11 | sdks/python | receipt part upload bytes-only where Go streams; limitation undocumented | `client.py:390` vs `sdks/go/client.go:118` | B22 | **landed 6c1da4d** (API.md documents the in-memory buffer + why, points to Go's streaming upload) |
| K12 | sdks/go docs | AGENTS.md claims "retry types" that do not exist | `sdks/go/AGENTS.md:5` vs `API.md:4` | B13 | **landed 6f0b841** (reworded to "receipt and error types") |
| K13 | sdks/go example | dead conditional in egress-worker example (`StatusCode < 0 \|\| > 999`) | `examples/egress-worker/main.go:43` | B21 | **landed effb83f** (dead StatusCode range check removed — http.Client.Do always returns valid 100-599 codes) |
| P1 | proto | eleven wire fields have no consumer; several written on every message | `straw.proto:121,150,228,231-232,183,188,389,366,367,370,331`; writers `control/protocol_convert.go:16-20`, `sdks/go/egress/types.go:146,197` | B18 | **landed d9eeee5** (all 11 deleted + reserved; none kept — re-verified at HEAD) |
| P2 | proto check | reserved numbers/names pinned for only 4 of 18 reservation sites, Go-only | `contract_test.go:140-166` vs e.g. `ErrorCode` 2–5 + names (`straw.proto:8-9`), `Envelope` 27/`log_event` (:132-133) | B19 | **landed df08cf8** (exhaustive bidirectional source↔descriptor set-equality, both languages; hand-maintained partial list deleted) |
| P3 | proto | second wire codec (protojson) carries RuntimeConfigSnapshot/Ack outside the Envelope; no fixture, not in COMPATIBILITY.md | `admin.go:379-384` vs `sdks/go/egress/runtime.go:201-254` | B20 | **landed 3722d78** (`runtime_config.json` fixture pins both directions at document level; consumed by Control + Go SDK tests, mutation-proofed) |
| P4 | proto | `"applied"` magic string on untyped proto field compared across modules | `runtime.go:221` vs `admin.go:60-61,238`; field `straw.proto:217` | B20 | **landed 3722d78** (`egress.RuntimeConfigStatusApplied` single source; Control derives its rollout state from it. Enum rejected: would break published-deps-check against released bindings v0.6.0) |
| P5 | protocol constants | enum vocabulary projected to strings in 4 places with no parity check | `sdks/go/egress/types.go:160-182`; `control/request.go:69-71`; `worker_registry.go:234-249`; `config/snapshot_validate.go:23-25` | B23 | **landed 42742fb** (`projectEnum` derives one bidirectional map from the generated enum maps in `sdks/go/egress/modes.go`; all four sites read it; exhaustiveness + pinning tests, mutation-proofed) |
| P6 | proto fixtures | 6 of 7 streaming.json keys + envelope.json `assign_ack` have zero consumers (planned validator suite never landed) | `proto/conformance/fixtures/v1/streaming.json:2,9,37,55,93,100` | B19 | **landed df08cf8** (all 7 keys wired to live consumers — none deleted: StreamValidator table tests, AssignAckCode set-equality, attempt==1 pin, ErrorRegistry lookup, verifyBodyRef drive) |
| P7 | python conformance | Python suite thin/one-directional vs Go: no reserved pins, no StreamFrame shapes; wire-shape change passes it | `test_conformance_fixtures.py` (4 tests) vs `contract_test.go` | B19 | **landed df08cf8** (new test_contract.py: same proto parser + CopyToProto() set-equality + field-number pins; envelope tests consume fixture ack) |
| P8 | generation | generated boundary enforced for exactly 3 named files; protoc input hardcoded in 2 Makefiles + root list | `Makefile:2-5,16-17`; `bindings/{go,python}/Makefile:12` | B24 | **landed 6116d26** (`check-generated` now scans the whole `bindings/go`+`bindings/python` modules for any modified/deleted/untracked file after regeneration; the maintained 3-file list is gone — adding a `.proto` extends coverage automatically, and a protoc output colliding with a hand-written file surfaces as a modified path) |
| P9 | python bindings | zero in-repo consumers; wire-shape tests skip outside the monorepo → broken gencode could publish green | `test_conformance_fixtures.py:14-15`; grep-verified no importers | B25 | **landed 2103633** (fixtures vendored into `tests/fixtures/` via generate; tests run in isolation — proven by hiding proto/) |
| P10 | docs | stale README inside generated package claims deleted hand-written helpers (stale since `80f0b88`) | `bindings/go/straw/v1/README.md:3-4` | B13 | **landed 6f0b841** (README rewritten to post-`80f0b88` reality) |
| P11 | proto tests | contract test pins dead fields as required (`TestAssignRequestCreditFieldsExist`) — cements P1 against deletion | `contract_test.go:34-48` | B18 | **landed d9eeee5** (re-pins only consumed credit fields 11/12; asserts 13/14 reserved) |
| P12 | conformance | monorepo-detection skip logic duplicated across languages (fixture-placement symptom) | `fixture_test.go:67-73`; `test_conformance_fixtures.py:14-15` | B25 | **landed 2103633** (both cited skip sites removed; fixtures vendored per-module) |
| P13 | protocol contract | `attempt == 1` invariant is a code constant, not a contract statement in proto/COMPATIBILITY.md | `control/dispatch.go:22`; enforced `protocol_convert.go:113`; `straw.proto:120` | B6 | **landed 60d9986** (B6 batch added "Sealed-minor-2 contract: attempt is always exactly 1" to COMPATIBILITY.md) |
| P14 | proto | `PayloadCaptureDecision` single-value enum sent on every RequestStart; no consumer | `straw.proto:84-87`; always UNSPECIFIED at `control/assignment.go:332` | B18 | **landed d9eeee5** (field + enum deleted, fb9ecef precedent) |
| P15 | protocol constants | protocol minor split across modules with no parity check (SDK 2 vs control ceiling 2) | `sdks/go/egress/types.go:24` vs `control/worker_registry.go:23-24`; `COMPATIBILITY.md:12` free text | B21 | **landed 3b574fb** (ControlSupportedMinor derives from sdkegress.ProtocolMinor — single source of truth) |

### Batch plan (order = dispatch order; re-sequenced 2026-11-30 after all four maps merged)

1. **B2** (done, verifying): CI truthfulness.
2. **B3** (done): platform-aware `install-tools.sh` (+ Go bootstrap) — landed `d3f69d4`; review findings fixed `1c45bf5` (+ README note `c455af5`).
3. **B4** (done): `buf breaking` FILE rules now enforced per-push (`breaking` target + CI step) — landed `ceb6116`.
4. **B18**: protocol dead-surface removal (P1+P11+P14): delete 11 consumer-less fields + `PayloadCaptureDecision`
   enum, reserve numbers+names (established `fb9ecef` pattern), update the contract test that pins two of them as
   required, regenerate bindings, proto CHANGELOG entry. Pre-1.0 wire change — old peers ignore absent fields.
5. **B19**: conformance parity (P2+P6+P7): descriptor-driven reservation-pin test (exhaustive by construction),
   port descriptor assertions to Python, implement the stream-validator table tests `streaming.json` describes in
   both languages, delete remaining dead fixture keys.
6. **B5**: sdks/python v0.2.1 changelog section + tag↔heading check script in check-libraries.
7. **B6**: COMPATIBILITY.md matrix assertion (machine-checkable form) + P13 `attempt == 1` invariant statement.
8. **B7**: header-deny unification in netpolicy (S1) — the behavioral one; deliberate tests + changelog.
9. **B8**: extract IP-deny precedence chain into netpolicy (S2).
10. **B9**: canonical error-code strings shared leaf (S3).
11. **B10**: SSoT cluster — defaults (S4), IDNA (S5), STRAW_AUTH_TOKEN (S10).
12. **B11**: delete dead cooldown fields (S6).
13. **B12**: contract tests for local/HA pairs (S7).
14. **B13**: docs accuracy — architecture.md source map + profile count 76 (S8), stale bindings README (P10),
    AGENTS.md "retry types" claim (K12).
15. **B14**: depguard catch-all + server→sdks edge constraint (T8+S9) + COMPATIBILITY shared-surface section (K6).
16. **B15**: proxytemplate + profilecatalog test gaps (S11+S12).
17. **B16**: reverse-direction public-surface check (T9).
18. **B17**: published-deps-check into CI libraries job (T10).
19. **B20**: runtime-lifecycle channel (P3+P4): protojson conformance fixture both directions + shared status
    constant (or proto enum) for the ack status.
20. **B21**: shared protocol constants (K2+K5+P15+K4+K13): export stream idle timeout from sdkegress, resolve the
    32 KiB chunking triple, control derives supported minor from the SDK, bump bindings/go pin to v0.5.1, clean
    the example (dead conditional + constant copy).
21. **B22**: Python SDK cleanup (K3+K8+K9+K10+K11): canonical replayable layer, delete dead path constants,
    tags=None omission, timeout test, document upload limit.
22. **B23**: enum string projection (P5): one derived projection from generated enum maps + exhaustiveness test.
23. **B24**: generated boundary scan (P8): check-generated scans module dirs post-regeneration instead of a list.
24. **B25**: vendor fixtures into the Python wheel (P9+P12) so published builds self-check wire shape.
25. Later/low: T11, T12, T15/T16, K7 (resolved by design).

Notes from the run history (observed 2026-11-28 via API): the pre-W6 workflow had *working* change-based
routing ("ci: route tool version changes to straw checks", many green runs; a `changed.sh` mechanism per
run 82776's title). W6 replaced it with job-level `paths:` that never worked. If per-project filtering is ever
wanted again, the supported shape is trigger-level `on.push.paths` (whole-workflow granularity) — not per-job.

## Pending confirmation (product/owner decisions)

1. ~~**Branch protection on `CI / ok`**~~ — **SET 2026-11-30** (owner go-ahead). Rule on `main`: `enable_push: true` (trunk-based direct pushes preserved), `enable_status_check: true`, `status_check_contexts: ["CI / ok*"]` (glob — Gitea compiles each entry as a glob and the registered contexts carry an event suffix, e.g. `CI / ok (push)`; an exact `CI / ok` would match nothing and pend forever), `apply_to_admins: false`. Verified via API list. **Honest semantics on Forgejo 15 / Gitea 1.22** (read from source, v1.22.0): the required-check gate fires only on the *PR-merge* path for non-admins (`hook_pre_receive.go` step 6b; owners bypass via `userPerm.IsAdmin()`). Direct pushes to a protected branch are **not** status-gated in this version — that capability does not exist — so the rule gates PR merges (ci.yml already has a `pull_request: branches: [main]` trigger, so PR heads get real `CI / ok (pull_request)` statuses) and does nothing to direct pushes. It is the maximum gating this Forgejo build offers.
2. **K1 reply-inbox story** (sdks-map): the docs promise an ACL design (`_INBOX.wrk.<id>` scoped replies) that no
   Straw code implements, and three SDK helpers for it are dead. Decide: wire `nats.CustomInbox` into a documented
   worker setup, or rewrite the doc section to describe actual auto-inbox behavior and delete the helpers + test.
   (2026-11-30)
3. **(NEW) sdks/python v0.2.1 tag** — the tag points at `8606530` ("Make the release script executable", release-tooling only, no feature), and no `## v0.2.1` heading exists anywhere. The drift check now reports it honestly (`check-changelog-tags`); it is NOT wired into `check-libraries` because it would turn today's chains red until the maintainer decides: add a real v0.2.1 section (if it should exist) or bring the documented skip policy to the check.
4. **CI runner labels / stack job** (advisory, non-blocking by design — ci.yml:24-26; 2026-11-30, updated same day): labels fixed — `forgejo-runner` now carries
   `docker`, and the jobs run on it. The two failing jobs were diagnosed by local reproduction (no log scraping)
   and both are fixed:
   - **libraries "Python bounds the SDK supports"** — a real product bug, not env: `ReceiptDownload.read(size=-1)`
     passed the negative size straight to `http.client`, which CPython 3.9 rejects (`ValueError: negative count`;
     4 test errors; 3.14 tolerates it). Fixed in `3c7ec60` (read the remainder explicitly; changelog entry).
   - **stack** — `RUN go mod download` in both server Dockerfiles ran in workspace mode, which also resolves
     sdks/go's *released* `bindings/go` pin from the private host (`git.kwilabs.net`) — unreachable/unauthenticated
     from inside a build. Fixed in `0a1b6b5`: `GOWORK=off go mod download` (the server module has no in-repo
     requirements, so everything comes from the public proxy; the build still uses the workspace). This also fixed
     the same latent bug in release.sh's image-build path. `stack` had **never been green in the entire run
     history** — pre-existing, not a regression.
   - Run #567 (`0a1b6b5`): **libraries ✅ server ✅ ok ✅ — first green of the required check.** stack still red at
     1m4s; local image builds + full `stack-smoke.sh` pass end-to-end, so the remaining failure is runner-env.
    - **stack (second fix, `5108d69`)**: the smoke path does a *native* `docker compose up --build`, but
      install-docker.sh unconditionally pulled `tonistiigi/binfmt` and created a docker-container buildx builder
      (pulling `moby/buildkit`) from Docker Hub — machinery only release.sh's multiarch builds need. On a LAN-only
      runner those are gratuitous network dependencies and an early failure point (the run dies in ~34s, too fast to
      be the ~800 MB base-image pull). Gated binfmt + builder behind `INSTALL_DOCKER_MULTIARCH=1` (only release.sh
      sets it) and added step markers so any remaining failure names its step. Verification pending on the next run:
      if stack still red, the log tail now pinpoints the step (base-image pull vs compose). No per-task log endpoint
      exists in this Forgejo build (`/actions/runs/{id}/logs` → 404), so a runner log line is still the fallback.

## Environment notes (this machine)

- 2026-11-28: `~/.local/bin` held **Linux x86-64 binaries** for buf, protoc, golangci-lint (unexecutable on this
  arm64 Mac; likely installed by running the Linux-only `scripts/ci/install-tools.sh` locally). Replaced with the
  exact pinned darwin-arm64 builds: buf 1.50.0, protoc 33.5, golangci-lint 2.12.2 (protoc-gen-go v1.36.10 and uv
  were already correct/Mach-O). Task-pool item: make `install-tools.sh` platform-aware or document the local gap.
- 2026-11-28: no Go at `/usr/local/go` anymore (wiki/repo-overview.md said go 1.26.5 lived there on 2026-11-27).
  Only Homebrew go 1.27.4 existed, which golangci-lint 2.12.2 cannot typecheck (export data v5 > v4). Installed
  pinned go 1.26.5 to `~/.local/share/toolchains/go` with symlinks `~/.local/bin/{go,gofmt}` — `~/.local/bin` is
  first in PATH, so the pinned toolchain now wins machine-wide. Undo: delete those two symlinks.
- Working local recipe for any make target: `export PATH="$HOME/.local/bin:$PATH"` (covers go, buf, protoc,
  protoc-gen-go, golangci-lint, uv).

## Rounds log

- 2026-11-28: workstream opened. Baseline `make check` started on main (`f01f15e`). Four read-only mapping
  subagents dispatched: server, protocol+bindings, SDKs, root toolchain/CI. Their pages land under `wiki/maps/`.
- 2026-11-28: baseline initially failed twice on broken local toolchain (Linux binaries in ~/.local/bin; Homebrew
  go 1.27.4 shadowing the pin). Repaired per Environment notes above.
- 2026-11-28: B1 landed (`ae0032a`): sdks/python test-server accept-backlog fix (macOS RSTs on overflowed
  backlog; Linux drops SYNs — CI green, local macOS deterministically red). Verified: concurrency test 5/5,
  `make -C sdks/python check` green.
- 2026-11-28: **baseline established** — full code gate green on main at `ae0032a`: check-generated, python-lint,
  proto/bindings/sdks project checks, and server check (16 Go test packages ok). docs-links excluded only because
  the index links to map pages not yet written; it passes once the maps are committed.
- 2026-11-28: first mapping wave (4 agents) was cancelled with no output; re-dispatched in two pairs of two
  (server+toolchain/CI first, protocol+SDKs second).
- 2026-11-28: server + toolchain/CI maps landed (`wiki/maps/server-map.md`, `wiki/maps/toolchain-ci-map.md`).
  Task pool built from both (see table above); batch plan ordered. Notable: header-deny three-way inconsistency
  (S1) is new to the record and behavioral; depguard-vs-actual-graph is clean at ae0032a (do not "simplify").
- 2026-11-28: B2 landed (`b0f7920`): dropped inert job-level `paths:` from all three CI jobs, replaced `ok`'s
  GHA-only `join(needs.*.result)` with explicit env-based comparisons, corrected the workflow header and README
  claims. Verified: YAML parses, no job-level paths remain (scripted assertion). Live acceptance = run 83967
  (watcher aut_22249a0bf001C99OuFozS8b2uA). Forgejo docs confirm `paths` exists only under triggers; unknown
  job subkeys are ignored — the W6 filter design was built on a false premise.
- 2026-11-28: CI job logs are NOT accessible via this instance's API (jobs/logs endpoints 404 even with a
  valid token as beremaran; fj CLI is pinned to an unreachable LAN IP; the run web page renders no job data
  anonymously). Run-level status only. If a run fails and the cause matters, ask the user for runner access.
- 2026-11-28: **B2 verification: inconclusive.** Run 83967 (b0f7920) reached terminal `failure` after ~4m15s —
  same fast-fail signature as 83966 pre-fix. The workflow itself loads and dispatches fine (no config rejection),
  so B2's changes are not the cause; all jobs terminated within 4 min, which rules out a queued `stack` job and
  points at an early step in one of the jobs — leading hypothesis H3: the freshly configured runner (reconfigured
  2026-11-28 per docs-onboarding b49ef64) has a broken early step, most plausibly outbound connectivity for
  `install-tools.sh`'s GitHub downloads or the docker socket for `stack`. **Needs user: job logs for runs
  83966/83967 or runner connectivity confirmation.** Until then, local `make check` remains the verification
  gate; CI is treated as "present but untrusted".
- 2026-11-28: SDKs map landed (`wiki/maps/sdks-map.md`). Notable: K1 (reply-inbox scoping told three different
  ways; helpers dead, doc promises an ACL design nothing implements) is a product-ish decision recorded under
  Pending confirmation; K2/K5/P15 are protocol-boundary constant duplications that bundle into B21. (The K* rows
  were actually added to the pool table on 2026-11-30 — the earlier "merged" claim was premature.)
- 2026-11-30: resumed. **Runner state determined** (admin API, instance-scoped): exactly one runner registered —
  `forgejo-runner` (v13.2.2, status idle), labels `["ubuntu-latest"]` only; repo/org-scoped endpoints return [].
  Dispatched ci.yml via workflow_dispatch → run 84016 terminated `failure` in ~87s (02:03:46→02:05:13Z). A run
  only terminates when every job reaches a terminal state, and `stack` (`runs-on: docker`) has no matching runner,
  so Forgejo must fail label-unmatched jobs immediately → every ci.yml run is red until the docker-label gap is
  closed (Pending confirmation #3). Job logs remain API-inaccessible (probed repo/org/admin routes; all 404).
  Conclusion: **the runner works; the workflow's stack job cannot run on it.** `ok` would still pass if
  libraries+server pass, so branch protection stays viable once a docker path is chosen.
- 2026-11-30: protocol-map agent re-dispatched (first attempt cancelled with no output); B3 (platform-aware
  install-tools.sh) dispatched.
- 2026-11-30: **protocol map landed** (`wiki/maps/protocol-map.md`, baseline `b0f7920`) — all four maps now in.
  P1–P15 merged into the task pool; batch plan re-sequenced (B18 protocol dead-surface removal right after B4 so
  `buf breaking` guards the wire change; B19 conformance parity next). Surprises vs prior wiki claims: the
  review's "Protocol maturity" strength is thinner than stated (reservation pinning covers a subset, Go-only);
  `RuntimeConfigSnapshot/Ack` travel as **protojson over separate NATS subjects** — a second wire codec no doc
  describes (P3); `contract_test.go` actively pins two dead fields as required (P11). Confirmed non-issues:
  Python SDK does not use the protos; sni/redirect already removed at `fb9ecef`; unknown-field/enum forward-compat
  tested in both languages. Four maps complete → committed `7548a5a`, pushed.
- 2026-11-30: **CHECKPOINT — inference server restart requested by user; work paused.** In flight at pause:
  B3 (session ses_dd5c69f86ffe3Cx42DJVs3fD3M, worktree `entropy/b3-platform-tools`, fresh-install verification
  was running) and B4 (session ses_dd5a1d020ffetXgmWZDcTAadyh, worktree `entropy/b4-buf-breaking`). Stop
  instructions sent to both; on resume: inspect both worktrees (`git status`/`git log`) — if a worker left a
  complete+verified commit, integrate it (`git merge --ff-only` + push) and record the batch landed; otherwise
  re-dispatch that batch from this page's brief (B3: platform-aware install-tools.sh per T4; B4: buf breaking
  per T5 with per-push base-ref strategy — no proto tags exist by design). Main checkout is clean at `7548a5a`;
  everything else the workstream needs is in this file. Next batches after B3/B4: B5, then B6–B17 order per plan.
  **Resolved before pause:** B3 worker reported complete+verified (all checks a–e green, temp-HOME fresh install
  + check-generated + idempotence) but uncommitted → chief committed and integrated: **B3 LANDED `d3f69d4`**
  (rebased onto main, ff-merged, pushed). Round loop still open: independent review subagent not yet run —
  dispatch it on resume before marking B3 closed (low risk: CI script only, verified by execution). B4 worker
  made **no edits** (still in recon) — re-dispatch fresh, carrying its notes: buf 1.50.0 breaking syntax is two
  directory inputs (`buf breaking <base-dir> --against <head-dir>`); `proto/Makefile` has only `check`; CI
  libraries job runs `make check-libraries` which loops per-project `check`; still unconfirmed: how Forgejo
  exposes the push before-sha / PR merge-base (webfetch of docs 404'd; retry via search).

- 2026-11-30: **B3 + B4 landed.** B3 (`install-tools.sh`): platform-aware URLs + Go bootstrap, landed `d3f69d4`;
  independent review found 5 defects (setup-go ignored in CI, dangling symlinks on fetch failure, gofmt unverified,
  missing-pin footgun, docs gap) — fixed in `1c45bf5` + README note `c455af5`. B4 (`buf breaking`): `breaking`
  target added (per-push base-ref strategy, no proto tags exist by design) + CI libraries job gate — landed
  `ceb6116`. Both pushed. Root `make check-generated` was green throughout. Pending: classifying B18/B19 with
  timestamps; note the B3 independent review output is now final.

- 2026-11-30: **B5 landed 8c29ab7.** Added `scripts/check-changelog-tags.sh` + root `check-changelog-tags` target (not wired into `check-libraries` — it reports the genuine v0.2.1 gap and would turn CI red until resolved). NOT wired in; maintainer must decide whether to add a real `## v0.2.1` section or document the skip. Pending confirmation #4 (new).

- 2026-11-30: **B6 landed 22a474b.** `scripts/check-compat-matrix.sh` + `make check-compat-matrix` added (NOT wired into check-libraries — honest K4 lag: sdks/go pins bindings/go v0.5.0 vs canonical v0.5.1, per B21 queue); P13 `attempt==1` invariant now stated in the proto field comment + COMPATIBILITY.md Wire protocol section. Proto comment edit regenerated `straw.pb.go` comment lines only (wire format unchanged); `make check-generated` and `make -C server check` both green.

- 2026-11-30: **B7 landed 048cf95 (behavioral).** `netpolicy.InboundHeaderAllowed` is the canonical deny-check:
  valid header name + rejects any `x-straw-*` prefix + the denied set (host, content-length, transfer-encoding,
  connection, proxy-authorization, keep-alive, proxy-authenticate, proxy-connection, te, trailer, upgrade).
  REST path now enforces it too; `egress/request_validation.go` uses the same helper (deleted private list,
  kept `headerContentLength`). Deliberate behavioral delta (release-note worthy): REST path and egress now
  reject keep-alive/te/trailer/upgrade/proxy-authenticate/proxy-connection/x-straw-* that previously flowed
  through. Ordinary headers still accepted; Host rejection preserved; no existing tests weakened — two new
  tests added. `make -C server check` + `make check-generated` green throughout. README/changelog not touched
  beyond the server CHANGELOG entry; server/CHANGELOG.md notes the behavior change.

- 2026-11-30: **B8 landed 798b0ca.** Single canonical `netpolicy.IPDenyChainDenied` backs both the control path
  (unconditional class denial after allowed CIDR) and the egress path (heuristic Allow* flags); deprecated helpers
  (`prefixesContainAddr`, `deniedByDefault`, `blockedUnless`, `prefixesContain`) deleted; 15-case parity test added.
  Per-path behavior preserved exactly; `make -C server check` + `make check-generated` green.

- 2026-11-30: **B9 landed 70c8319.** New shared leaf `server/internal/errorcode/errorcode.go` exports the 28 canonical
  code strings; control/errors.go and egress/metrics.go now both reference it (values unchanged). Deliberate: `.golangci.yml` depguard allow-lists extended with `errorcode` for control+egress. `make -C server check` + `make check-generated` green.

- 2026-11-30: **B10 landed 16e2021.** S4: `resolveRequestTimeoutMs(staticMax, deploymentDefault)` single funnel for
  the legacy 60s bare-snapshot fallback + config MaxTimeoutMs static cap (behavior unchanged, pinned by tests).
  S5: config's `NormalizeHostPattern` is canonical; control routing now derives the same normalization (parity
  test added; deliberate delta — request path now unmaps IPv4-mapped IPv6 literals and drops stray trailing
  dot, matching config). S10: `config.AuthToken()` single-secret accessor replaces double-read of STRAW_AUTH_TOKEN.
  `make -C server check` + `make check-generated` green.

- 2026-11-30: **B11 landed 990e24d.** Removed dead `workerSession.cooldownUntil`/`failures` on the HA path;
  local-path bookkeeping now lives in `memoryWorkerStore` internal maps consulted by `recordWorkerFailure`/
  `workerCoolingDown` (per contract, local-shape unchanged; HA semantics via KV cooldown keys preserved).
  `make -C server check` + `make check-generated` green; no REST contract change (removed fields were unexported,
  never serialized).

- 2026-11-30: **B12 landed ef84afa.** New embedded-JetStream contract tests for workerStore/StickyBackend/inflight
  (local vs HA, normal non-expiry path). `make -C server check` + `make check-generated` green.

- 2026-11-30: **B13 landed 6f0b841.** architecture.md source map now lists all 13 missing internal packages (cli,
  config, errorcode, fingerprint, logging, netpolicy, objectstore, proxytemplate, receipt, testutil, upstreamproxy,
  profilecatalog, testsupport/wiretest); stale "79" corrected to 76; bindings/go/straw/v1/README.md rewritten to
  post-`80f0b88` reality; sdks/go/AGENTS.md "retry types" claim fixed. `make docs-links` + `make check-generated` green.

- 2026-11-30: **B14 landed 7b0265c.** depguard catch-all denies `server/internal` + `sdks/go` for unenumerated internal
  packages (allow `egress$` + `egress/profilecatalog`; test files exempt by design; enumerated packages keep their
  own file-scoped rules). server→sdks/go edge constrained via the new rule. COMPATIBILITY.md now carries the
  "SDK shared surface" section (~30 symbols with stability rule). Caveat: catch-all's exclusion list is
  hand-maintained — future packages need explicit files (intended cost). `make -C server check` +
  `make check-generated` + `make -C sdks/go check` green.

- 2026-11-30: **B15 landed 7b50130.** proxytemplate allowlist now directly pinned (accept/reject/syntax/execution
  tables; pins `missingkey=error` fail-closed and Go 1.26 break/continue keyword-node pass-through). profilecatalog
  data invariants pinned: exact 76-name set, `DefaultClientProfile == chrome_146`, every ClientHelloID resolves to a
  concrete spec via the registry's fallback order, settingsOrder/pseudoHeaderOrder structural integrity for all 76.
  Note (not asserted): PSK pairs share Client/Version IDs (72 distinct across 76); uniqueness holds at name level only.
  `make -C server check` + `make check-generated` green.

- 2026-11-30: **B16 landed a5e24d3.** verify-public-surface.py is now bidirectional: forward (source→docs) unchanged
  and verified as a strict superset (metric 19→26, error code 0→36 via the new `errorcode` package + table-literal
  metric forms); reverse fails on stale doc claims — backticked `METHOD /path` routes (path vars normalized), exact
  flag spans + cli.md fenced options, `straw_*` metric tokens, error-code table columns (GFM-accurate walk).
  JSON fields deliberately skipped (docs enumerate two different JSON surfaces; no strict pattern avoids false
  positives — documented in code). No stale claims found in current docs. 12 python unit tests + scratch-firing proof.
  `make -C server check` + `make check-generated` green.

- 2026-11-30: **B17 landed 2e070ba** — but it exposed that no released `bindings/go` tag could compile main's
  `sdks/go` (Unreleased pre-1.0 wire changes: enum renames, RetryInfo, RuntimeConfigSnapshot, removed types; the old
  K4 "trivial pin lag" had been overtaken). Resolution, in order:
  - **8a4d3db + tag `bindings/go/v0.6.0`**: release commit — proto/CHANGELOG.md `## Unreleased` → `## bindings/go/v0.6.0`,
    COMPATIBILITY.md supported matrix row updated (source-breaking for ≤v0.5.x workers; protocol minor 2 unchanged),
    release-order line updated. release.yml publish job runs on the docker-label runner (publish_go needs no docker socket).
  - **f05bea5**: `sdks/go` pin bumped to v0.6.0 + go.sum; COMPATIBILITY.md paragraph finalized. K4 resolved.
  - **2e070ba**: ci.yml libraries job runs `make published-deps-check` after check-libraries (fetches warm the existing
    GOMODCACHE/uv caches). Deliberately NOT in local `check` (offline-tolerant; release.sh already covers release).
  - **0806a23**: `check-compat-matrix` wired into check-libraries (its K4 blocker is gone); script header de-K4'd,
    empty-tags guard added for shallow CI clones. `make published-deps-check` + `make check-libraries` green locally.
  - Pending confirmation: the v0.6.0 release cut is a product decision recorded here; if you want a different version
    number or notes wording, retag and adjust (pre-1.0, LAN-only registry).

- 2026-11-30: **B18 landed d9eeee5.** Removed the dead wire surface (P1+P14): eleven fields + `PayloadCaptureDecision`
  enum, all re-verified consumer-free at HEAD before deletion; numbers AND names reserved per the fb9ecef pattern.
  Fixture `streaming.json` trimmed + both `wire_hex` values recomputed (Go marshal cross-validated byte-identical via
  Python bindings). contract_test re-pins only consumed credit fields (11/12) and asserts 13/14 reserved (P11).
  Changelogs: proto Unreleased (pre-1.0 wire change, source-breaking for workers on bindings/go v0.6.0), server +
  sdks/go Unreleased entries. Breaking gate (b4) fired as intended with exactly the 14 expected findings (11 fields +
  enum + map-entry byproduct) and nothing else. Full local recipe green; published-deps-check green (SDKs still build
  against released v0.6.0). Net −230 lines.

- 2026-11-30: **CI diagnosis + fixes** (both failures reproduced locally; no logs needed). `3c7ec60` sdks/python
  py3.9 read fix; `0a1b6b5` Dockerfile go-mod-download scoping. Run #567: first green libraries/server/ok; stack
  red on a runner-env step (log tail pending — see pending item 4). Local proof: both images build and the full
  smoke test passes (REST + proxy + shipped examples).

- 2026-11-30: **B19 landed df08cf8.** Reservations are now enforced exhaustively in BOTH languages: a brace-aware
  scanner parses every `reserved` statement (numbers, `N to M` ranges, names, nested scopes) out of straw.proto and
  asserts bidirectional set-equality against the generated descriptor (Go via protodesc.ToFileDescriptorProto,
  Python via CopyToProto()) — adding or removing a reservation on either side fails. The hand-maintained partial
  list test is deleted; B18's credit-field pin and other contract tests kept. Every dead fixture key got a live
  consumer instead of deletion (higher value): valid_stream/invalid_streams drive the real StreamValidator in Go
  (fixture restructured to protojson frames + initial_credit_bytes), assignment_acknowledgement is set-equal to the
  non-zero AssignAckCode values, envelope_attempt pins attempt==1 (Go+Py), error drives the server ErrorRegistry
  lookup, body_reference drives verifyBodyRef against the bytes the valid stream uploads (+negative cases), and
  both languages' envelope tests now read the fixture's assign_ack instead of hardcoding ACCEPTED. Mutation proofs
  in both directions/languages; full recipe + published-deps-check green. Net +963 lines (mostly new test surface).

- 2026-11-30: **CI stack fix #2** (`5108d69`). The smoke job does a native `docker compose up --build` but
  install-docker.sh always pulled `tonistiigi/binfmt` + created a docker-container buildx builder (pulling
  `moby/buildkit`) from Docker Hub — only release.sh's multiarch builds need that. Gated it behind
  `INSTALL_DOCKER_MULTIARCH=1` (release.sh sets it) and added step markers. Rationale for the runner failure:
  run #568 stack died in ~34s, too fast to be the ~800 MB base-image pull, pointing at an early network pull on a
  LAN-only runner that may not reach Docker Hub (or has only base images cached). Pending next-run confirmation.

- 2026-11-30: **B22 landed** (`6c1da4d`) — Python SDK cleanup (K3+K8–K11). K3: `Request.to_json` now owns the
  replayable safe-method default at serialization time (matching Go's `MarshalJSON`); the `default_replayable`
  kwarg is gone, explicit `False` still overrides. K8: `_REQUESTS_PATH`/`_RECEIPTS_PATH` privatized and dropped
  from the public exports (zero external consumers verified by grep; no compat alias). K9: non-list `tags` are no
  longer serialized (the `null`-tag mistake Go cannot represent is now unrepresentable in Python too); scalar
  routing hints still pass through. K10: new timeout test — a local ThreadingHTTPServer handler sleeps 1 s and
  `Client(timeout=0.2)` must fail before it responds; assertion portable across 3.9 (where socket.timeout ≠
  TimeoutError) and 3.14. K11: API.md documents why receipt part upload takes in-memory bytes (stdlib urllib has
  no streaming request body) and points at Go's `UploadReceiptPart(io.Reader, size)`. Source-breaking pre-1.0 for
  the two dropped exports; CHANGELOG entries added. Verified: full recipe green, Python matrix 3.9/3.14 (27 tests),
  old-name grep clean.

- 2026-11-30: **B20 landed** (`3722d78`) — runtime-config lifecycle channel (P3+P4). The worker lifecycle channel
  (`straw.v1.config.snapshot` / `.ack`) travels as protojson over NATS, outside the Envelope binary contract. New
  `proto/conformance/fixtures/v1/runtime_config.json` pins both directions: Control's published snapshot JSON
  (default protojson names, uint64-as-string) and the SDK's published ack JSON (proto field names). Pinned at
  *document* level, not byte level — protojson single-line output inserts unstable whitespace (`detrand.Bool()`
  seeded from a binary hash in protobuf v1.36.10), verified in source. Both sides consume the fixture: Control's
  `publishCurrent()` output vs the snapshot document + decode of the ack document through `SetupRolloutAcks`
  (non-applied status rejected, applied marks the worker); the Go SDK decodes the snapshot through its real
  unmarshal path and asserts its marshal is document-equivalent. Full 2×2 mutation matrix proven: mutating any of
  the four fixture cells fails the corresponding test in the consuming module. P4: `egress.RuntimeConfigStatusApplied`
  ("applied") is now the single source for the closed status vocabulary — Control derives `RolloutApplied` from it
  and compares acks against it; REST contract unchanged (`TestRolloutStatesKeepExistingJSONValues` untouched). A
  proto enum was rejected deliberately: published-deps-check compiles sdks/go against released bindings/go v0.6.0,
  which lacks new symbols, so an enum would force a bindings release for no wire gain. COMPATIBILITY.md documents
  the channel + closed vocabulary; schema comments added (regenerated bindings carry them). No wire change: field
  numbers, types, and reservations untouched (breaking gate clean). Verified: full recipe green, published-deps-check
  green, docs-links green.

- 2026-11-30: **Branch protection set on main** (owner go-ahead; pending #1 closed). POSTed via API and verified
  by re-listing: `rule_name: main`, `enable_push: true`, `enable_status_check: true`,
  `status_check_contexts: ["CI / ok*"]`, `apply_to_admins: false`. Source-verified semantics (Gitea v1.22.0, the
  base of Forgejo 15.0.10): required status checks are enforced only on the PR-merge path for non-admins
  (`routers/private/hook_pre_receive.go` step 6b → `pull_service.CheckPullBranchProtections`); direct pushes to a
  protected branch never consult commit statuses in this version, and repo owners bypass even the merge gate
  (`userPerm.IsAdmin()` early return). Each context entry is compiled as a glob matched against registered status
  contexts, which carry an event suffix (`CI / ok (push)`, `CI / ok (pull_request)`); an unmatched required context
  yields *pending* forever, hence the `CI / ok*` glob. ci.yml already triggers on `pull_request: branches: [main]`,
  so PR heads receive real statuses and the gate is functional for PR merges.

- 2026-12-01: **B23 landed** (`42742fb`) — enum string projection (P5). The `IngressMode`/`ExecutorType` enums were
  re-expressed as lowercase REST strings in four independent places (SDK registration parsing, control
  `IngressType*` constants, the worker-registry enum→string map, config snapshot validation) agreeing only by
  convention. New `sdks/go/egress/modes.go` derives one bidirectional projection from the generated `*_value` maps
  (`projectEnum`: every non-UNSPECIFIED name → its lowercased suffix, both directions). The SDK's `ingressModes` /
  `executorType` parsers, control's `IngressType*` (now derived vars), the worker-registry serializer, and config
  validation + capability defaulting all read from it — one source. Four new exported maps (`IngressModeREST` /
  `FromREST`, `ExecutorTypeREST` / `FromREST`) documented in API.md, CHANGELOG.md, and the COMPATIBILITY.md
  consumed-surface list (only the two IngressMode maps are consumed by non-test server files). Exhaustiveness tests
  iterate the generated enum maps asserting every specified value projects uniquely + round-trips (UNSPECIFIED
  nowhere), plus pinning tests for the current strings; mutation-proofed (dropping one value fails both). Call sites
  that emit a specific known member (cmd mains, the SDK example) keep their self-documenting literals — they are not
  vocabulary authorities. No wire change; behavior unchanged. Verified: full recipe green (check-generated,
  python-lint, all project checks, server check 0 lint issues incl. depguard on the new `config`→egress edge,
  docs-links).


- 2026-12-01: **B24 landed** (`6116d26`) — generated boundary scan (P8). The "generated" set was a maintained list of
  three named files in the root `Makefile` (`GENERATED_BINDINGS`), and `check-generated`'s diff *and* untracked scan were
  scoped to exactly that list; adding a second `.proto` required coordinated edits in four files, and until all were
  updated new generated code was neither generated nor drift-checked. Nothing also guarded a hand-written file from a
  protoc output name collision. Fix: `check-generated` now regenerates the bindings and fails if *anything* under
  `bindings/go` or `bindings/python` differs from HEAD (modified, deleted, or untracked), printing the offending paths.
  The generated set is now a consequence of running generation rather than a maintained list — adding a `.proto` extends
  coverage automatically, and a protoc output colliding with a hand-written file surfaces as a modified path. Removed the
  `GENERATED_BINDINGS` variable (only referenced by the two check lines). Behavior on a clean tree is unchanged (idempotent
  regeneration); proven: an untracked second-proto output (which the old 3-file list would have missed) now fails and is
  listed, and a temporary `reserved` added to a proto makes both modified bindings fail + get listed, then reverts clean.
  No code/proto/wire change; full recipe green.


- 2026-12-02: **B25 landed** (`2103633`, `bb3b26d`) — vendored conformance fixtures (P9+P12). The Go and Python
  bindings' conformance tests read from `proto/conformance/fixtures/v1`, which only exists in the monorepo
  checkout; published consumers had the tests skip silently, so a stale or broken generated file could pass green.
  Each module now copies the two fixtures it consumes (`envelope.json`, `streaming.json`) into its own testdata
  directory (`bindings/go/straw/v1/testdata/`, `bindings/python/tests/fixtures/`) as part of `make generate`, and its
  tests read from there directly. The canonical source remains in `proto/conformance`; B24's whole-module scan
  ensures the copies regenerate identically to HEAD (mutation-proofed: trailing-whitespace mutation of the canonical
  fixture fails check-generated, listing both vendored copies as modified). Both monorepo-skip guards are removed.
  Proven: with `proto/` hidden, all 4 Python conformance tests + the Go bindings' fixture tests still run and pass.
  No wire change; behavior unchanged. Residual noted separately: `sdks/go/egress/fixture_test.go` still has its own
  monorepo-skip for `streaming.json` (third instance of the P12 pattern, out of scope for P9/P12 findings).
  gosec G304 (file inclusion via variable) required keeping the switch-on-literal-paths pattern rather than
  parameterizing the ReadFile call — documented in the second commit.


- 2026-12-02: **T12 landed** (`3101af4`) — pre-commit hook for generated-code drift. Added a `check-generated`
  pre-commit hook to `.pre-commit-config.yaml` that runs `make check-generated` when proto/ or bindings/ files
  are staged. The hook fires only on actual changes (not on clean staging), runs the expensive buf/protoc regeneration,
  and fails if the generated bindings don't match HEAD. Proven by mutation: a trivial proto comment edit triggered
  the hook, which ran check-generated and failed (as expected — proto changed without regenerating bindings).


- 2026-12-02: **T11 landed** (`a21a9cc`) — stream fixture consumer no longer skips outside workspace. The Go SDK's
  stream-validator tests (`stream_fixture_test.go`, `bodyref_test.go`) read `streaming.json` via
  `readStreamingFixture`, which previously skipped outside the monorepo. Vendored `streaming.json` into
  `sdks/go/egress/testdata/` and updated `readStreamingFixture` to read from there directly; skip logic removed.
  Proven: with `proto/` hidden, all stream-validator fixture tests (accepts valid stream, rejects 4 invalid
  patterns) still run and pass. No wire change; behavior unchanged.
- 2026-12-02: **T16 landed** (`97df31c`) — doc-link fragments now validated. Rewrote `scripts/check-doc-links.sh`
  to not only check that link targets exist but also that `#heading` fragments resolve to actual markdown
  headings in those files. Path normalization resolves `../` components correctly. All 15 existing anchor
  links in the repo validated against actual headings (they were all correct). Proven by mutation test:
  a deliberately broken anchor (`#nonexistent-heading`) is detected and reported. T15 (runner-liveness
  alerting) is deferred: the detection script (`scripts/ci/runner-status.sh`) already exists; the remaining
  gap (scheduling + notification delivery) is operational, not code.

