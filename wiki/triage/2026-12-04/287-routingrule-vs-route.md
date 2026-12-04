# Triage #287 — RoutingRule vs Route: rename the type or amend the glossary avoid list

Date: 2026-12-04
Repo state: straw-monorepo @ 47ee676
Mode: recommend-only at investigation time; state label and comment applied 2026-12-04 under the maintainer's lifted write authorization
Worker: naming-F

## Claim

The issue asserts that `GLOSSARY.md` contradicts itself on routing vocabulary — **Route** lists *Avoid_: rule, routing rule* while the **Snapshot** entry in the same file canonically names the collection "routing rules" — and that the Go code follows the avoided side (~80 sites), asking the maintainer to either rename the type or amend the avoid list.

## Category

`enhancement` — a domain-vocabulary decision. Nothing is broken: the code compiles, behaves correctly, and the wire is unaffected either way.

## State recommendation

**ready-for-human**
Confidence: high (high that this needs the maintainer's judgment; medium-high on which option I would pick — see Options)

## Verification

**confirmed**, with one correction to how the issue frames the glossary conflict.

Facts established at `47ee676`:

- `GLOSSARY.md` **Route** entry: "One entry in the snapshot's routing rules: match conditions that select a target pool for matching requests…" with `_Avoid_: rule, routing rule`.
- `GLOSSARY.md` **Snapshot** entry: "The immutable, versioned policy for a deployment: routing rules, pools, destination rules, injection policies, fingerprint profiles, and worker settings." with `_Avoid_: config, runtime snapshot`.
- **Correction to the "contradicts itself" framing.** The conflict is softer than filed. The **Route** entry's *own definition* reads "One entry in the snapshot's **routing rules**", using the collection name inside the blessed term's own definition. Read that way the glossary is internally consistent: "routing rules" names the collection, "route" names one entry. The genuine violation is narrower than "the glossary is inconsistent" — it is that the code names a *single entry* with the avoided singular form.
- Code uses two types, both singular and both on the avoid side: `config.RoutingRule` (`server/internal/config/snapshot.go`) and `control.RoutingRule` (`server/internal/control/routing.go`). The collection is `Snapshot.RoutingRules []RoutingRule` carrying the JSON tag `routing_rules`.

### The enforcement fact (checked, not assumed)

**`5458d15`'s avoid-list enforcement does NOT currently fail the build on this conflict.** Both contested terms are allowlisted in `scripts/check-glossary-vocab.py`'s `DEBT` dict — `routingrule` ("known debt, tracked in #287") and `runtimesnapshot` ("known debt, tracked in #286") — and `checked_forms()` filters allowlisted terms out before the scanner ever runs. So the check is green *by construction*, not because the code complies.

Commands run and results:

| Command | Result at `47ee676` |
| --- | --- |
| `python3 scripts/check-glossary-vocab.py` | exit **0**, no findings |
| `python3 -m unittest … check_glossary_vocab_test.py` | **5 tests OK**, including `ConsistencyTest.test_current_tree_is_consistent`, which calls `main()` against the live tree |
| `make glossary-check` (wired into `check-libraries`) | green for the same reason |
| `go build ./...` in `server/` and `sdks/go/` | exit 0 |
| `go test ./internal/config/ ./internal/control/ -count=1` | both `ok` |

Counterfactual, computed by importing the check module and deleting only the `routingrule` key from `DEBT` (no files edited):

- **77 findings across 14 files**, every one under `server/`:
  `cmd/control/runtime.go`(1), `internal/config/snapshot.go`(6), `internal/config/snapshot_validate.go`(2), `internal/config/snapshot_validate_test.go`(4), `internal/control/admin_handler_test.go`(1), `internal/control/admin_test.go`(1), `internal/control/config_cache_test.go`(6), `internal/control/dispatch_types.go`(6), `internal/control/proxy_dispatch_e2e_test.go`(1), `internal/control/routing.go`(11), `internal/control/routing_acceptance_test.go`(2), `internal/control/routing_test.go`(33), `internal/control/runtime_state_test.go`(2), `internal/control/upstream_proxy_integration_test.go`(1).

So the issue's body is accurate on the mechanism (allowlisted as debt) and slightly overstated on the glossary (tension, not contradiction). The count is ~77, not ~80, by the checker's own definition.

### Blast radius

`grep -rn RoutingRule proto/ bindings/ sdks/` → **no matches**. The term appears in no `.proto`, no generated binding, no SDK, and no conformance fixture. It is a `server/`-internal identifier cluster. The wire-facing surface is the JSON tag `routing_rules`, which Option A explicitly leaves alone, so `docs/operators/configuration.md`'s documented keys do not move.

## Options

### Option A — rename the type (`RoutingRule` → `Route`, `RoutingRules` → `Routes`, JSON key unchanged)

- **Blast radius:** 77 sites, 14 files, all under `server/`. Two types to rename (`config.RoutingRule`, `control.RoutingRule`). No proto, no bindings, no SDK, no conformance fixture, no wire change, no `make generate`.
- **Cost:** mechanical. Same shape and roughly the same size as `47dc05c` (14 files, +146/−145). Ends with deleting the `routingrule` key from `DEBT`, after which the check and its live-tree unittest enforce the term for real.
- **Residual:** `docs/operators/configuration.md`'s normative-index table row is headed "routing rule" while listing the `routing_rules` JSON key. The key stays, so the row is not wrong, but the heading would want a follow-up touch for consistency.
- **Risk:** low, and reversible — it is a pure identifier rename with no wire or config surface.

### Option B — amend the glossary so "routing rule" stops being forbidden

- **Blast radius:** one file, `GLOSSARY.md`. Zero code sites touched. Deleting the avoid term removes it from `parse_avoid_terms()` automatically, so the `DEBT` entry disappears with no rename and the check goes green honestly.
- **Cost:** concedes the term. It weakens an avoid list that currently encodes a real distinction (the **Destination rule** entry avoids *deny rule*; the **Route** entry avoids *rule*). It also leaves the code and the blessed prose term divergent in the other direction: operators read "routing rule" in `docs/operators/configuration.md`, developers would read "Route" in code.
- **Risk:** low technically, but it is the option with the weaker precedent — see Precedent.

### Why I would pick A

The repo answered this exact class of question about ninety minutes earlier on the same day. `47dc05c` resolved "deny rule" vs "destination rule" by renaming the code to match the glossary and leaving the glossary alone. Choosing B here would be the first time the repo amended authoritative vocabulary to accommodate an existing identifier, which inverts the rule `5458d15` was just written to enforce. A also has the smaller total cost once you count that B still leaves a documentation/code mismatch behind.

But A is a **concession about what the domain is called**, and that is the maintainer's call, not mine and not an agent's.

## Precedent

Two commits landed on 2026-12-04 and together they largely decide this issue:

- **`47dc05c` refactor(server): rename config.DenyRule to DestinationRule** — the template. Pure identifier rename inside `server/internal/config` and `server/internal/control`: type, `Snapshot` field, rule-type/action constants in both packages, and the compile/evaluate helpers. JSON key held at `destination_policy`; error code and message untouched. 14 files, +146/−145, one commit, `Closes #284`. No glossary edit. This is how this repo executes a vocabulary rename.
- **`5458d15` feat: enforce GLOSSARY.md avoid-list terms in Go identifiers** — adds the checker, wires it into `check-libraries` as `glossary-check` and as a pre-commit hook on `.go` files, and allowlists the two contested clusters. Its commit message frames **both** issues as renames in waiting: "Known debt clusters are allowlisted with ticket references *until their renames land*: runtimesnapshot (#286), routingrule (#287)."

Those two statements sit in mild tension, and the tension is the reason this issue is not agent-delegable. The commit message says the `routingrule` debt waits for a rename. The inline `DEBT` comment in the same commit says something narrower for this cluster: "The glossary both uses 'routing rules' as the canonical collection name (Snapshot entry) and avoids 'routing rule' under Route; RoutingRule/RoutingRules sites are **pending that decision**." For `runtimesnapshot` the comment says only "until the rename lands" — no pending decision. The maintainer marked #286 as settled direction and #287 as open. I am reporting that distinction rather than overriding it.

If an ADR is warranted, this is the one candidate in the batch: the choice is hard to reverse (77 sites, or a precedent about amending authoritative vocabulary), surprising without context (why does the code say `Route` while operators read "routing rule"?), and the result of a real trade-off. I did **not** write one — recommend the maintainer commission it if they pick A and want the reasoning kept.

## Relation to #285 and the ready-for-agent queue

**Keep #287 separate from #285, but sequence #287 after #285.** This is the overlap that actually matters, and it is larger than the #285/#286 one.

Computed intersection of the checker's own file sets at `47ee676`:

| Pair | Shared files |
| --- | --- |
| #286 ∩ #285 | 2 (`internal/config/snapshot_validate_test.go`, `internal/control/admin_test.go`) |
| **#287 ∩ #285** | **8** — `internal/config/snapshot.go`, `internal/config/snapshot_validate.go`, `internal/config/snapshot_validate_test.go`, `internal/control/admin_test.go`, `internal/control/config_cache_test.go`, `internal/control/dispatch_types.go`, `internal/control/routing_acceptance_test.go`, `internal/control/routing_test.go` |
| #287 ∩ #286 | 2 (`internal/config/snapshot_validate_test.go`, `internal/control/admin_test.go`) |

#285 is already `ready-for-agent` and will move `dispatch_types.go`, `routing_test.go`, `snapshot.go` and `config_cache_test.go`. #287 would move most of the same files. There is no *dependency* — neither changes the other's correctness, and both are pure renames with no behavior change — but this repo is trunk-based with direct pushes to `main` and no feature branches, so two concurrent edits to eight shared files is a real conflict, not a theoretical one. Let #285 land first; #287 then rebases onto a tree whose routing vocabulary is already settled.

No merge with #285: they concern different concepts (routing entries vs destination-rule type/action constants) and merging would couple two independent refactors under one diff.

Also note for the maintainer, as an observation only: #286, #287 carry no `kind/` or `area/` label, while their batch peers do (#285 `area/server` + `kind/cleanup`, #268 `kind/cleanup`, #269 `kind/refactor`). I applied only the state label and did not normalize these.

## Redundancy check

Searched by domain concept, not by the issue's wording:

- **Has the rename already happened?** No. `grep -rn "type RoutingRule" server/internal/` still finds both `config.RoutingRule` and `control.RoutingRule` at `47ee676`. No `type Route` exists anywhere in the tree. The `47dc05c` rename was DenyRule→DestinationRule and touched no routing identifier.
- **Has the glossary already been amended?** No. The **Route** entry still carries `_Avoid_: rule, routing rule` at `47ee676`, and `git log` shows `5ec1989 docs: add root glossary and move ADRs to docs/adr/` as the last substantive change to it.
- **Is the conflict already otherwise tracked?** The `DEBT` entry in `scripts/check-glossary-vocab.py` is the only other record, and it points here.

Not a `wontfix`. Nothing is already implemented.

## Prior-rejection check

`.out-of-scope/` **did not exist** when this check was first run early in the session — `ls -la .out-of-scope` returned "No such file or directory". It has since appeared: another worker in this same triage batch created `.out-of-scope/unused-public-sdk-api.md` at 14:17 on 2026-12-04, rejecting the removal of unused-but-exported public SDK API (its prior request is #280).

Re-run against that file, it does **not** match this issue. The entry is about *deleting* documented public SDK surface on the grounds that no in-repo caller exists. #287 is a *rename* of a `server/`-internal type, removes nothing, and touches no SDK at all — verified by `grep -rn RoutingRule sdks/` returning nothing. No prior rejection applies, and none was surfaced to the maintainer.

I did not create the directory or its file, and I did not write to it.

## Reasoning

The issue is real but mis-described: the glossary is not self-contradictory, it is precise about a distinction the code happens to violate in the singular identifier form. That makes the choice genuinely binary rather than a bug to fix — rename the code to match the blessed term, or widen the glossary to bless the code's term. The enforcement machinery from `5458d15` is deliberately parked on this exact cluster with a comment saying the decision is pending, which is the maintainer telling us this is not yet decided. The blast radius is contained and mechanical either way (server-only, no wire, no generated files), so the decision costs little to execute once made — but making it is the whole of the work, and making it means either editing the authoritative vocabulary file or committing 77 sites to a name. Neither belongs to an AFK agent.

## Risks and blockers

- **Cross-project:** none. Verified zero `RoutingRule` occurrences under `proto/`, `bindings/`, `sdks/`, `proto/conformance/`. Unlike a proto-touching rename, this needs no `make generate` and no coordinated binding tags.
- **Wire names:** none at risk. The JSON tag `routing_rules` is preserved by Option A by construction, so `docs/operators/configuration.md`, the Admin API, and any stored snapshot stay valid.
- **Build enforcement:** the checker stays green throughout because of the `DEBT` allowlist, so **CI will not catch a partial rename**. Whoever executes this must delete the `routingrule` key from `DEBT` in the same commit, or the work is unverifiable — the green check would be proving nothing. This is the single most important acceptance criterion.
- **Sequencing:** eight shared files with the already-queued #285.
- **Docs drift:** the "routing rule" row heading in `docs/operators/configuration.md` under Option A.
- **ADR opportunity:** unexercised; maintainer's call.

## Draft agent brief

Not delegated. Structured as a brief per `AGENT-BRIEF.md`, with the non-delegability stated explicitly.

> *This was generated by AI during triage.*

**Why this cannot be delegated:** the deliverable *is* the decision. An agent forced to act would have to either edit `GLOSSARY.md` — the repo's authoritative vocabulary, where "amend the avoid list" is one of the two options the issue itself puts to the maintainer — or unilaterally commit 77 sites to a new name. Both are the judgment the issue exists to obtain. If the agent guesses A and the maintainer wanted B, the churn is wasted; if it guesses B, it has rewritten the domain language without authority. The maintainer must pick first. Everything *after* the pick is mechanical and, in the case of Option A, immediately agent-delegable.

**Category:** enhancement
**Summary:** Make `GLOSSARY.md` and the Go routing identifiers agree, by either renaming `RoutingRule`/`RoutingRules` to `Route`/`Routes` or by amending the **Route** entry's avoid list.

**Current behavior:**
`GLOSSARY.md` blesses **Route** for one entry in the snapshot's routing rules and avoids *rule* and *routing rule*. The code names single entries with the avoided singular form in two types — the `config` package's snapshot type and the `control` package's evaluated type — and names the collection with a plural field carrying the `routing_rules` JSON tag. `5458d15` added `scripts/check-glossary-vocab.py` to enforce the avoid list in Go identifiers, but allowlisted this cluster in its `DEBT` dict, so the check passes without the code complying. The counterfactual — that allowlist key removed — produces 77 findings across 14 files, all under `server/`.

**Desired behavior (Option A, recommended):**
The single-entry type is named `Route` in both packages and the collection field is `Routes`, while the JSON tag stays `routing_rules`. The `routingrule` key is deleted from the checker's `DEBT` dict in the same commit, so the avoid list is genuinely enforced thereafter. No wire, config, protocol, or behavior change.

**Desired behavior (Option B):**
The **Route** entry's avoid list no longer forbids *routing rule* as a name for one entry, the distinction it is drawing is stated so a future reader does not re-litigate it, and the `routingrule` key is deleted from the checker's `DEBT` dict — at which point the term simply stops being a checked form. No code change.

**Key interfaces:**
- The `config` package's snapshot entry type and the `control` package's evaluated routing-entry type: both currently carry the avoided singular name; Option A renames both, Option B touches neither.
- The snapshot collection field: Option A renames the Go field only; its `routing_rules` JSON tag is unchanged under either option.
- `scripts/check-glossary-vocab.py`'s `DEBT` dict: this cluster's key must be removed under either option, or the outcome is unverifiable.

**Acceptance criteria:**
- [ ] The maintainer's chosen option is recorded on the issue, and — if Option A — an ADR is commissioned or explicitly waived.
- [ ] Option A: no identifier matching the avoided singular form survives under `server/`; Option B: the **Route** avoid list no longer contains it.
- [ ] The `routingrule` key is gone from the checker's `DEBT` dict.
- [ ] `python3 scripts/check-glossary-vocab.py` exits 0 **with that key removed** — i.e. the green result is earned, not allowlisted.
- [ ] `make -C server check` and `make check-libraries` are green from the repository root.
- [ ] Option A: the `routing_rules` JSON tag is byte-identical, and no file under `proto/`, `bindings/`, or `sdks/` changed.
- [ ] Option B: `git diff` touches `GLOSSARY.md` and `scripts/check-glossary-vocab.py` only.

**Out of scope:**
- Renaming or re-keying anything on the wire, in the Admin API, or in stored snapshots.
- Editing `GLOSSARY.md` beyond the **Route** entry's avoid list (Option B).
- The `runtimesnapshot` debt cluster — that is #286, a separate decision the maintainer has already settled.
- Any destination-rule work — that is #285, already `ready-for-agent`.

## Applied 2026-12-04

Label: `needs-triage` -> `ready-for-human`
Comment posted: yes — decision-required brief laying out Option A (rename) vs Option B (amend the avoid list), the enforcement fact that the checker passes only because of the `DEBT` allowlist, the 77-site counterfactual, the `47dc05c` precedent, the #285-then-#287 sequencing note, and the ADR offer.
Closed: no
Verified label list after write: `#287 open ['ready-for-human']`

Applied via `fj issue edit 287 labels --rm needs-triage --add ready-for-human` (exit 0), then confirmed with
`GET /api/v1/repos/straw/straw-monorepo/issues/287`. `needs-triage` is gone and `ready-for-human` is present;
no other label was on the issue, so nothing else moved. #285 was left untouched and re-read after both writes
as `#285 open ['area/server', 'kind/cleanup', 'ready-for-agent']`.

Note for the maintainer, recorded here rather than on the ticket: #287 carries no `kind/` or `area/` label,
unlike its batch peers (#285 `area/server` + `kind/cleanup`, #268 `kind/cleanup`, #269 `kind/refactor`). Only
the state label was applied; the extra dimensions were left for normalization.
