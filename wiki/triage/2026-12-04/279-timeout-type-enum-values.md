# Triage #279 — Reserve unused TimeoutType enum values

Date: 2026-12-04
Repo state: straw-monorepo @ 47ee676
Mode: recommend-only at investigation time; state label and comment applied 2026-12-04 under the maintainer's lifted write authorization
Worker: proto-enum-B

## Claim

The issue (filed 2026-11-13) asserts that egress emits only `TIMEOUT_TYPE_UNSPECIFIED` and `TIMEOUT_TYPE_TOTAL_DEADLINE_TIMEOUT`, that values 1–6 (`ASSIGNMENT_TIMEOUT`, `CONNECT_TIMEOUT`, `RESPONSE_HEADER_TIMEOUT`, `IDLE_TIMEOUT`, `UPLOAD_TIMEOUT`, `DOWNLOAD_TIMEOUT`) are declared but never produced by any code path, and that control merely stringifies whatever value arrives. It asks to confirm whether per-phase timeout reporting is still intended: reserve the values and names if unsupported by design, implement the emission if intended.

## Category

`enhancement` (cleanup) — but the issue is conditional by construction: it is a product-intent question with two proposed resolutions, not a specification.

## State recommendation

**needs-info**
Confidence: high that needs-info is the honest state. The issue explicitly asks the maintainer to "confirm whether per-phase timeout reporting is still intended", and the evidence below shows the branches have very different blast radii. The reporter is the maintainer, so the question goes back to them with the evidence attached.

## Verification

**Claim confirmed**, with material context the issue omits.

Facts established at `47ee676`:

- Emission side (the issue's cite is accurate): `server/internal/egress/execution_error.go:37` is the only production TimeoutType emission — `TOTAL_DEADLINE_TIMEOUT`. `registration.go:49–50` and `response_frames.go:103–104` omit the field when it is `UNSPECIFIED`.
- Control side: `protocol_error.go:54–55` maps a wire `ErrorFrame.TimeoutType` to the public error via `timeoutTypeName` (`protocol_convert.go:78–83`: generated enum `String()` → trim `TIMEOUT_TYPE_` → lowercase). "Control merely stringifies whatever value arrives" is accurate.
- Control's own dispatch pipeline produces only three internal timeout strings — `assignment_timeout`, `total_deadline_timeout`, `idle_timeout` (`dispatch.go:32–34`, used in `assignment.go:283,292–294` and `response_stream.go:128,137`). None of them travel on the wire.
- **The values are not dead schema.** `docs/end-users/request-api.md:194` documents six public `timeout_type` error-detail strings — `assignment_timeout`, `connect_timeout`, `response_header_timeout`, `idle_timeout`, `upload_timeout`, `total_deadline_timeout` — which are exactly enum values 1–5 and 7.
- Three documented strings (`connect_timeout`, `response_header_timeout`, `upload_timeout`) have zero producers in either layer today: no egress emission, no control internal string. They are reachable only if a peer sends them on the wire, which no shipped worker does.
- `DOWNLOAD_TIMEOUT` (6) is the one value that is neither documented nor produced: a grep across docs, proto, server, bindings, and SDKs hits only the enum definition itself.
- A test pins the wire→public path: `TestErrorFrameTimeoutTypeRemainsPublic` (`server/internal/control/upstream_proxy_dispatch_test.go:208–217`) feeds a wire `CONNECT_TIMEOUT` and expects the public string `connect_timeout`.
- No planned-emission evidence exists in the repo: `server/ROADMAP.md` has zero timeout mentions; no "per-phase" timeout material anywhere in `docs/` or `wiki/`.

Commands run and results:

| Command | Result at `47ee676` |
| --- | --- |
| `grep -rn "TimeoutType\|timeout_type" server/internal/egress/*.go \| grep -v _test` | only `execution_error.go` (TOTAL_DEADLINE emission), `registration.go` / `response_frames.go` (omission logic) |
| `grep -rn "timeoutTypeTotalDeadline\|timeoutTypeAssignment\|timeoutTypeIdle\|timeoutTypeConnect" server/ --include="*.go"` | control constants at `dispatch.go:32–34`; uses in `assignment.go`, `response_stream.go`; no `timeoutTypeConnect` |
| `grep -rn "connect_timeout\|response_header_timeout\|upload_timeout" server/ --include="*.go" \| grep -v _test` | one unrelated hit (`errorcode.go:45`, the `upstream_connect_timeout` error *code*); zero producers of the documented timeout_type strings |
| `grep -n "timeout_type" docs/end-users/request-api.md` | lines 182, 194, 212 — the documented six-string vocabulary |
| `sed -n '208,217p' server/internal/control/upstream_proxy_dispatch_test.go` | `TestErrorFrameTimeoutTypeRemainsPublic` pins `CONNECT_TIMEOUT` → `connect_timeout` |
| `grep -rn -i "timeout" server/ROADMAP.md` | zero matches |
| `grep -rn -i "per-phase" docs/ server/ROADMAP.md wiki/` | zero matches outside the triage reports |

## Reserve vs delete

The issue offers two branches (reserve vs implement); the evidence adds a third framing (keep as documented contract). Consequences of each, at `47ee676`:

- **Reserve 1–6** (`reserved 1 to 6;` plus the six names): deletes the generated constants, so `TestErrorFrameTimeoutTypeRemainsPublic` breaks and needs rework; `timeoutTypeName` on an unknown wire value yields the numeric string (proto3 open enums decode unknowns), silently changing the public contract for any peer that sends 1–6; the three unproducible documented strings become permanently unproducible; `request-api.md` must then either keep six strings nothing can emit or shrink to what the system produces. Control's internal strings (`assignment_timeout`, `idle_timeout`) are REST-layer only and survive untouched.
- **Implement the emission**: a two-layer feature, not a one-liner — `assignment_timeout` is control-side (the worker cannot produce it), while connect, response-header, upload, and download are worker-side phases the executor does not currently classify. Needs its own design and brief.
- **Keep as-is**: the values stay honest names for timeout phases the system models but does not yet report per-phase; the cost is continued "unused" surface that will keep generating cleanup tickets (the pass summary's observation 3).

## Redundancy check

Not implemented, not reserved: values 1–6 are still declared at `47ee676` with no reservation. No per-phase emission exists in egress or control (searched both packages, production and test code). Searched `proto/`, `server/`, `bindings/`, `sdks/`, `docs/`, `wiki/`, and `server/ROADMAP.md`.

## Prior-rejection check

At investigation time `.out-of-scope/` did not exist; it now holds one file, `unused-public-sdk-api.md` (created 2026-12-04 during this pass for #281's class of request), governing removal of exported public SDK API. It does not resemble this request — proto enum tags are not SDK symbols. Honest near-miss, though: that file's principle "a symbol described in end-user documentation is a published commitment" is thematically the same concern as the documented `timeout_type` strings here, and it reinforces that the reservation branch cannot be executed without a `request-api.md` decision.

## Reasoning

The issue is a question, not a specification, and it is addressed to the maintainer by the maintainer. Reserving unilaterally would orphan documented public strings and force a docs retraction nobody has authorized; implementing unilaterally would invent a feature. The honest state is needs-info: the three questions posted on the issue (intended or not; what happens to the documented vocabulary if reserved; whether the test and mapping rework may fold into the same change) are exactly the decisions that unblock whichever branch wins.

## Risks and blockers

- Blocked on the reporter's answer; the issue stays open with `needs-info`.
- If reserve wins: the rework scope (pin test, `timeoutTypeName` behavior for unknown wire values, `request-api.md` vocabulary) must be specified before agent delegation — the current issue body mentions none of it.
- If implement wins: two-layer design (worker-side phases plus control-side assignment timeout) needs its own brief; `assignment_timeout` cannot come from the worker.
- No dependency edges (`fj issue depend list 279` → none). No overlap with #285/#268/#269 (server-internal) or the sibling proto issues #274–#276 (wire fields, different mechanism).

## Draft agent brief

Not applicable — needs-info. A brief becomes possible once the reporter answers; the reserve branch would need the rework scope added, the implement branch needs design first.

## Applied 2026-12-04

- Label: `needs-triage` → `needs-info` (via `fj issue edit 279 labels --rm needs-triage --add needs-info`)
- Comment posted: yes — Triage Notes per the skill template: established-so-far (claim confirmed; documented six-string vocabulary; zero-producer strings; branch consequences) plus three specific questions to @beremaran
- Closed: no — needs-info issues stay open per the skill
- Verified via `GET /api/v1/repos/straw/straw-monorepo/issues/279`: state `open`, labels `['area/proto', 'kind/cleanup', 'needs-info']` — no `needs-triage` remnant