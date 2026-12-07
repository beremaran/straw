# Triage #277 — Remove unused SDK inbox prefix helpers

Date: 2026-12-04
Repo state: straw-monorepo @ 47ee676
Mode: recommend-only for steps 1–3; outcome applied 2026-12-04 under maintainer authorisation (tracker writes permitted, no source edits)
Worker: sdk-go-C

## Claim

`ControlInboxPrefix`, `WorkerInboxPrefix`, and `Identity.InboxPrefix()` have zero production callers because all control/worker traffic uses stream subjects rather than request/reply inboxes; the issue asks to remove the three helpers, `inbox_test.go`, and the `_INBOX.ctl` / `_INBOX.wrk.<worker_id>` paragraph in `server/docs/public/egress_worker.md`, keeping `StreamSubject` and subject-token validation unchanged.

## Category

enhancement — a cleanup request. The tracker records it as `kind/cleanup`; the canonical role per the triage skill is `enhancement`.

## State recommendation

ready-for-human
Confidence: high

## Verification

**confirmed on the code claim; the proposed outcome is not actionable as written.**

`grep -rn -e InboxPrefix -e _INBOX .` (excluding `.git`) at `47ee676` finds:

- the three declarations and their doc comments in `sdks/go/egress/types.go`;
- `sdks/go/egress/inbox_test.go` — three tests pinning both prefixes and the unsafe-token rejection;
- `sdks/go/egress/types_test.go` — two assertions that `InboxPrefix` rejects a dot-bearing worker id;
- one prose paragraph in `docs/end-users/egress-worker.md`;
- dated internal survey notes (`wiki/maps/sdks-map.md`, `wiki/architecture-entropy.md`).

**Zero production callers — confirmed independently**, not taken on the issue's word:

| Command | Result |
| --- | --- |
| `grep -rn "CustomInbox" --include=*.go .` | **empty** — no Straw code configures scoped reply inboxes |
| `grep -rn "msg.Respond" --include=*.go .` | production worker replies via `msg.Respond` in `sdks/go/egress/assignment.go`, i.e. NATS default auto-generated inboxes |

So the documented pattern genuinely does not match what a straw-built worker emits.

**Two corrections to the issue body:**

1. The doc path given — `server/docs/public/egress_worker.md` — **does not exist**; there is no `server/docs` directory (`ls server/docs` → "No such file or directory"). The paragraph is in `docs/end-users/egress-worker.md`. An agent working from the issue body would hunt for a missing file.
2. The issue says "the only references are the helpers themselves, `inbox_test.go`, and the … paragraph". It omits the two `InboxPrefix` assertions in `types_test.go`, which also have to go.

**Release exposure:**

| Command | Result |
| --- | --- |
| `git tag -l \| grep sdks/go` | only `sdks/go/v0.5.0` |
| `git show sdks/go/v0.5.0:sdks/go/egress/types.go \| grep -n InboxPrefix` | **all three present** at the released tag (`InboxPrefix` 169, `ControlInboxPrefix` 218, `WorkerInboxPrefix` 221) |
| `git merge-base --is-ancestor 1e343d7 sdks/go/v0.5.0` | YES — "Add egress SDK protocol foundation" predates the tag |

Deletion **is** a breaking change for `v0.5.0`-pinned consumers.

## Public-API exposure

All three are exported in package `egress` of module `git.kwilabs.net/straw/straw-monorepo/sdks/go` — published, and present in the only released Go SDK tag. `COMPATIBILITY.md`: the published tag is the only contract external workers pin.

Unlike #281, this is released surface, so removal is a contract change requiring a changelog entry and a position on tagged consumers.

The distinguishing fact is what the paragraph around them says. `docs/end-users/egress-worker.md` carries **two** distinct claims:

1. that the SDK exposes `_INBOX.ctl` / `_INBOX.wrk.<worker_id>` for request/reply traffic — the unimplemented part;
2. a NATS account-policy sketch: Control publishes assignments, request `c2e`, and snapshots, and subscribes registration, heartbeat, request `e2c`, and snapshot acknowledgements; a worker gets the inverse, plus its reply inbox.

Part 2 is still useful and mostly accurate. The proposed outcome deletes the whole paragraph and takes part 2 with it, leaving external workers with no reply-subject or ACL guidance at all. The surgical change corrects part 1 and adjusts the "plus its reply inbox" clause.

Classification: **neither** a clean delete **nor** a pure docs gap. It is dead API wrapped around a *security-relevant* documentation contract that the repo has already flagged as internally inconsistent, with the fork explicitly parked as an owner decision.

## Redundancy check

Searched by domain concept, not the issue's wording: "reply inbox / scoped reply subjects / NATS ACL subject scoping".

- `grep -rn -e InboxPrefix -e _INBOX .` — as above.
- `grep -rn "CustomInbox" --include=*.go .` — empty, confirming no implementation exists to be redundant *with*.
- `grep -rn "msg.Respond" --include=*.go .` — the actual reply mechanism in use.

The cleanup is **not already done**. But the search surfaced something more useful than a duplicate: the repo's own entropy register already contains this exact analysis.

`wiki/maps/sdks-map.md` records it as finding **K1**, "Reply-inbox scoping: docs, API, and reference implementation disagree (**security-relevant**)", rated *high*, property violated: single-source-of-truth — "three encodings of one security-relevant contract, none authoritative" — plus deletability ("tests protect code nothing calls"). `wiki/architecture-entropy.md` then lists it under *Pending confirmation (product/owner decisions)*, item 2, dated **2026-11-30**:

> Decide: wire `nats.CustomInbox` into a documented worker setup, or rewrite the doc section to describe actual auto-inbox behavior and delete the helpers + test.

Issue #277 was filed 2026-11-13, *before* that analysis existed, and it commits to a third option — delete code, test, **and** paragraph — that neither branch of the fork describes.

## Prior-rejection check

`.out-of-scope/` **did not exist** in this repo as of 2026-12-04 (confirmed by `ls`). Nothing to match against at the time this issue was assessed.

It now exists, created during this pass for #280's rejection (`.out-of-scope/unused-public-sdk-api.md`). #277 is *not* recorded there: it is not rejected, it is parked pending a decision, and the file is for rejected requests. Recording it would poison the dedup check with a false rejection.

## Reasoning

The dead-code claim is true and I confirmed it independently, but the issue treats a parked product decision as a tidy-up. The repo's own register frames this as a binary owner choice — implement scoped inboxes, or retract the claim — and flags it security-relevant, because three encodings of one NATS ACL contract currently disagree and none is authoritative. The proposed outcome matches neither branch: it deletes accurate ACL guidance along with the false claim, and it cites a doc path that does not exist. The helpers are also in the only released SDK tag, so removal is a contract change needing a changelog entry. That combination — open design decision, security-relevant public prose, and a release call — is human work, and pushing it to an agent would either invent a policy or silently retract a security contract.

## Risks and blockers

- **Blocker:** the A/B decision is unmade. Option A (wire `nats.CustomInbox` into a documented worker setup) turns this into feature work and keeps the helpers; option B (retract the claim, correct the doc, delete helpers + tests) is a breaking change to released API. An agent cannot choose.
- **Security-relevant prose.** Rewriting reply-subject and NATS account-policy guidance for external workers is where "delete the wrong paragraph" and "describe what actually happens" diverge, and a wrong answer misleads someone configuring ACLs on a live deployment. Not delegable.
- **Release decision.** Removing released public API wants a changelog entry and a stated position on `v0.5.0`-pinned consumers.
- **Stale path in the issue body** would misdirect an agent; corrected in the tracker comment.
- **No test fallout risk** beyond the two test files named, both of which exist only to pin the removed helpers.

## Draft agent brief

None — `ready-for-human` takes no agent brief. The tracker comment follows the brief structure (current behaviour, desired behaviour, key interfaces, the decision, out-of-scope) but states explicitly why it cannot be delegated: an open owner decision on direction, security-relevant public documentation requiring judgement, and a release/compatibility call. It also frames both options so the maintainer can decide without re-deriving the analysis.

## Applied 2026-12-04

Label: needs-triage -> ready-for-human  (verified via GET: `['area/sdk-go', 'kind/cleanup', 'ready-for-human']`)
Comment posted: yes — confirms the dead-code claim with independent evidence; corrects the stale doc path and the omitted `types_test.go` references; explains that the helpers are in released `sdks/go/v0.5.0`; surfaces the parked K1 A/B owner decision from `wiki/architecture-entropy.md`; states the three reasons it cannot be delegated; warns that #268's "unused ⇒ delete" reasoning does not transfer because #268's target is internal server code.
Closed: no
Verified label list after write: `#277 | open | ['area/sdk-go', 'kind/cleanup', 'ready-for-human']` — `needs-triage` confirmed absent.

Mechanics: `fj issue comment 277 --body-file`, then `fj issue edit 277 labels --rm needs-triage --add ready-for-human`, verified by a subsequent `GET`.