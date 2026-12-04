# Triage #276 — [Cleanup]: Remove never-set Envelope.trace_context wire field

Date: 2026-12-04
Repo state: straw-monorepo @ 47ee676
Mode: recommend-only at dispatch; maintainer authorised tracker writes mid-task, step 5 applied the same day
Worker: proto-wire-A

## Claim

The issue asserted that `Envelope.trace_context` (field 8) is never set by any production or test code path — the only repository reference was a defensive copy in the Control reply path forwarding always-empty bytes — and asked for its removal with field-number/name reservation, binding regeneration, and changelog recording.

## Category

enhancement — dead-wire-surface cleanup, not a defect.

## State recommendation

wontfix (already implemented)
Confidence: high

## Verification

**confirmed** — the "unused" claim was true when filed (2026-11-13) and the requested removal was merged on 2026-11-30 in commit `d9eeee5` ("proto: remove dead wire fields and PayloadCaptureDecision"), 17 days after filing. The issue was never closed after the work landed.

Commands run at 47ee676 and results:

- `git log --format='%h %ci %s' -8 -- proto/CHANGELOG.md` and `-- proto/straw/v1/straw.proto`: found `d9eeee5` (2026-11-30) "proto: remove dead wire fields and PayloadCaptureDecision" touching the proto, both bindings, fixtures, server, and SDK.
- `git show --stat d9eeee5`: 23 files, including `proto/straw/v1/straw.proto`, both binding descriptor files, `proto/conformance/fixtures/v1/streaming.json`, and `server/internal/control/worker_nats.go` (1 line removed — the dead copy the issue called out).
- `grep -n -B5 -A40 'message Envelope' proto/straw/v1/straw.proto`: the `Envelope` message no longer declares `trace_context`; it carries `reserved 8, 27;` and `reserved "trace_context", "log_event";`.
- Read `server/internal/control/worker_nats.go` reply-envelope builder: it copies only request id, deployment id, trace id, deadline, attempt, and protocol minor. The `trace_context` forwarding copy is gone.
- Repo-wide unrestricted grep for `trace_context` and `TraceContext` (excluding `.git/`, `wiki/`, and the two generated descriptor files): only hits are the proto `reserved` statement, `proto/CHANGELOG.md` (the removal record), and compiled Python `__pycache__` blobs embedding the serialized descriptor. No Go, Python source, SDK, script, fixture, or doc reads or writes the field.
- `proto/CHANGELOG.md` Unreleased section: "Remove eleven wire fields with no consumer … `Envelope.trace_context` (8) … Every removed field number and name is reserved." `server/CHANGELOG.md` 0.4.0 records "envelope trace context".
- `go build ./...` and `go test ./straw/v1/ -count=1` in `bindings/go`: both pass (ok, 0.774s) — the tree at 47ee676 is self-consistent with the removal.

## Which kind of "unused"

**code-unused** at the time of filing: nothing in the monorepo read or wrote the field except the empty-bytes copy. That is the easiest case for COMPATIBILITY.md: pre-1.0, the policy is no backwards compatibility unless asked for, and the executed removal followed it exactly — field deleted, number 8 and name reserved, bindings and fixtures regenerated in the same commit per the same-commit rule, removal recorded in the changelogs. `COMPATIBILITY.md` itself was not amended to enumerate the field; it carries the policy-level notes instead ("removed unused types" for `v0.6.0`, "reservations for removals"), and the field-level registry is `proto/CHANGELOG.md`. The issue's literal COMPATIBILITY.md ask is the only item not done verbatim; the triage comment offered to reopen if the maintainer wants field-level enumeration there.

## Redundancy check

Searched by domain concept, not issue wording: the tracing concept on the envelope. `Envelope.trace_id` (field 3) survives and is used (the reply builder copies it; SDK assignment code reads it). `trace_context` was a second, never-set tracing sibling; nothing replaced it and nothing needs to. No implementation of the requested cleanup exists beyond `d9eeee5` itself — the cleanup is done, which is exactly why this is wontfix-already-implemented rather than wontfix-rejected.

## Prior-rejection check

`.out-of-scope/` does not exist in this repo as of 2026-12-04 (verified with `ls`; not created). Nothing to surface. None was needed: the skill writes there only for *rejected* enhancements, and this issue was closed as already implemented.

## Reasoning

The issue described a real dead field, and the repo removed it — just after the issue was filed and without closing the ticket. Every element of the proposed outcome (removal, reservation, dead-copy deletion, regeneration, changelog recording) is present at 47ee676 in commit `d9eeee5` and the `bindings/go v0.6.0` release line. There is no residual work except an optional one-line COMPATIBILITY.md mention, which the closing comment offers to reopen for.

## Risks and blockers

None for closing. The removal itself was a pre-1.0 source-breaking wire change for workers built against `bindings/go/v0.6.0`, already documented as such in `proto/CHANGELOG.md`; old encodings decode with the removed bytes retained as unknown fields. Cross-checked against the three `ready-for-agent` issues: #285 (config-side destination-rule vocabulary) touches a different layer with no proto change and no blocking relation; #268 (TLS profile alias) and #269 (test-only pool policy provider) are unrelated. No double-booking risk.

## Draft agent brief

None — wontfix, nothing to build.

## Applied 2026-12-04

Label: needs-triage -> wontfix  (verified via GET: ['area/proto', 'kind/cleanup', 'wontfix'])
Comment posted: yes — triage comment documenting that the removal landed in `d9eeee5` (2026-11-30) with reservation, regeneration, and changelog records; offers reopen if field-level COMPATIBILITY.md enumeration is wanted. Starts with the mandated AI disclaimer.
Closed: yes — `fj issue close 276 -w "already implemented: ..."` at 2026-12-04T06:13:03Z (close reason auto-commented).
Verified label list after write: `['area/proto', 'kind/cleanup', 'wontfix']`, state `closed`, `closed_at: 2026-12-04T06:13:03Z`. Comment presence verified via REST comments endpoint (disclaimer line first).