# Triage #270 — docs: remove the stale server Python runtime claim

Date: 2026-12-04
Repo state: straw-monorepo @ 47ee676
Mode: recommend-only for steps 1–3; write authority granted mid-pass, step 5 applied
Worker: docs-E

## Claim

The issue asserts that the root README still says the server runtime uses `server/pyproject.toml` to map
`straw-sdk`, a file that was removed when the server left the uv workspace (tracked by #134).

## Category

bug — a stale documentation claim that contradicts the repository's actual runtime layout.

## State recommendation

wontfix (already implemented)
Confidence: high

## Verification

**confirmed — but the fix already landed.** The claim was accurate when filed on 2026-11-06 and was removed
2026-11-27.

The stale sentence, as it stood on `main`, was in the root README's "How the parts connect" section:

> Its Python runtime uses the root uv workspace, which maps the `straw-sdk` dependency in `server/pyproject.toml`
> to the local SDK.

The current README at 47ee676 contains no such claim. The section now reads:

> Workspace builds use local sources from this checkout. Go uses the modules in `go.work`, and Python uses the uv
> workspace in the root `pyproject.toml` with one `uv.lock`. The server's Go builds, including Docker and release
> builds, use `go.work`. Its `check` target syntax-checks the Python SDK example through the root uv workspace.
> The server's `go.mod` has no released-version pins for in-repo Go modules.

**Why the claim went stale — it was not a careless edit.** This took some digging, and the answer is the opposite
of what the issue's framing implies ("the README *still* says", suggesting the removal commit forgot to update it):

| Commit | Date | `server/pyproject.toml` in tree | Root uv workspace members | README claim |
| --- | --- | --- | --- | --- |
| `0cefe2c` docs: correct dependency and CI model | 2026-11-01 | present | `bindings/python`, `sdks/python`, `server` | present |
| `6e91328` Remove server from Python workspace | 2026-11-01 | absent | `bindings/python`, `sdks/python` | absent |
| `ea6dfe4` Merge PR #247 into main | 2026-11-02 | absent | `bindings/python`, `sdks/python` | **present** |
| `45bb74d` docs: fix compatibility matrix, add doc-link check | 2026-11-27 | absent | `bindings/python`, `sdks/python` | absent |

`0cefe2c` wrote the sentence on a branch where `server/pyproject.toml` still existed and `server` was still a
workspace member — it was true when authored. In parallel, `6e91328` deleted the file and dropped `server` from
the workspace. The merge `ea6dfe4` is where the sentence became false: main lost the file and gained the sentence
describing it in the same commit. The two changes were on separate branches and never saw each other.

`45bb74d` (2026-11-27) removed the sentence and replaced it with the current text.

Checks run against the tree at 47ee676: `server/pyproject.toml` does not exist; no `pyproject.toml` exists anywhere
under `server/` (`find server -name pyproject.toml` returns nothing); root `pyproject.toml` declares
`members = ["bindings/python", "sdks/python"]`. A repo-wide grep for a surviving server-Python-runtime claim
(`server/pyproject`, "Python runtime" near server), excluding wiki history, returns nothing.

Caveat on method, recorded because it briefly produced a wrong conclusion: `git cat-file -e <commit>:<path>` is
unreliable for nested paths in a commit object and reported `server/pyproject.toml` absent at `0cefe2c` when
`git ls-tree` shows it present. Every commit-level file-existence claim above was re-checked with `git ls-tree`
and `git show <commit>:<path>`. An earlier version of the tracker comment for this issue repeated the wrong
attribution ("the README still claimed a file deleted five days earlier"); it was patched before this report was
written, and the corrected version is what is on the issue.

## Relation to prior docs work

Not covered by the 2026-11-28 documentation audit. That audit inventoried 58 Markdown files and raised defects
D1–D14, but did not flag the root README's Python runtime sentence — its Python findings were D10 (COMPATIBILITY.md's
matrix lagging main's proposed `v0.3.0`) and the SDK-page version claims. The stale sentence was fixed by `45bb74d`,
which predates the audit and is not one of the audit's workstream tickets.

The docs-onboarding workstream (tickets 01–06, all landed 2026-11-28) does not contain an item for it either:
ticket 01 was rot-fixes for D1/D3/D4/D6/D9/D10, ticket 04 moved the manual, ticket 05 built the routers. So this
issue was genuinely unowned until this triage pass, and it is now closed rather than double-booked.

## Redundancy check

Searched by concept rather than the issue's wording: the root README's workspace section read in full; the uv
workspace membership asserted by the root `pyproject.toml`; the existence of any `pyproject.toml` under `server/`;
and a repo-wide grep for any remaining claim that the server has a Python runtime. The requested end state —
server described as using the Go workspace with no Python runtime, and the root uv workspace scoped to
`bindings/python` and `sdks/python` — is present. Redundant.

## Prior-rejection check

`.out-of-scope/` did not exist when this check ran at the start of the pass, so there was nothing to read. It now
does exist — a sibling worker created `.out-of-scope/unused-public-sdk-api.md` mid-pass — but that concept is about
removing unused public SDK API and does not resemble a request to delete a stale README sentence. Nothing was
created here.

This is an already-implemented `wontfix`, not a rejected enhancement, so `.out-of-scope/` would be the wrong home
for it in any case; the triage skill is explicit that a built feature is pointed at, not recorded as a rejection.

## Reasoning

The reporter was right about the file and right about the workspace, and the repo agreed and fixed it three weeks
later. The only part of the request not done literally is the ask to enumerate the workspace members in README
prose; the README's repo-layout table already covers both Python paths and `pyproject.toml` is the authority for
membership, so restating it would add another copy to drift — the same duplication problem the audit flagged in
six other places. Closing as already-implemented is correct, and the merge-interleaving explanation is worth
keeping because it is the actual mechanism: two correct changes on parallel branches produced a false sentence at
their merge.

## Risks and blockers

Nothing blocks the close. Two observations for the maintainer, neither actionable inside this issue:

- **The mechanism, not the sentence, is the interesting part.** `ea6dfe4` shows a docs sentence going false
  because a parallel branch deleted the thing it described. Nothing in the repo detects that class of staleness:
  `scripts/check-doc-links.sh` checks link targets exist, and `verify-public-surface.py` checks that code-declared
  routes, flags, metrics, and config fields appear in the docs — but neither checks that a doc's *prose* claim
  about a file still matches the tree. A doc claim naming a path could be checked mechanically, though that is a
  new capability, not a fix to this issue.
- **Scope discipline.** The minimal ask was one stale sentence. Rewriting the workspace section, documenting the
  Python runtime story more broadly, or auditing every file-path mention in prose are all out of scope here.

## Draft agent brief

Not applicable — recommendation is `wontfix`, not `ready-for-agent`. No agent work is queued for this issue.

## Applied 2026-12-04

Label: needs-triage -> wontfix  (verified via GET before close: `['wontfix']`)
Comment posted: yes — confirms the claim was true when filed, explains that `0cefe2c` wrote it accurately and the
merge `ea6dfe4` made it false, and cites `45bb74d` (2026-11-27) as the commit that removed it.
Closed: yes — `fj issue close 270 -w`, reason "Already implemented", with the mandated disclaimer embedded in the
closing reason itself this time.
Verified label list after write: `['wontfix']` (state: closed, 2 comments)

Notes on the write, for the audit trail:

- #270 carried only `needs-triage` before this pass (no `kind/*` label), so its post-write list is just
  `['wontfix']`. That is expected, not a dropped label.
- `fj issue edit 270 labels --rm needs-triage --add wontfix` worked first try; no REST fallback needed.
- Lesson carried over from #282: `fj issue close -w` posts a tracker comment, so the disclaimer was included in
  the `-w` argument from the start rather than patched in afterwards.
- The explanatory comment was initially posted with an incorrect attribution of *how* the sentence went stale,
  then corrected in place via `PATCH /issues/270/comments/11463` once `git ls-tree` disproved the first account.
  The version now on the issue is the corrected one.