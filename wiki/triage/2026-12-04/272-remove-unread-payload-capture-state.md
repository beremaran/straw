# Triage #272 — [Cleanup]: Remove unread internal payload-capture state

Date: 2026-12-04
Repo state: straw-monorepo @ 47ee676
Mode: recommend-only for steps 1–3; the maintainer authorised tracker writes mid-pass, so step 5 was applied.
Worker: server-D

## Claim

The issue asserts that an internal `CaptureDecision` field on the validated request is set but never read by
production code, and asks for it and its defaulting assignments to be removed while the protocol's
`PayloadCaptureDecision` enum and `RequestStart.payload_capture_decision` wire slot stay untouched.

## Category

enhancement — nothing is broken; this is removal of dead surface, an improvement to the codebase. The issue already
carries the repo's own `kind/cleanup` label, which is how this repo expresses the category, so no separate
`bug`/`enhancement` label was invented.

## State recommendation

ready-for-agent
Confidence: high

## Verification

**confirmed.**

Code path traced at `47ee676`. The field is declared on `ValidatedRequest` in `server/internal/control/request.go`.
It is written at exactly three construction sites, all to the same hardcoded value `"none"`:

| Site | File | How |
| --- | --- | --- |
| REST validation | `server/internal/control/request.go` | literal `"none"` |
| HTTP-proxy validation | `server/internal/control/proxy_handler.go` | via `defaultPayloadCaptureDecision` |
| CONNECT validation | `server/internal/control/proxy_handler.go` | via `defaultPayloadCaptureDecision` |

The constant `defaultPayloadCaptureDecision = "none"` lives in `server/internal/control/dispatch.go`.

Searches run, and what they returned:

- `grep -rn "CaptureDecision"` across the whole repo (all file types, excluding `wiki/`): five hits, all of them the
  declaration, the three writes, and the constant. No reader anywhere, in production code or in tests.
- `grep -rni "capture"` across `server/internal/` and `server/cmd/`: no other payload-capture concept. The other
  hits are unrelated — a TLS ClientHello observer in egress test support, a profile-catalogue comment, and comments
  using "captured" as an ordinary verb about policy capture.
- Serialization: `ValidatedRequest` and the `DispatchInput` wrapper that carries it are never JSON- or
  protojson-marshalled, never persisted to the config store or JetStream KV, and never sent on the wire. The
  `json.Marshal` call sites in `internal/control` marshal snapshots, worker records, config records, envelopes, and
  the REST response — none of them this type.
- The only reflective reader found is the fuzz target `FuzzValidateRequest` in `request_test.go`, which calls
  `ValidateRequest` twice on the same input and compares the two results with `reflect.DeepEqual`. That is a
  self-consistency check; it does not depend on the field's value and keeps passing after removal.
- Fixtures: `proto/conformance/fixtures` and the generated bindings carry no `payload_capture_decision`. The only
  proto reference is the `reserved` line in `RequestStart`, which reserves both field number 10 and the name.
- Baseline: `go build ./...` exits 0 and `go test ./internal/control/ -count=1` passes (6.4s) at `47ee676`.

Two corrections to the issue body, both recorded in the posted comment:

1. The issue names `request.go` and `dispatch.go` as the write sites. `dispatch.go` holds only the constant; the two
   proxy-handler writes are not named in the issue. An agent that stopped at the two named files would leave the
   field in place.
2. The instruction to keep `PayloadCaptureDecision` and `RequestStart.payload_capture_decision` "in the proto and
   generated bindings unchanged" is stale. As of `47ee676` both are already deleted and reserved — see the commit
   evidence below. There is nothing to preserve.

## Dead code or unwired feature?

**Dead code**, specifically the last un-swept remnant of a removal that was already completed top-down. The evidence
chain, all dated:

- `81fbf76`-era protocol work (issue #71, "Replace string proto fields with enums", closed) typed
  `payload_capture_decision` as an enum. The issue body's reference to #71 is accurate history.
- `d9eeee5`, 2026-11-30, "proto: remove dead wire fields and PayloadCaptureDecision": the single-value enum and the
  `RequestStart` wire field were deleted, with number 10 and the name reserved. `proto/CHANGELOG.md` (Unreleased)
  records this among eleven removed wire fields.
- `server/CHANGELOG.md` 0.4.0 (2026-12-03) records removing "the single-value payload-capture decision" from Control's
  outbound messages and Egress frames.
- `GLOSSARY.md` (read 2026-12-04) lists `_Avoid_: archive, capture` under **Receipt**. The project deliberately moved
  its vocabulary away from "capture"; this field is a leftover of the avoided word.
- The REST surface *actively rejects* the concept: `TestValidateRequestRejectsUnsupportedLegacyHints` in
  `request_test.go` sends `{"capture_hint":"all"}` and asserts unknown-field rejection. `RequestEnvelope` has no
  capture member. A feature that is coming would not have its own request member pinned as rejected.

There is no configuration key, no CLI flag, no metric, no doc, and no roadmap item for payload capture anywhere in
the repo. This is not a half-finished feature; it is a completed removal with one struct field missed.

Worth recording for the next pass: the glossary checker only inspects **multi-word** avoid terms
(`scripts/check-glossary-vocab.py` says so in its own docstring), so the single-word avoid "capture" is structurally
invisible to it. `make glossary-check` was green at `47ee676` with this field present.

## Redundancy check

Not already done. The field, its three writes, and the constant are all still present at `47ee676` — confirmed by the
repo-wide grep above, run on 2026-12-04. Searched by domain concept ("payload capture", "capture decision",
`capture`, the wire field name) rather than by the issue's wording, and found no existing removal.

## Prior-rejection check

**No prior rejection applies.** Two-stage answer, because the state changed during this pass.

When this worker first checked, `.out-of-scope/` did not exist. A sibling worker created it later the same day
(2026-12-04 14:17) with one entry, `unused-public-sdk-api.md`: the project does not remove exported, documented
public SDK API on the grounds that nothing in the monorepo calls it. That is the rejection behind #280 being turned
down, and it is the reason this section is worth re-reading rather than answering once.

Re-checked against that entry: **it does not bite #272.** The entry's rule is about *exported, documented public SDK
API*. The field at issue is a field on a type in `server/internal/control`, which sits under Go's `internal/` rule —
no module outside `server/` can import it, released tag or not. Only `server/cmd/control` imports it, in-repo. It is
not in `sdks/go`, `sdks/python`, `bindings/`, or any public API doc, so the "is it reachable another way" and "is it
documented" tests the entry lays down both come back empty.

The entry's own escape hatch is the one that settles it: a symbol internal to the repository is free to delete. The
same distinction the sibling worker used to action #281 rather than reject it. This is that case — internal, not
published.

## Reasoning

The claim survives a full read of the code path: three writes, zero readers, no serialization that could read it
indirectly. The stronger finding is that this is not ambiguous cleanup — the project has already decided payload
capture is out, three times over (proto deletion with reservations, two changelogs, a glossary avoid-list, and a test
that pins the REST rejection of `capture_hint`). The remaining field is pure residue.

The only judgment the agent needs is scope discipline: remove the field, the three writes, and the constant that fed
them, and touch nothing in `proto/`. The issue body's stale "keep the proto unchanged" instruction is the main trap,
so it is corrected in the posted comment rather than left for the agent to discover.

## Risks and blockers

- **Packages touched:** `server/internal/control` only. One Go package, three files.
- **Project boundary:** none crossed. No `proto/`, `bindings/`, `sdks/`, or `docs/` change, so no `make generate`, no
  binding regeneration, and no compatibility-matrix impact. This satisfies the root `AGENTS.md` rule that a change
  stays inside one project.
- **Lint trap:** `.golangci.yml` enables the `unused` analyzer. Leaving `defaultPayloadCaptureDecision` behind after
  removing its readers is a lint failure, not a harmless leftover, so the constant must go in the same change. The
  brief states this.
- **Test fallout:** none expected. The fuzz target's reflective comparison is value-independent. Baseline
  `go test ./internal/control/ -count=1` is green.
- **On-disk or operational state:** none. This is an in-memory struct field on a per-request value.
- **Blockers:** none.
- **Overlap with the other `ready-for-agent` cleanup tickets:** #269 moves `StaticPoolPolicyProvider` into test-only
  code in the *same* `control` package, but different symbols and different files — no shared identifier, so not
  blocking. #285 (destination-rule vocabulary in `config` + `control/destination_policy.go`) and #268
  (`profilecatalog` alias) do not overlap at all. If #269 and #272 are picked up concurrently, the only coordination
  needed is commit order within the same package, since this repo pushes directly to `main`.

## Draft agent brief

Applied as a comment on #272 on 2026-12-04. Reproduced here as the audit trail; the tracker comment is the contract.

> *This was generated by AI during triage.*
>
> **Category:** enhancement (cleanup)
> **Summary:** Remove the unread internal payload-capture field from the validated-request representation and the
> constant that supplied its default.
>
> **Current behavior:**
> The internal validated-request type carries a string field recording a payload-capture decision. Every construction
> site sets it to the same hardcoded value `"none"`, supplied either as a literal or through a package-level constant.
> No production code, no test, and no serialization path ever reads the field: the type is never marshalled, never
> persisted, and never sent on the wire. The only reflective reader is the request-validation fuzz target, which
> compares two independently validated copies of the same input for self-consistency; it does not depend on the
> field's value.
>
> The field is the last un-swept remnant of a payload-capture feature the project already removed. The protocol's
> single-value capture-decision enum and its `RequestStart` wire field were deleted and their number and name
> reserved; the server changelog records the removal; the shared glossary lists "capture" as a term to avoid for
> receipts; and the REST surface actively rejects a `capture_hint` request member, pinned by a test that asserts
> unknown-field rejection.
>
> **Desired behavior:**
> The validated-request type has no payload-capture field. All construction sites — the REST validation path and both
> proxy validation paths — build the type without it. The package-level constant that supplied the default is removed
> with it. Nothing else changes: no wire message, no REST member, no configuration key, no metric, no CLI output, and
> no protocol or generated binding is touched.
>
> **Key interfaces:**
> - The internal validated-request type produced by request validation and consumed by dispatch: lose one string
>   field. No other field changes.
> - The package-level default constant for the payload-capture decision: removed. With the `unused` analyzer enabled,
>   leaving the constant behind after removing its readers is a lint failure, not a harmless leftover.
> - The request-validation fuzz target: unchanged. It compares whole structs reflectively and keeps passing.
>
> **Acceptance criteria:**
> - [ ] A repository-wide search for the field name and the default constant name returns no matches in any file.
> - [ ] `go build ./...` and `go test ./internal/control/ -count=1` pass from the server project.
> - [ ] `golangci-lint run` from the server project reports no unused-symbol finding for the removed constant.
> - [ ] `make check` passes from the repository root.
> - [ ] The request-validation fuzz target still passes, including under the server fuzz-smoke target.
> - [ ] No file under the protocol project or either generated-bindings project is modified; the bindings-drift check
>       reports a clean tree.
> - [ ] The existing test that asserts the REST surface rejects a `capture_hint` member still passes unchanged.
>
> **Out of scope:**
> - The protocol schema, generated bindings, conformance fixtures, and their changelogs. The capture-decision wire
>   field and enum are already deleted and reserved; do not re-add, re-reserve, or restore anything there.
> - The receipt feature. Receipts are a different concept and the glossary explicitly separates them from "capture"
>   vocabulary.
> - Any reintroduction of a payload-capture or body-capture capability, and any new REST member for one.
> - Renaming or reworking neighbouring validated-request fields.
> - A changelog entry or documentation change: no user-visible behaviour changes.

## Applied 2026-12-04

Label: needs-triage -> ready-for-agent  (via `fj issue edit 272 labels --rm needs-triage --add ready-for-agent`, exit 0)
Comment posted: yes — disclaimer first, then two corrections to the issue body (write-site count; the stale
"keep the proto unchanged" instruction), the reader analysis, the dead-code evidence chain, blast radius, overlap
note, and the full agent brief.
Closed: no — `ready-for-agent` leaves the issue open.
Verified label list after write: `GET /api/v1/repos/straw/straw-monorepo/issues/272` returned
`state: open | labels: ['area/server', 'kind/cleanup', 'ready-for-agent']`. `needs-triage` is gone, the new state
label is present, and both pre-existing labels were preserved. Cross-checked with
`fj issue search -l ready-for-agent -s open --all`, which lists #272.
