# Triage #278 — Remove unused EXECUTOR_DELEGATED resolution mode value

Date: 2026-12-04
Repo state: straw-monorepo @ 47ee676
Mode: recommend-only at investigation time; state label and comment applied 2026-12-04 under the maintainer's lifted write authorization
Worker: proto-enum-B

## Claim

The issue (filed 2026-11-13) asserts that `DESTINATION_RESOLUTION_MODE_EXECUTOR_DELEGATED` (value 3) is never set by any code path, that "production and tests only use `DIRECT_LOCAL` and `UPSTREAM_PROXY_REMOTE`", and that the Go bindings pin test exists solely to pin the unused value's wire number. It proposes: remove the value, reserve value 3 and its name, delete the pin test, regenerate all bindings, and record the removal in `proto/CHANGELOG.md` and `COMPATIBILITY.md`.

## Category

`enhancement` (cleanup) — protocol surface removal with reservation.

## State recommendation

**ready-for-agent**
Confidence: high. The issue itself specifies the outcome precisely; the corrections below change the test-rework detail, not the shape of the work.

## Verification

**Confirmed**, with one correction to the issue's test claim.

Facts established at `47ee676`:

- Value 3 is live: `proto/straw/v1/straw.proto:99–106` declares the enum with `reserved "DESTINATION_RESOLUTION_PROVIDER_ADAPTER";` and `DESTINATION_RESOLUTION_MODE_EXECUTOR_DELEGATED = 3;`.
- No production code sets it. The symbol appears only in the proto definition, the generated Go/Python bindings, two egress validation tests, and the bindings pin test — zero non-generated, non-test references.
- **Correction:** "production and tests only use DIRECT_LOCAL and UPSTREAM_PROXY_REMOTE" is false for tests. `server/internal/egress/request_validation_test.go:151,164` uses the executor-delegated constant as the canonical known-but-refused fixture (expects `ERROR_CODE_DESTINATION_DENIED` plus the `unsupported_resolution_mode` fact). The pin test is real: `TestExecutorDelegatedDestinationResolutionKeepsWireNumber` at `bindings/go/straw/v1/contract_test.go:61–65`.
- Refusal today: `validateDestinationResolutionMode` (`request_validation.go:66–71`) rejects every mode outside direct-local and upstream-proxy-remote with `DESTINATION_DENIED` plus `unsupported_resolution_mode` (`executor.go:30`).
- Defined-value enforcement exists: `validateRequestStart` → `validServerDestinationPolicy` (`request_validation.go:89–117`) checks the generated `DestinationResolutionMode_name` map and returns `errInvalidWireRequest` for undefined values. This is COMPATIBILITY.md's "validation accepts only values in the generated enum definitions" in code. After removal, a peer sending wire 3 is refused at this check (invalid-wire-request), while wire 0 (`UNSPECIFIED`) still passes it and hits the allowlist refusal — so the known-but-unsupported branch stays reachable without the removed constant.
- History — introduced once, renamed twice, never implemented: `619a590` (2026-07-02, first canonical contract) introduced `DESTINATION_RESOLUTION_PROVIDER_ADAPTER = 3`; `cd17478` (2026-07-07) renamed it to `DESTINATION_RESOLUTION_EXECUTOR_DELEGATED` and reserved the old name; `2529d6a` (2026-11-01, Buf enum-lint fix) added the `_MODE_` prefix, producing the current name.
- Domain vocabulary: `GLOSSARY.md` "Resolution mode" defines exactly two modes (direct-local; trusted upstream-proxy remote). Executor-delegated is not part of the domain language.
- Conformance fixtures reference only the two supported modes (`proto/conformance/fixtures/v1/streaming.json:129,146`).

Commands run and results:

| Command | Result at `47ee676` |
| --- | --- |
| `grep -rn "EXECUTOR_DELEGATED" proto/ server/ bindings/ sdks/ docs/ GLOSSARY.md` | proto definition; generated bindings; `request_validation_test.go:151,164`; `contract_test.go:61–65`; zero production references |
| `git log --oneline --all -S "DESTINATION_RESOLUTION" -- proto/straw/v1/straw.proto` | `619a590`, `cd17478`; plus `2529d6a` for the `_MODE_` prefix rename |
| `git show cd17478 -- proto/straw/v1/straw.proto` | rename with `reserved "DESTINATION_RESOLUTION_PROVIDER_ADAPTER";` added |
| `sed -n '61,65p' bindings/go/straw/v1/contract_test.go` | pin test asserts `.Number() == 3` |
| `sed -n '66,71p;89,117p' server/internal/egress/request_validation.go` | allowlist refusal plus `_name`-map enforcement |
| `grep -n -A4 "Resolution mode" GLOSSARY.md` | two modes defined |
| `grep -rn "resolution_mode" proto/conformance/fixtures/` | only DIRECT_LOCAL and UPSTREAM_PROXY_REMOTE |

## Reserve vs delete

**Remove the value AND reserve number 3 plus its name.** Deletion without reservation would let a future value take tag 3 — a number that has appeared on the wire since the first canonical contract. COMPATIBILITY.md's supported-wire-contract section requires "reservations for removals", notes proto3 enums are open on the wire, and states that validation accepts only values in the generated enum definitions. The enum already carries one reserved legacy name (provider-adapter), so the pattern has in-repo precedent. The reservation is a schema-level guarantee: buf does not enforce reservations, so the acceptance criteria pin it textually.

## Redundancy check

Not implemented, not reserved: value 3 is still declared at `47ee676`; no `reserved 3;` exists in the enum; no removal entry in `proto/CHANGELOG.md`. Searched `proto/`, `server/`, `bindings/`, `sdks/`, `docs/`, `GLOSSARY.md`, `wiki/`, and both CHANGELOGs.

## Prior-rejection check

At investigation time `.out-of-scope/` did not exist; it now holds one file, `unused-public-sdk-api.md` (created 2026-12-04 during this pass for #281's class of request), governing removal of exported public SDK API. It does not resemble this request. The near-miss principle ("documented = published commitment") does not apply: value 3 is documented nowhere as a capability — not in `GLOSSARY.md`, not in `docs/`, not in any CHANGELOG as behavior — it is an undeclared-intent tag that has been renamed twice without ever being implemented.

## Reasoning

The issue proposes exactly the right outcome (remove, reserve, delete the pin test, regenerate, changelog), the blast radius is small and fully mapped, and every acceptance criterion is mechanically checkable. The one inaccuracy in the issue (tests "only use" the two supported modes) changes what the implementing agent must rework, so the brief corrects it rather than repeating it. This is agent-delegable work.

## Risks and blockers

- **Wire behavior change for peers sending 3:** the refusal path moves from destination-denied (`unsupported_resolution_mode`) to invalid-wire-request, because 3 becomes an undefined enum value and `validServerDestinationPolicy` rejects it first. Both refuse; the change is accepted pre-1.0 policy but must be changelogs'd — the brief carries it into the acceptance criteria.
- **Test rework is mandatory:** the issue's framing would have missed that the egress validation suite uses the constant as its refusal fixture.
- **Generated files:** `make generate` in the same commit; never hand-edit `*.pb.go` / `*_pb2.py` / `*_pb2.pyi`.
- **Release sequencing:** bindings → SDKs → server per the root README; the change lands under Unreleased until the next bindings tag.
- No dependency edges (`fj issue depend list 278` → none). No overlap with #285/#268/#269 (server-internal) or the sibling proto issues #274–#276 (wire fields, different mechanism).

## Draft agent brief

Posted on the issue as a comment (disclaimer first), structured per AGENT-BRIEF.md:

> *This was generated by AI during triage.*
>
> ## Agent Brief
>
> **Category:** enhancement
> **Summary:** Remove the unused `DESTINATION_RESOLUTION_MODE_EXECUTOR_DELEGATED` value (3) from the `DestinationResolutionMode` enum and reserve its number and name so the tag can never be reused.
>
> **Current behavior:**
> The `straw.v1` protocol declares `DestinationResolutionMode` with four values: unspecified (0), direct-local (1), upstream-proxy-remote (2), and executor-delegated (3). No production code path ever sets value 3. The egress executor refuses every resolution mode that is not direct-local or upstream-proxy-remote with a destination-denied error and an `unsupported_resolution_mode` fact, so value 3 is a known-but-refused value on the wire. The Go bindings carry a contract test whose only job is to pin the wire number of value 3. The domain glossary defines resolution mode as exactly two modes; executor-delegated is not part of the vocabulary. The value has been renamed twice since the first protocol contract and was never implemented under any name.
>
> **Desired behavior:**
> Value 3 is removed from the enum and permanently reserved: the enum must carry `reserved 3;` and `reserved "DESTINATION_RESOLUTION_MODE_EXECUTOR_DELEGATED";` next to the existing reserved provider-adapter name. Deletion without reservation is not acceptable: a future value could then take tag 3, silently reusing a number that has appeared on the wire, which COMPATIBILITY.md forbids through its reservations-for-removals rule. After the change, a peer that sends resolution mode 3 on the wire is still refused; the refusal path changes from destination-denied (`unsupported_resolution_mode`) to invalid-wire-request, because 3 is no longer a known enum value. Both refuse, and this is an accepted pre-1.0 wire change. The known-but-unsupported refusal branch stays reachable through the unspecified value (0), so validation coverage survives without the removed constant.
>
> **Key interfaces:**
> - `DestinationResolutionMode` enum: remove `DESTINATION_RESOLUTION_MODE_EXECUTOR_DELEGATED = 3;` and add `reserved 3;` plus `reserved "DESTINATION_RESOLUTION_MODE_EXECUTOR_DELEGATED";`. Keep the existing reserved provider-adapter name. Do not renumber the remaining values.
> - Egress request validation tests: the suite currently uses the executor-delegated constant as the fixture for a known enum value that must be refused. Rework those cases so the unsupported-mode refusal branch is still exercised; the unspecified value covers it. Production validator logic is unchanged: it already refuses every mode outside direct-local and upstream-proxy-remote.
> - Bindings contract test: delete the wire-number pin test for the removed value. Keep the sibling unknown-enum-value preservation test.
> - Generated Go and Python bindings: regenerate from the descriptor and commit them in the same commit as the proto change. Never hand-edit generated files.
> - `proto/CHANGELOG.md` and `COMPATIBILITY.md`: record the removal, the reservation, the refusal-path change for wire value 3, and that this is a pre-1.0 source-breaking wire change for workers built against `bindings/go v0.6.0`.
>
> **Acceptance criteria:**
> - [ ] The `DestinationResolutionMode` enum no longer defines `DESTINATION_RESOLUTION_MODE_EXECUTOR_DELEGATED`; the enum carries `reserved 3;` and `reserved "DESTINATION_RESOLUTION_MODE_EXECUTOR_DELEGATED";`; buf lint passes.
> - [ ] No symbol matching `*EXECUTOR_DELEGATED*` remains in the proto, the regenerated Go or Python bindings, the server, the SDKs, the docs, or the conformance fixtures.
> - [ ] The egress validation test suite still covers the branch where a known resolution mode outside direct-local and upstream-proxy-remote is refused, and all egress tests pass.
> - [ ] The Go bindings wire-number pin test for the removed value is gone and the unknown-enum preservation test still passes.
> - [ ] `make generate` leaves no diff against the committed bindings and `make check` passes.
> - [ ] `proto/CHANGELOG.md` and `COMPATIBILITY.md` document the removal, the reserved number and name, the refusal-path change for wire value 3, and the pre-1.0 source-breaking note.
> - [ ] A peer sending resolution mode 3 on the wire is still refused (the error path may move from destination-denied to invalid-wire-request; pin whichever the implementation produces).
>
> **Out of scope:**
> - Implementing any delegated-resolution behavior or adding a replacement value.
> - Changing validation semantics for direct-local or upstream-proxy-remote.
> - Touching any other enum, message, or reservation site.
> - Renumbering, renaming, or reordering the remaining resolution modes.
> - Adding new reservation-pin tests beyond deleting the removed value pin test; buf does not enforce reservations, so the reservation is a schema-level guarantee.
> - Conformance fixture changes beyond what regeneration requires (fixtures only reference direct-local and upstream-proxy-remote).

## Applied 2026-12-04

- Label: `needs-triage` → `ready-for-agent` (via `fj issue edit 278 labels --rm needs-triage --add ready-for-agent`)
- Comment posted: yes — full agent brief (summary; current/desired behavior; key interfaces; seven acceptance criteria including the COMPATIBILITY.md documentation and the wire-3 refusal pin; explicit out-of-scope list)
- Closed: no — ready-for-agent issues stay open
- Verified via `GET /api/v1/repos/straw/straw-monorepo/issues/278`: state `open`, labels `['area/proto', 'kind/cleanup', 'ready-for-agent']` — no `needs-triage` remnant