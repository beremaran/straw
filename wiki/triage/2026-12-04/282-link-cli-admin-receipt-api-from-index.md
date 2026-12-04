# Triage #282 — docs: link the CLI, Admin API, and Receipt API pages from the index

Date: 2026-12-04
Repo state: straw-monorepo @ 47ee676
Mode: recommend-only for steps 1–3; write authority granted mid-pass, step 5 applied
Worker: docs-E

## Claim

The issue asserts that `cli.md`, `api/admin.md`, and `api/receipts.md` have no incoming links anywhere in the docs
tree, leaving them unreachable from the index named in the report (`server/docs/public/index.md`) or any other page.

## Category

bug — a documentation defect: pages exist whose content is required by a code↔docs contract check but which no
reader can navigate to.

## State recommendation

wontfix (already implemented)
Confidence: high

## Verification

**confirmed — but the fix already landed.** The claim was true when filed on 2026-11-13 and is no longer true.

The index the issue names does not exist. `server/docs/public/index.md` and the whole `server/docs/` tree were
removed when the manual moved to a persona-organized `docs/` tree (docs-onboarding ticket 04, commit `21196c9d`,
2026-11-28). Verified: `ls server/docs` and `ls server/docs/public` both fail at 47ee676.

The three pages exist at new paths and all three are linked from the current index, `docs/index.md`, in its
"Manual map" section:

| Page the issue calls orphaned | Path at 47ee676 | Linked from `docs/index.md` |
| --- | --- | --- |
| `cli.md` | `docs/end-users/cli.md` | "Manual map" → End users: `[CLI](end-users/cli.md)` |
| `api/receipts.md` | `docs/end-users/receipts.md` | "Manual map" → End users: `[Receipt API reference](end-users/receipts.md)` |
| `api/admin.md` | `docs/operators/admin-api.md` | "Manual map" → Operators: `[Admin API reference](operators/admin-api.md)` |

The link syntax in the last column is quoted from `docs/index.md` as literal text, so those targets resolve
relative to that file rather than to this report. All three exist and all three are live links in the index,
re-verified by the chief on 2026-12-04.

Those three links were added by commit `5742df1a` ("docs: persona front doors and the manual router (ticket 05)",
2026-11-28) — found by `git log -S <path> -- docs/index.md`, which returns that single commit for each of the
three paths. That is fifteen days after the issue was filed.

The pages are reachable from more than the index, which is what the issue actually asked for ("for example in the
'Start here' list and the request API entry"):

- `docs/end-users/index.md` links the CLI in its first-success path.
- `docs/operators/index.md` links the Admin API reference alongside runtime administration.
- `docs/operators/object-storage-receipts.md` links the Receipt API reference — the specific missing inbound link
  the 2026-11-28 audit recorded as the second half of defect D8 ("`object-storage-receipts.md` never points at the
  REST reference").

Searches run: `find docs -name '*.md'`; grep for each page name across all `*.md` repo-wide; `git log -S` per path
against `docs/index.md`; `bash scripts/check-doc-links.sh` (exit 0).

## Relation to prior docs work

This issue is a subset of the 2026-11-28 documentation audit's defect D8 ("Orphaned pages and trees"), and the
audit's top-15 gaps ranked it at #8 (admin/receipts API discoverability) and #9 (CLI discoverability). The
docs-onboarding workstream had already scheduled the fix before either issue was triaged here:

- **Ticket 03** (end-user-fixes, landed `f52a747e`, 2026-11-28) covered "admin/receipts API inbound links".
- **Ticket 05** (persona-paths, landed `5742df1a`, 2026-11-28) built the `docs/index.md` router that links all 26
  non-router pages; the chief's review at the time recorded an independent orphan grep confirming every page was
  linked from the index.

So #282 was never double-booked by the workstream — the workstream fixed it and the issue simply outlived the fix.
No new work is planned for it, and none should be opened.

## Redundancy check

Searched by domain concept, not the issue's wording: inbound links to each of the three pages across every
`*.md` in the repo, plus the two index layers (`docs/index.md` router, then the persona front doors). All three
pages have at least one inbound link from the index and at least one more from a persona or workflow page. The
requested change is present. Redundant.

## Prior-rejection check

`.out-of-scope/` did not exist when this check ran at the start of the pass, so there was nothing to read. It now
does exist — a sibling worker created `.out-of-scope/unused-public-sdk-api.md` mid-pass — but that concept is about
removing unused public SDK API and does not resemble a request to link three documentation pages. Nothing was
created here.

This issue is not a rejection in any case: it is an already-implemented `wontfix`, and per the triage skill that
case points at where the work lives rather than writing to `.out-of-scope/`.

## Reasoning

The issue describes a real defect that was real when filed, and the repo fixed it through a planned workstream two
weeks later. The specific index it names no longer exists, so the issue cannot even be reproduced as written.
Closing it as already-implemented `wontfix` and pointing at `docs/index.md`'s Manual map is the honest outcome;
re-opening it as agent work would mean asking an agent to add links that are already there.

## Risks and blockers

Nothing blocks the close. One residual risk is worth the maintainer's attention because it is the reason a defect
like this can silently return:

**The `docs-links` pre-commit hook would not have caught this, and would not catch it again.** The hook runs
`scripts/check-doc-links.sh`, which checks only that the target of each relative link exists. It has no orphan or
inbound-link logic — verified by grep for any orphan/inbound/unreferenced handling in the script, which finds
none. The audit reached the same conclusion on 2026-11-28 ("It cannot catch D8 (orphans are not broken links)").
So a page can lose its only inbound link, every check stays green, and the only detector is a human or an agent
grep. That is a plausible separate ticket; it is deliberately not folded into this one.

Scope discipline note: the issue's minimal ask was three index links. Everything else a docs ticket of this shape
tends to grow into — restructuring the manual, auditing anchors, adding an orphan check to CI — is out of scope
here, and the anchor and orphan gaps belong to their own tickets if the maintainer wants them.

## Draft agent brief

Not applicable — recommendation is `wontfix`, not `ready-for-agent`. No agent work is queued for this issue.

## Applied 2026-12-04

Label: needs-triage -> wontfix  (verified via GET before close: `['kind/docs', 'wontfix']`)
Comment posted: yes — explains that the named index no longer exists after the manual move, that all three pages
are linked from `docs/index.md`'s Manual map by commit `5742df1a`, and that `scripts/check-doc-links.sh` cannot
detect orphaned pages.
Closed: yes — `fj issue close 282 -w`, reason "Already implemented".
Verified label list after write: `['kind/docs', 'wontfix']` (state: closed, 2 comments)

Notes on the write, for the audit trail:

- `fj issue edit 282 labels --rm needs-triage --add wontfix` worked first try; `needs-triage` was removed, not
  merely overlaid. No REST fallback was needed.
- The `fj issue close -w` reason comment is itself a tracker comment, so it needed the mandated disclaimer. It was
  posted without one, then patched via `PATCH /issues/282/comments/11445` to begin with
  `> *This was generated by AI during triage.*`. Both comments on the issue now carry the disclaimer — verified
  programmatically against all four comment bodies across #282 and #270.
- `GET /issues/282/comments/<id>` returns 405; read comment bodies from the list endpoint instead.