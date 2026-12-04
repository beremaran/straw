# Triage #274 — [Cleanup]: Remove unused SNI host-mismatch policy field

Date: 2026-12-04
Repo state: straw-monorepo @ 47ee676
Mode: recommend-only at dispatch; maintainer authorised tracker writes mid-task, step 5 applied the same day
Worker: proto-wire-A

## Claim

The issue asserted that `DestinationPolicy.sni_host_mismatch_policy` remains in the proto with only `UNSPECIFIED` as a possible value, production always defaults it, and validation only checks enum membership — and asked for its removal (with the `SniHostMismatchPolicy` enum) per the Unreleased `proto/CHANGELOG.md` plan, preserving strict SNI hostname-mismatch handling, reserving the identifiers, and checking the fail-closed implications.

## Category

enhancement — dead-wire-surface cleanup with a documented-behavior preservation requirement, not a defect.

## State recommendation

wontfix (already implemented)
Confidence: high

## Verification

**confirmed** — the "unused/dormant" claim was true when filed (2026-11-06) and the requested removal was merged on 2026-11-27 in commit `fb9ecef` ("proto: remove dormant SNI-mismatch and redirect-policy wire fields"), then shipped in the `bindings/go v0.6.0` release (tag commit `8a4d3db`, 2026-11-30). The issue was never closed after the work landed.

Commands run at 47ee676 and results:

- `git log --format='%h %ci %s' -8 -- proto/straw/v1/straw.proto`: found `fb9ecef` (2026-11-27) and the v0.6.0 release commit `8a4d3db` (2026-11-30).
- `git show --stat fb9ecef`: 14 files — proto, both bindings, streaming fixture, and the server-side removal of the Egress validation that rejected non-`UNSPECIFIED` values plus its tests (`request_validation.go`, `request_wire_test.go`, executor tests).
- `grep -n -A30 'message DestinationPolicy' proto/straw/v1/straw.proto`: field 10 is gone; the message carries `reserved 10, 11, 12;` and `reserved "sni_host_mismatch_policy", "redirect_policy", "policy_version";`. The `SniHostMismatchPolicy` enum no longer exists in the proto.
- `git show fb9ecef -- server/internal/egress/request_validation.go`: the diff deletes both the "reject non-UNSPECIFIED redirect policy" check and the `SniHostMismatchPolicy_name` / `RedirectPolicy_name` enum-membership validation, leaving only `DestinationResolutionMode` membership checked.
- Repo-wide unrestricted grep for `sni_host_mismatch` and `SniHostMismatch` (excluding `.git/`, `wiki/`, and the two generated descriptor files): only hits are the proto `reserved` statement, `proto/CHANGELOG.md` (v0.6.0 removal record), `server/CHANGELOG.md` (0.4.0 record), plus compiled Python `__pycache__` blobs. No code anywhere reads or writes the field or enum.
- Strict-SNI preservation (the issue's hard requirement): `docs/architecture.md` at 47ee676 states "Target TLS always uses the original normalized destination hostname for SNI and certificate verification"; the dial paths set the TLS `ServerName` to the destination host unconditionally (`server/internal/egress/executor.go`, profiled HTTP/1 path). The behavior never consumed the policy field. `proto/CHANGELOG.md` v0.6.0 records zero-value behavior "strict SNI mismatch … kept".
- Fail-closed question (the issue's second check): resolved by the removal itself — the only value Control ever produced was `UNSPECIFIED` and no producer anywhere ever set another, so no peer can send a policy the field no longer describes; old encodings decode with removed bytes retained as unknown fields (COMPATIBILITY.md pre-1.0 rule), equivalent to the old `UNSPECIFIED` behavior. The deleted validation only checked enum membership, so nothing observable changed.
- `go build ./...` and `go test ./straw/v1/ -count=1` in `bindings/go`: both pass (ok, 0.774s).
- straw-apple coordination item: `straw-apple` is an external repository (Swift app, see README) not inspectable from this monorepo; the v0.6.0 tag it would track shipped. Flagged in the closing comment as a separate ticket against that repo if its generator still references the removed enum.

## Which kind of "unused"

**code-unused** at the time of filing, with a **wire-unused** tail worth naming: after removal, an old peer *could* still send field 10 bytes on the wire, and new peers decode them as unknown fields and ignore them — which is exactly the old `UNSPECIFIED` semantics, so the wire tail is benign. COMPATIBILITY.md permits this: pre-1.0, no backwards compatibility is promised, removed fields get reserved (done: numbers 10–12 and names), bindings regenerate in the same commit (done in `fb9ecef`), and the removal is recorded in `proto/CHANGELOG.md` under `bindings/go/v0.6.0` and `server/CHANGELOG.md` 0.4.0. This issue's proposed outcome is satisfied point for point, including the two "check before removing" questions.

## Redundancy check

Searched by domain concept: SNI/hostname verification policy. At 47ee676 the concept lives entirely in the dial path (ServerName = normalized destination host, cert verification against the same) and the architecture doc; there is no policy-shaped residue — no config key, no snapshot field, no SDK type, no fixture. The cleanup is complete; no second implementation exists.

## Prior-rejection check

`.out-of-scope/` does not exist in this repo as of 2026-12-04 (verified with `ls`; not created). Nothing to surface; none was needed — closure reason is already-implemented, not rejection.

## Reasoning

The issue was the earliest of the three (filed 2026-11-06) and its requested removal was the first to land (`fb9ecef`, 2026-11-27), shipping publicly with `bindings/go v0.6.0`. Everything the issue asked for — removal, reservation, strict-SNI preservation, fail-closed analysis, changelog records — is done and documented. The only forward-looking item (straw-apple generator/tag coordination) belongs to the release flow that already shipped and, if stale, is a separate repo's ticket.

## Risks and blockers

None for closing. The removal was a pre-1.0 wire change documented in the v0.6.0 changelog with the coordinated rollout (Control first, then Egress/CLI) that COMPATIBILITY.md prescribes; enforcement never depended on the field, so no security boundary moved. Cross-checked against `ready-for-agent` issues: #285 shares the destination-policy *domain* (server-side rule vocabulary in config) but touches a different layer — string constants under `server/internal/`, no proto change — and `fb9ecef` predates and does not conflict with it; #268 and #269 are unrelated. No double-booking risk.

## Draft agent brief

None — wontfix, nothing to build.

## Applied 2026-12-04

Label: needs-triage -> wontfix  (verified via GET: ['area/proto', 'kind/cleanup', 'wontfix'])
Comment posted: yes — triage comment documenting the removal in `fb9ecef` (2026-11-27) shipped in `bindings/go v0.6.0`, with the strict-SNI preservation evidence, the fail-closed analysis, and the straw-apple note. Starts with the mandated AI disclaimer.
Closed: yes — `fj issue close 274 -w "already implemented: ..."` at 2026-12-04T06:18:38Z (close reason auto-commented).
Verified label list after write: `['area/proto', 'kind/cleanup', 'wontfix']`, state `closed`, `closed_at: 2026-12-04T06:18:38Z`. Comment presence verified via REST comments endpoint (disclaimer line first).