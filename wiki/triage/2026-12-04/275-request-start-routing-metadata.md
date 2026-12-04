# Triage #275 — [Cleanup]: Remove unused RequestStart.routing_metadata wire field

Date: 2026-12-04
Repo state: straw-monorepo @ 47ee676
Mode: recommend-only at dispatch; maintainer authorised tracker writes mid-task, step 5 applied the same day
Worker: proto-wire-A

## Claim

The issue asserted that `RequestStart.routing_metadata` (field 5) is declared in the proto but no code reads or writes it — the proto declaration was the only repository hit — and asked for removal with field-number/name reservation, binding regeneration, and changelog recording.

## Category

enhancement — dead-wire-surface cleanup, not a defect.

## State recommendation

wontfix (already implemented)
Confidence: high

## Verification

**confirmed** — the "unused" claim was true when filed (2026-11-13) and the requested removal was merged on 2026-11-30 in commit `d9eeee5` ("proto: remove dead wire fields and PayloadCaptureDecision"), alongside ten sibling dead fields. The issue was never closed after the work landed.

Commands run at 47ee676 and results:

- `git log --format='%h %ci %s' -8 -- proto/CHANGELOG.md`: found `d9eeee5` (2026-11-30).
- `git show --stat d9eeee5`: 23 files spanning proto, both bindings, fixtures, server control/egress, and the Go SDK.
- `grep -n -A35 'message RequestStart' proto/straw/v1/straw.proto`: `RequestStart` no longer declares `routing_metadata`; it carries `reserved 1, 5, 6, 8, 10, 13, 15;` with `"routing_metadata"` among the reserved names (together with `mode`, `selected_route_id`, `deadline_unix_ms`, `payload_capture_decision`, `redirect_policy`, `policy_version`).
- Repo-wide unrestricted grep for `routing_metadata` and `RoutingMetadata` (excluding `.git/`, `wiki/`, and the two generated descriptor files): only hits are the proto `reserved` statement and `proto/CHANGELOG.md` (the removal record), plus compiled Python `__pycache__` blobs embedding the serialized descriptor. No server, SDK, binding source, script, fixture, or doc reads or writes the field.
- `proto/CHANGELOG.md` Unreleased section: "Remove eleven wire fields with no consumer … `RequestStart.routing_metadata` (5) … Every removed field number and name is reserved." `server/CHANGELOG.md` 0.4.0 records "request routing metadata and selected route ID".
- Domain concept survived: `grep -rn 'SelectedPoolId' server/internal/control/*.go` shows Control setting `RequestStart.selected_pool_id` (field 7) on every assignment (`server/internal/control/assignment.go:326` at 47ee676), so the routing outcome the metadata field would have carried is still on the wire.
- `go build ./...` and `go test ./straw/v1/ -count=1` in `bindings/go`: both pass (ok, 0.774s).

## Which kind of "unused"

**code-unused** at the time of filing: the proto declaration was the only occurrence anywhere. For COMPATIBILITY.md this is the cleanest case — pre-1.0 no-backwards-compatibility policy applied, and the executed removal matched the policy exactly: field deleted, number 5 and name reserved, bindings and conformance fixtures regenerated in the same commit (the repo's rule that a `proto/` change reaches every consumer in one commit), removal recorded in `proto/CHANGELOG.md` and `server/CHANGELOG.md`. `COMPATIBILITY.md` itself carries only policy-level notes, not the field-level registry; the issue's literal COMPATIBILITY.md mention is the sole item not done verbatim, and the closing comment offers to reopen if the maintainer wants it enumerated there.

## Redundancy check

Searched by domain concept: routing information on `RequestStart`. What exists at 47ee676 is `selected_pool_id` (set by Control on assignment) — the single-source carrier for the routing decision. No `routing_metadata`-shaped structure exists elsewhere (no SDK type, no server struct, no fixture key). The cleanup is complete in `d9eeee5`; nothing further was built that would make this redundant twice over.

## Prior-rejection check

`.out-of-scope/` does not exist in this repo as of 2026-12-04 (verified with `ls`; not created). Nothing to surface; none was needed since the closure reason is already-implemented, not rejection.

## Reasoning

Identical shape to #276: a real dead field, removed 17 days after filing in the eleven-field dead-wire sweep (`d9eeee5`), ticket left open. Every element of the proposed outcome is present at 47ee676. The only judgement call left for the maintainer is whether COMPATIBILITY.md should enumerate removed fields or keep deferring to the changelog — a docs-policy question that affects all eleven, not just this one.

## Risks and blockers

None for closing. The removal was a pre-1.0 source-breaking wire change for workers built against `bindings/go/v0.6.0`, already documented; old encodings decode with removed bytes as unknown fields. Cross-checked against `ready-for-agent` issues: no overlap or blocking relation with #285 (config vocabulary — different layer), #268 (TLS profile alias), or #269 (test-only provider). No double-booking risk.

## Draft agent brief

None — wontfix, nothing to build.

## Applied 2026-12-04

Label: needs-triage -> wontfix  (verified via GET: ['area/proto', 'kind/cleanup', 'wontfix'])
Comment posted: yes — triage comment documenting the removal in `d9eeee5` (2026-11-30) with reservation, same-commit regeneration, changelog records, and the surviving `selected_pool_id` carrier; offers reopen for field-level COMPATIBILITY.md enumeration. Starts with the mandated AI disclaimer.
Closed: yes — `fj issue close 275 -w "already implemented: ..."` at 2026-12-04T06:17:24Z (close reason auto-commented).
Verified label list after write: `['area/proto', 'kind/cleanup', 'wontfix']`, state `closed`, `closed_at: 2026-12-04T06:17:24Z`. Comment presence verified via REST comments endpoint (disclaimer line first).