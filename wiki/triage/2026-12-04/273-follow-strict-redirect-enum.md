# Triage #273 — Reserve unsupported FOLLOW_STRICT redirect enum value

Date: 2026-12-04
Repo state: straw-monorepo @ 47ee676
Mode: recommend-only at investigation time; state label, comment, and close applied 2026-12-04 under the maintainer's lifted write authorization
Worker: proto-enum-B

## Claim

The issue (filed 2026-11-06) asserts that `REDIRECT_POLICY_FOLLOW_STRICT` is declared in `proto/straw/v1/straw.proto`, while request validation rejects every nonzero value and the egress executor always returns `http.ErrUseLastResponse` — so a generated client can select a policy the server does not implement. It asks to keep `DestinationPolicy.redirect_policy` and the current no-follow behavior, confirm whether strict-follow is still intended, and — if unsupported by design — reserve enum value 1 and its name, regenerate bindings, and update the changelogs.

## Category

`enhancement` (cleanup) — protocol surface reduction.

## State recommendation

**wontfix — already implemented**
Confidence: high.

## Verification

**Premise was true at filing, false at `47ee676`.** The cleanup landed on 2026-11-27, three weeks into the issue's life, in a stricter form than requested.

Facts established at `47ee676`:

- `REDIRECT_POLICY_FOLLOW_STRICT` no longer exists anywhere in the repository. The entire `RedirectPolicy` enum was removed, not just the FOLLOW_STRICT value.
- `DestinationPolicy.redirect_policy` (field 11) was removed together with `sni_host_mismatch_policy` (field 10); the `RedirectPolicy` and `SniHostMismatchPolicy` enum types were removed with them.
- The removal shipped in `fb9ecef` ("proto: remove dormant SNI-mismatch and redirect-policy wire fields", 2026-11-27) and is recorded in `proto/CHANGELOG.md` under `bindings/go/v0.6.0` and in `server/CHANGELOG.md`.
- The no-follow behavior the issue asked to preserve is intact and documented: `docs/architecture.md` states Straw does not follow HTTP redirects and returns the 3xx to the caller.

Commands run and results:

| Command | Result at `47ee676` |
| --- | --- |
| `grep -rn "FOLLOW_STRICT" proto/ server/ bindings/ sdks/ docs/ wiki/ GLOSSARY.md COMPATIBILITY.md` | one hit only: the triage pass summary's queue table (the issue title itself); zero in code, proto, docs, or changelogs |
| `git log --oneline --all -S "FOLLOW_STRICT" -- proto/` | `619a590` (introduced in the first canonical contract), `fb9ecef` (removed) |
| `git show 2529d6a -- proto/straw/v1/straw.proto` | the only intermediate enum-lint commit renamed the *zero* value (`NO_FOLLOW` → `UNSPECIFIED`); `REDIRECT_POLICY_FOLLOW_STRICT` carried this exact name from birth to removal |
| `git show fb9ecef -- proto/straw/v1/straw.proto` | removes both enums and fields 10/11; adds `reserved 10, 11;` and `reserved "sni_host_mismatch_policy", "redirect_policy";` |
| `grep -n "reserved" proto/straw/v1/straw.proto` | current reservation at lines 313–314: `reserved 10, 11, 12;` / `reserved "sni_host_mismatch_policy", "redirect_policy", "policy_version";` — field 12 (`policy_version`) was removed and reserved three days later in the dead-field cycle (`d9eeee5`, verified by its diff extending the reservation line) |
| `grep -rn "redirect_policy\|RedirectPolicy" docs/ server/CHANGELOG.md` | only `server/CHANGELOG.md:17`, the removal entry; no public doc references the field |

## Reserve vs delete

Moot — the shipped change is stronger than the request. The issue asked to *keep* the `redirect_policy` field and reserve only enum value 1 and its name. `fb9ecef` removed the whole field (and the sibling SNI field), both enums, and reserved the field numbers and names, so neither `redirect_policy` nor any redirect-policy value can return through those tags. The stricter outcome was a deliberate maintainer decision, changelogs'd in both `proto/CHANGELOG.md` and `server/CHANGELOG.md`; `wiki/maps/protocol-map.md` records it as resolving the 2026-11-27 review's "dormant protocol surface" defect.

## Redundancy check

Already implemented — this is the redundancy-check result, not a separate finding. Searched `proto/`, `server/`, `bindings/`, `sdks/`, `docs/`, `wiki/`, `GLOSSARY.md`, `COMPATIBILITY.md`, and both CHANGELOGs. The requested end state (the policy unselectable, the tag reserved) exists at `47ee676`.

## Prior-rejection check

At investigation time `.out-of-scope/` did not exist. It was created later on 2026-12-04 during this triage pass (for #281's class of request); its single file `unused-public-sdk-api.md` governs removing exported public SDK API and does not resemble this request. Nothing to surface. Per the skill, an already-implemented wontfix does not write to `.out-of-scope/` — that KB is for *rejected* requests, not built ones.

## Reasoning

The issue's premise is stale: the thing it asks to reserve was removed and reserved three weeks into the issue's life, by the reporter's own hand. Closing as already-implemented wontfix and pointing at where the outcome lives is the skill's prescribed shape. No further action, no agent brief.

## Risks and blockers

None. One historical note for the record: the issue instructed "keep `DestinationPolicy.redirect_policy` and its current no-follow behavior"; the maintainer's own later commit removed the field entirely. If the field's return were ever wanted, that would be a new feature request against the reservation, not a reopening of this cleanup.

## Draft agent brief

Not applicable — issue closed as wontfix (already implemented).

## Applied 2026-12-04

- Label: `needs-triage` → `wontfix` (via `fj issue edit 273 labels --rm needs-triage --add wontfix`)
- Comment posted: yes — wontfix note with the evidence above (disclaimer first; points at `fb9ecef`, the proto reservation, and both changelogs)
- Closed: yes — `fj issue close 273` with reason: already implemented; the enum and field were removed and reserved in `fb9ecef` (2026-11-27), released in bindings/go v0.6.0; `grep` for FOLLOW_STRICT returns zero matches at 47ee676
- Verified via `GET /api/v1/repos/straw/straw-monorepo/issues/273`: state `closed`, labels `['area/proto', 'kind/cleanup', 'wontfix']` — no `needs-triage` remnant