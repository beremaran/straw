# Triage #286 — [Cleanup]: Rename RuntimeSnapshot identifiers to runtime config vocabulary

Date: 2026-12-04
Repo state: straw-monorepo @ 47ee676
Mode: recommend-only at investigation time; state label and comment applied 2026-12-04 under the maintainer's lifted write authorization
Worker: naming-F

## Claim

The issue asserts that the Go identifiers `RuntimeSnapshotSubject`, `RuntimeSnapshotAckSubject` and `prepareRuntimeSnapshot` (plus the Go SDK's unexported copies) name the worker-lifecycle distribution with `GLOSSARY.md`'s avoided term "runtime snapshot", and asks for a rename to runtime-config vocabulary with every wire value unchanged.

## Category

`enhancement` (cleanup) — naming debt against the authoritative vocabulary. No broken behavior, no wire impact.

## State recommendation

**ready-for-agent**
Confidence: high

## Verification

**confirmed**, with one correction to the issue's proposed outcome that materially changes 13 of the 31 sites.

### The glossary is unambiguous here — unlike #287

At `47ee676`, "runtime snapshot" is on the avoid list in **two separate entries**:

- **Snapshot**: "The immutable, versioned policy for a deployment…" — `_Avoid_: config, **runtime snapshot**`
- **Runtime config**: "Per-worker lifecycle settings — enabled and draining — that Control publishes to workers and workers acknowledge." — `_Avoid_: **runtime snapshot** (that is the **snapshot**), policy`

The **Runtime config** definition matches the payload exactly (`worker_id`, `enabled`, `draining`), so the concept is correctly identified and there is no competing reading. There is no either/or here: the term is forbidden and the right word is already blessed. This is why #286 is delegable and #287 is not.

### No proto, no generated bindings, no wire — confirmed

- `proto/straw/v1/straw.proto` already declares `message RuntimeConfigSnapshot` (field `worker_settings`), `message RuntimeWorkerSetting`, and `message RuntimeConfigAck`. The proto is **already named correctly**.
- `grep -rn RuntimeSnapshot proto/ bindings/` → **no matches**. Nothing in the protocol or either generated binding carries the offending identifier.
- **Therefore: no proto change, no `make generate`, no coordinated binding tags, no cross-project blast radius.** The issue's claim "No wire or behavior change: everything touched lives under `server/internal/` and `sdks/go/`" is **true**, and I confirmed it rather than taking it on trust.
- The subject strings are `RuntimeSnapshotSubject = "straw.v1.config.snapshot"` and `RuntimeSnapshotAckSubject = "straw.v1.config.ack"`. `COMPATIBILITY.md` documents these two subjects together with `RuntimeConfigSnapshot`/`RuntimeConfigAck` as the wire contract, pinned by `proto/conformance/fixtures/v1/runtime_config.json` and consumed by tests on both the Control and Go-SDK sides. Renaming the Go constants leaves the strings, the fixture, and `COMPATIBILITY.md` untouched.

### Inventory

31 findings across 6 files, computed by importing `scripts/check-glossary-vocab.py` as a module and deleting only the `runtimesnapshot` key from its `DEBT` dict — no files edited:

| File | Hits |
| --- | --- |
| `server/internal/control/admin.go` | 8 |
| `server/internal/control/admin_test.go` | 3 |
| `server/internal/control/runtime_snapshot.go` | 2 |
| `server/internal/control/runtime_config_fixture_test.go` | 1 |
| `server/internal/config/snapshot_validate_test.go` | **13** |
| `sdks/go/egress/runtime.go` | 4 |

### The correction: 13 of the 31 sites are a different concept

`server/internal/config/snapshot_validate_test.go` contributes 13 hits, all from one helper, `validRuntimeSnapshot()`. **That helper does not build runtime config.** It builds the policy **Snapshot**:

```go
func validRuntimeSnapshot() Snapshot {
	s := NewSnapshot(1)
	s.ExecutorPools = []ExecutorPool{{ID: DefaultPoolID, ExecutorType: "egress", Enabled: true}}
	s.RoutingRules = []RoutingRule{{ID: "default", Enabled: true, TargetPoolID: DefaultPoolID}}
	return s
}
```

Executor pools and routing rules — that is the glossary's **Snapshot**, not **Runtime config**. Renaming it to `validRuntimeConfigSnapshot` would actively *mislabel* it, making the test suite say "runtime config" about a policy snapshot. It needs a name carrying neither "runtime snapshot" (forbidden) nor "runtime config" (wrong concept) — plainly something on the order of `validSnapshot()`.

So the issue's proposed outcome — "rename the Go identifiers to the runtime config vocabulary" — is right for **18 of 31** sites and wrong for **13**. That is the one piece of judgment in this issue, it is small, and it is fully specified below, which is why the issue is still agent-delegable.

### Naming fit

The same constant block in `server/internal/control/admin.go` already declares `runtimeConfigInvalidationSubject = "straw.v1.config.invalidate"`. The proposed `RuntimeConfigSnapshotSubject` / `RuntimeConfigSnapshotAckSubject` continue an existing `runtimeConfig*` family in the very block being edited, and collide with nothing.

### The enforcement fact

**The checker does not currently fail on this.** `runtimesnapshot` is allowlisted in `DEBT`, and `checked_forms()` filters allowlisted terms out before scanning.

| Command | Result at `47ee676` |
| --- | --- |
| `python3 scripts/check-glossary-vocab.py` | exit **0**, no findings |
| `python3 -m unittest … check_glossary_vocab_test.py` | **5 tests OK**, incl. `ConsistencyTest.test_current_tree_is_consistent` which runs `main()` on the live tree |
| `make glossary-check` (in `check-libraries`) | green for the same reason |
| `go build ./...` in `server/` and `sdks/go/` | exit 0 |
| `go test ./internal/config/ ./internal/control/ -count=1` | both `ok` |

Removing only the `runtimesnapshot` key yields exactly the 31 findings above. That deletion is the completion test.

### Flagged, not fixed: the docs prose

"runtime snapshot" also appears in roughly a dozen `.md` files, in **two different senses** — sometimes meaning the policy Snapshot (`docs/operators/configuration.md`: "The Admin API replaces the complete runtime snapshot"), sometimes meaning the runtime-config channel (`docs/end-users/egress-worker.md`: "Runtime snapshot publication when enabled"). `COMPATIBILITY.md` and `docs/adr/0004-runtime-state-and-receipts.md` carry it too. The checker scans Go identifiers only, so none of this is enforced and none of it is in #286's scope. I did not touch any of it. Worth a separate documentation issue if the maintainer wants the prose to match the glossary.

## Options

This is **not** a genuine either/or. The vocabulary decision is already made by `GLOSSARY.md`; the only open question is the target name for the one mislabelled test helper.

**Mechanical rename (18 sites).** `RuntimeSnapshotSubject` → `RuntimeConfigSnapshotSubject`, `RuntimeSnapshotAckSubject` → `RuntimeConfigSnapshotAckSubject`, `prepareRuntimeSnapshot` → `prepareRuntimeConfigSnapshot`, the file `runtime_snapshot.go` → a runtime-config name, and the Go SDK's unexported `runtimeSnapshotSubject` / `runtimeSnapshotAckSubject` → their `runtimeConfig*` equivalents. Constant *values* unchanged.

**One naming judgment (13 sites).** The `config`-package test helper, retargeted at the **Snapshot** concept rather than runtime config.

**Propagation path:** `server/internal/control` → `server/internal/config` (test only) → `sdks/go`. It stops there. No `proto/`, no `bindings/go`, no `bindings/python`, no `sdks/python`, no conformance fixture. **This does not cross into generated protobuf bindings**, so there is no regeneration step and no wire-name question — the loud flag I was asked to raise does not fire here.

## Precedent

- **`47dc05c` refactor(server): rename config.DenyRule to DestinationRule** is the direct template and #286 should follow it exactly. It was a pure identifier rename inside `server/internal/config` and `server/internal/control`: the type, the `Snapshot` field, the constants in both packages, and the compile/evaluate helpers — with the JSON key explicitly held at `destination_policy` and the error code and message explicitly untouched. Its commit message states the invariant up front: "No wire or behavior change: JSON keys, the DESTINATION_DENIED error code and message, and denied_/allowed_ identifiers are untouched." 14 files, +146/−145, one commit, `Closes #284`, **no glossary edit**. #286 is the same shape at about half the size, and the "keep the subject strings" instruction in the issue is the precise analogue of `47dc05c` holding the JSON key.
- **`5458d15` feat: enforce GLOSSARY.md avoid-list terms in Go identifiers** allowlisted this cluster with the comment "known debt, tracked in #286" and, in its commit message, "until their renames land". For this cluster the maintainer recorded **no** pending decision — unlike #287's `DEBT` comment, which says "pending that decision". The direction here is settled; only the execution remains.

## Relation to #285 and the ready-for-agent queue

**Verdict: keep #286 and #285 separate. Do not merge. No blocking dependency in either direction.**

The brief I was given described these two as directly adjacent, both concerning "destination-rule / runtime-config vocabulary". Having read #285 in full, that adjacency is weaker than it looked, and the honest report is:

- **#285** deduplicates the destination-rule *type/action constants* — nine identifiers defined verbatim in both `server/internal/config/snapshot_destination.go` and `server/internal/control/destination_policy.go` — by exporting them once from `config` and deleting the `control` copies. It is about **what values a destination rule can take**.
- **#286** renames the *NATS subject constants and the prepare function* for the worker-lifecycle channel. It is about **what the lifecycle distribution is called**.

Different concepts, different identifiers, no shared type, and neither affects the other's correctness. Merging them would couple an unrelated constants-dedup refactor to an identifier rename under one diff, and would muddy both commits' clean "no behavior change" claim.

Computed file overlap at `47ee676` — **2 files**: `server/internal/config/snapshot_validate_test.go` and `server/internal/control/admin_test.go`. Both are test files; the conflict risk is minor but real, because this repo is trunk-based with direct pushes to `main` and no feature branches. Whichever lands second rebases.

**Either order works.** If the maintainer wants a preference: #286 first, because it is smaller (6 files vs 14) and it is the only one of the two with a *mechanical* completion test — deleting the `DEBT` key makes the checker and its live-tree unittest go red until the rename is complete, so progress is self-verifying in a way #285's dedup is not.

For completeness, the pair with the **largest** overlap with #285 is not #286 but **#287** — 8 shared files including `dispatch_types.go`, `routing_test.go`, `snapshot.go` and `config_cache_test.go`. Since #285 is already queued, that is the sequencing constraint worth recording; it is written up in #287's triage.

## Redundancy check

Searched by domain concept, not by the issue's wording:

- **Has the rename already happened?** No. `grep -rn "RuntimeSnapshot\|runtimeSnapshot\|runtime_snapshot" --include=*.go server/ sdks/ bindings/` at `47ee676` still returns all 31 sites, including `RuntimeSnapshotSubject` and `RuntimeSnapshotAckSubject` as declared constants. No `RuntimeConfigSnapshotSubject` exists anywhere in the tree.
- **Has the glossary already been amended?** No, and it does not need to be — "runtime snapshot" is still correctly avoided under both **Snapshot** and **Runtime config**. `5ec1989 docs: add root glossary and move ADRs to docs/adr/` remains the last substantive change to `GLOSSARY.md`.
- **Is it otherwise tracked?** The `DEBT` entry in `scripts/check-glossary-vocab.py` is the only other record, and it points here.

Not a `wontfix`. Nothing is already implemented.

## Prior-rejection check

`.out-of-scope/` **did not exist** when this check was first run early in the session — `ls -la .out-of-scope` returned "No such file or directory". It has since appeared: another worker in this same triage batch created `.out-of-scope/unused-public-sdk-api.md` at 14:17 on 2026-12-04, rejecting the removal of unused-but-exported public SDK API (its prior request is #280).

Re-run against that file, it does **not** match this issue, but it is close enough to be worth checking explicitly rather than waving through. The entry forbids *deleting* exported, documented SDK surface on the grounds that no in-repo caller exists. #286 removes nothing — it renames — and the two SDK identifiers it touches (`runtimeSnapshotSubject`, `runtimeSnapshotAckSubject` in `sdks/go/egress/runtime.go`) are **unexported**, so they were never part of the published contract the entry protects. Verified: both are lowercase package-level constants with no exported alias or wrapper, and the issue correctly scopes the change to "everything touched lives under `server/internal/` and `sdks/go/`".

No prior rejection applies. I did not create the directory or its file, and I did not write to it.

## Reasoning

Unlike #287, this issue has no open vocabulary question: `GLOSSARY.md` forbids "runtime snapshot" in two entries and already blesses **Runtime config** with a definition that matches the payload exactly, and the proto message is already named `RuntimeConfigSnapshot`. The rename is confined to Go, touches no generated file, and changes no wire value, so the root `AGENTS.md` rule about one-commit cross-consumer changes does not bind. The single judgment — that 13 of the 31 hits are a policy-Snapshot test helper that must not be renamed into the runtime-config vocabulary — is small enough to specify outright in the brief, which leaves an agent nothing to decide. The completion test is mechanical and self-verifying: delete the `DEBT` key and the checker goes red until the work is done.

## Risks and blockers

- **Cross-project:** none. Verified zero `RuntimeSnapshot` occurrences under `proto/` and `bindings/`. No `make generate`, no binding tags, no SDK release coupling. The `sdks/go` edits are unexported identifiers only.
- **Wire names:** none at risk, *provided* the constant values are held. `straw.v1.config.snapshot` and `straw.v1.config.ack` are the documented contract in `COMPATIBILITY.md` and are pinned by `proto/conformance/fixtures/v1/runtime_config.json`. A rename that touched a string value would be a wire break; the brief states the values must not move.
- **Build enforcement — the main trap:** the checker stays green because of the `DEBT` allowlist, so **CI will not catch a partial rename**. Deleting the `runtimesnapshot` key must happen in the same commit as the rename, or the green check proves nothing.
- **Mislabel risk:** the 13 `config`-package hits. Renaming them by blanket search-and-replace would produce a test helper named for runtime config that actually builds a policy Snapshot — worse than the status quo, because it would be confidently wrong.
- **Filename:** `server/internal/control/runtime_snapshot.go` carries the avoided term in its name and should move with its contents.
- **Out of scope, flagged:** ~12 `.md` files use "runtime snapshot" in two conflicting senses. Not enforced by the checker, not in this issue.

## Draft agent brief

> *This was generated by AI during triage.*

**Category:** enhancement (cleanup)
**Summary:** Rename the worker-lifecycle distribution's Go identifiers from the avoided "runtime snapshot" form to the blessed **runtime config** vocabulary, holding every NATS subject string and wire value unchanged.

**Current behavior:**
`GLOSSARY.md` defines **Runtime config** as the per-worker lifecycle settings Control publishes and workers acknowledge, and forbids the term "runtime snapshot" under both it and the **Snapshot** entry. The protocol already agrees — the message is `RuntimeConfigSnapshot`, with `RuntimeWorkerSetting` and `RuntimeConfigAck` — but the Go identifiers do not. The `control` package declares two exported NATS subject constants and one prepare function using the forbidden form, the Go egress SDK declares unexported copies of the same two subject strings, and the file holding the prepare function carries the term in its name. A vocabulary checker added in `5458d15` enforces the avoid list against Go identifiers under `server/` and `sdks/go`, but this cluster is allowlisted in its `DEBT` dict as tracked debt, so the check currently passes without the code complying.

**Desired behavior:**
Every Go identifier in this cluster uses the runtime-config vocabulary, following the protocol message's own name: the two subject constants become `RuntimeConfigSnapshotSubject` and `RuntimeConfigSnapshotAckSubject`, the prepare function becomes `prepareRuntimeConfigSnapshot`, the SDK's unexported subject constants gain the same `runtimeConfig` prefix, and the source file carrying the prepare function is renamed to match its contents. The `runtimeConfig*` prefix already exists in the same constant block, so this continues an established family rather than inventing one.

**One exception, and it is the only judgment in this task:** a test helper in the `config` package's snapshot-validation tests is named with the forbidden form, but it does **not** build runtime config — it constructs the policy **Snapshot**, populating executor pools and routing rules. Renaming it into the runtime-config vocabulary would mislabel it. It must be renamed to something that names the policy snapshot and carries neither "runtime snapshot" nor "runtime config". Do not blanket search-and-replace this cluster; the runtime-config rename and the policy-snapshot rename are two different destinations.

Every constant's **string value** is unchanged: `straw.v1.config.snapshot` and `straw.v1.config.ack` must survive byte-identical, as must the acknowledgement payload shape. This is a pure identifier rename with no wire, config, protocol, or behavior change.

**Key interfaces:**
- The two exported NATS subject constants in the `control` package: rename only; values fixed.
- The prepare function that validates and narrows a policy snapshot down to the worker-lifecycle payload: rename only; signature and behavior unchanged.
- The Go egress SDK's unexported subject constants: rename only; values fixed.
- The `config` package's snapshot-validation test helper: rename to the **policy-snapshot** vocabulary, not the runtime-config vocabulary.
- `scripts/check-glossary-vocab.py`'s `DEBT` dict: delete this cluster's key as part of the same change.

**Acceptance criteria:**
- [ ] No Go identifier under `server/` or `sdks/go` contains the forbidden runtime-snapshot form; a repo-wide case-insensitive search for it matches only the dated wiki log entry recording this triage, if any.
- [ ] The `config`-package test helper that builds executor pools and routing rules is **not** named with the runtime-config vocabulary.
- [ ] The NATS subject strings `straw.v1.config.snapshot` and `straw.v1.config.ack` are byte-identical to before.
- [ ] This cluster's key is deleted from `scripts/check-glossary-vocab.py`'s `DEBT` dict, and `python3 scripts/check-glossary-vocab.py` exits 0 **with the key removed** — a green result earned, not allowlisted.
- [ ] `python3 -m unittest` on the vocabulary checker passes, including its live-tree consistency test.
- [ ] `proto/conformance/fixtures/v1/runtime_config.json` is unmodified and the tests consuming it on both the Control and Go-SDK sides pass.
- [ ] No file under `proto/`, `bindings/go`, `bindings/python`, or `sdks/python` is modified; `make generate` produces no diff.
- [ ] `make check-libraries` and `make -C server check` are green from the repository root.

**Out of scope:**
- Changing any NATS subject string, payload field, acknowledgement status, or conformance fixture.
- Any change under `proto/` or any generated binding. The protocol is already correctly named.
- Editing `GLOSSARY.md`. The vocabulary decision is already made and does not need amending.
- The `routingrule` debt cluster in the same `DEBT` dict — that is #287, a separate decision still awaiting the maintainer.
- The ~12 documentation files that use "runtime snapshot" in prose in two conflicting senses. Reported separately, not part of this issue.
- The destination-rule constant duplication — that is #285, already `ready-for-agent`.

## Applied 2026-12-04

Label: `needs-triage` -> `ready-for-agent`
Comment posted: yes — agent brief per the Draft section above, plus triage notes carrying the verification evidence and the #285/#286 sequencing verdict (keep separate, no dependency, 2 shared test files, #286 first if an order is wanted).
Closed: no
Verified label list after write: `#286 open ['ready-for-agent']`

Applied via `fj issue edit 286 labels --rm needs-triage --add ready-for-agent` (exit 0), then confirmed with
`GET /api/v1/repos/straw/straw-monorepo/issues/286`. `needs-triage` is gone and `ready-for-agent` is present;
no other label was on the issue, so nothing else moved. This was the first of the two issues taken end to end —
the comment and the label move were both verified before #287 was touched. #285 was left untouched and re-read
after both writes as `#285 open ['area/server', 'kind/cleanup', 'ready-for-agent']`.

No file in the repository was modified during this triage: no source file, no `GLOSSARY.md`, no ADR, no
generated binding, and no commit. The only files created are this report and its sibling under
`wiki/triage/2026-12-04/`, plus the two comment bodies under the session temp directory.
