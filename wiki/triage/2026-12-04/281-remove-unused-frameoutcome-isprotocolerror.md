# Triage #281 — Remove unused FrameOutcome.IsProtocolError helper

Date: 2026-12-04
Repo state: straw-monorepo @ 47ee676
Mode: recommend-only for steps 1–3; outcome applied 2026-12-04 under maintainer authorisation (tracker writes permitted, no source edits)
Worker: sdk-go-C

## Claim

`FrameOutcome.IsProtocolError` (`sdks/go/egress/stream.go:29`) is defined but never called anywhere in the checkout, including tests and examples; the issue asks to remove the method while keeping the `FrameOutcome` constants and stream-validator behaviour unchanged.

## Category

enhancement — a cleanup request, i.e. an improvement to existing code rather than a defect. The tracker's own brief convention records this as `kind/cleanup` / `Category: cleanup`; the canonical role per the triage skill is `enhancement`.

## State recommendation

ready-for-agent
Confidence: high

## Verification

**confirmed** — the claim holds, and the compatibility question resolves in favour of deletion.

Commands run at `47ee676`, all read-only:

| Command | Result |
| --- | --- |
| `grep -rn "IsProtocolError" .` (excluding `.git`) | 3 hits: the declaration + doc comment in `sdks/go/egress/stream.go`; one row in `wiki/maps/sdks-map.md`; one row in `wiki/triage/2026-12-04.md`. **Zero Go callers.** |
| `git tag -l \| grep sdks/go` | exactly one tag: `sdks/go/v0.5.0` |
| `git grep IsProtocolError sdks/go/v0.5.0` | **absent** |
| `git show sdks/go/v0.5.0:sdks/go/egress/stream.go` | at the tag the type is an **unexported** `frameOutcome` with 8 unexported constants (including a since-removed attempt-mismatch value) and no such method |
| `git merge-base --is-ancestor 8bafdfa sdks/go/v0.5.0` | **NO** — the commit that added the method ("refactor(server): use shared egress helpers") postdates the released tag |
| `grep -rn "FrameOutcome\|FrameSequenceGap\|…" --include=*.go` excluding tests and the definition | one hit: `server/internal/control/response_stream.go:393` |
| `go test -count=1 ./...` in `sdks/go` | green (both packages `ok`) — baseline before any change |

The server-side hit is the interesting one. `acceptedResponseFrame` classifies outcomes as: duplicate or after-terminal → soft non-error; anything `!= FrameAccepted` → `ProtocolError`; else accepted. That is the **complement** of `IsProtocolError`'s enumerated set, and it is the better shape — exhaustive over the enum, so a future outcome value is automatically a protocol error. `IsProtocolError` enumerates four values, so a value added later would be silently reported as "not an error". The helper is unused *and* a latent trap, which strengthens rather than weakens the deletion case.

## Public-API exposure

Exported method on exported type `FrameOutcome`, in package `egress` of module `git.kwilabs.net/straw/straw-monorepo/sdks/go` — a published package.

**But it has never shipped.** The only released Go SDK tag is `sdks/go/v0.5.0`, and the method is absent from it; at that tag the outcome type was still unexported. The introducing commit is not an ancestor of the tag. So **deletion is not a breaking change for any released SDK version** — it removes main-only surface that no external consumer could have compiled against.

Not listed in `sdks/go/API.md`, not in `sdks/go/CHANGELOG.md`, and not in `COMPATIBILITY.md`'s "SDK shared surface" list (which lists `FrameOutcome` and three of its constants as server-consumed, but not this method). So there is no documented commitment to retract.

Per `COMPATIBILITY.md`, the published `sdks/go` tag is the only contract external workers pin, and pre-1.0 minor releases may change incompatibly when the release notes identify the change. The standing directive is not to chase backwards-compatibility. A changelog entry recording a source-breaking pre-1.0 removal is the established pattern here — the Unreleased section already carries one for removed unused surface.

Classification: **safe delete**, not a docs/enhancement question. It is unused, undocumented, unreleased, and duplicated by a better-shaped complement.

## Redundancy check

Searched by domain concept, not the issue's wording: "is this frame outcome a protocol violation".

- `grep -rn "IsProtocolError"` — declaration only.
- `grep -rn "FrameOutcome|FrameSequenceGap|FrameOffsetMismatch|FrameCreditExhausted|FrameInvalid" --include=*.go` excluding tests and the definition — one non-test consumer, the server's response-stream classifier.

The cleanup is **not already done** — the method is still present at `47ee676`. But the *rule it encodes* is already implemented elsewhere in better form, as the complement in `acceptedResponseFrame`. That is a reason to delete rather than to adopt: the server's version is exhaustive, the helper's is an allowlist. No duplicate-symbol `wontfix`.

## Prior-rejection check

`.out-of-scope/` **did not exist** in this repo as of 2026-12-04 (confirmed: `ls .out-of-scope` → "No such file or directory"). Nothing to match against.

It was created during this triage pass for issue #280's rejection, at `.out-of-scope/unused-public-sdk-api.md`. That file records the opposite decision and cross-references #281 as the counter-example that was actioned, so the two do not read as contradictory.

## Reasoning

The claim is literally true and the symbol is genuinely dead, but the decisive fact is not that it is unused — it is that it never shipped. Because the only released Go SDK tag predates it, deletion carries no compatibility cost for external consumers, which removes the usual reason to hesitate on a public-SDK cleanup. The server already derives the same rule as an exhaustive complement, so nothing is lost by removing the enumeration, and the enumeration's allowlist shape was a latent trap for future enum values. There is no documentation to retract and no test that exists solely to pin it, so the change is a pure deletion plus a changelog line.

## Risks and blockers

- **External consumers on `main`:** an external worker building against unpinned `main` (which the server itself does, via `go.work`) would break at compile time. `COMPATIBILITY.md` says local rewrites, replace directives, and unpublished commits are not supported, so this is out of policy; flagged rather than assumed away.
- **Test fallout:** none expected — no test references the method. The brief requires the stream-validator tests to pass *unmodified*, so an agent cannot paper over a behaviour change by editing tests.
- **Stale reference:** `wiki/maps/sdks-map.md` lists the method in its surface table. That document is a dated survey pinned at `ae0032a` (2026-11-28), i.e. a historical snapshot, so the brief puts it out of scope rather than asking for an edit.
- **No release blocker.** No pin or tag change is required; this lands on `main` and rides the next Go SDK release.

## Draft agent brief

Full brief posted to the tracker as a comment on 2026-12-04 (see "Applied" below). Summary of what it commits to:

- Remove the method and its doc comment; leave `FrameOutcome`, its seven values, `StreamValidator`, and its options untouched.
- Leave the server's outcome classification alone — it already expresses the rule as a complement and must not be rewritten to call anything new.
- Record the removal in the SDK changelog's Unreleased section as source-breaking pre-1.0 with no migration path.
- Acceptance: repo-wide search for `IsProtocolError` matches no Go code; the seven values are unchanged; stream-validator tests pass unmodified; `make -C sdks/go check` and `make check-libraries` green; changelog entry present; confirm rather than assume that `COMPATIBILITY.md`'s shared-surface list needs no edit.
- Out of scope: renaming or re-shaping `FrameOutcome`; any validation behaviour change; refactoring the server classifier; editing dated historical wiki entries; any other unused-symbol cleanup.
- The brief states the compatibility decision explicitly, so the implementing agent does not have to infer whether this breaks a released version.

## Applied 2026-12-04

Label: needs-triage -> ready-for-agent  (verified via GET: `['area/sdk-go', 'kind/cleanup', 'ready-for-agent']`)
Comment posted: yes — agent brief with an explicit "this is not a breaking change for any released SDK version" compatibility decision, plus the evidence commands and the server-complement finding.
Closed: no
Verified label list after write: `#281 | open | ['area/sdk-go', 'kind/cleanup', 'ready-for-agent']` — `needs-triage` confirmed absent, no other label disturbed.

Mechanics: `fj issue edit 281 labels --rm needs-triage --add ready-for-agent` was used first and verified correct on this single target before the remaining two were batched. Comment posted via `fj issue comment 281 --body-file`, confirmed by reading the comments back.