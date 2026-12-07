# Triage #280 — Remove unused WithHTTPClient client option

Date: 2026-12-04
Repo state: straw-monorepo @ 47ee676
Mode: recommend-only for steps 1–3; outcome applied 2026-12-04 under maintainer authorisation (tracker writes permitted, no source edits)
Worker: sdk-go-C

## Claim

`straw.WithHTTPClient` (`sdks/go/client.go:48`) is defined but has zero callers in this checkout — "no example, test, CLI path, or documented recipe constructs a client with it" — so the option and the `Option` plumbing only it requires should be removed, leaving `NewClient` and the rest of the public client surface unchanged.

## Category

enhancement — a cleanup request. The tracker records it as `kind/cleanup`; the canonical role per the triage skill is `enhancement`.

## State recommendation

wontfix
Confidence: high

## Verification

**failed** — the claim's own enumerated premise is factually wrong.

`grep -rn "WithHTTPClient" .` (excluding `.git`) at `47ee676` returns, beyond the declaration and the `WithTimeout` cross-reference:

| Location | What it is |
| --- | --- |
| `sdks/go/client_test.go:356` | `TestClientWithHTTPClientTakesPrecedenceOverWithTimeout` — a dedicated regression test with **two sub-cases covering both option orderings** (`WithTimeout` before `WithHTTPClient`, and the reverse). It constructs a client with the option and asserts the caller's transport is the one used. |
| `sdks/go/API.md:12` | documents the precedence rule as part of the SDK's published API boundary: a supplied client is used unchanged, `WithTimeout` has no effect, regardless of option order. |
| `sdks/go/CHANGELOG.md:17` | Unreleased entry: "a client supplied through `WithHTTPClient` takes precedence and is used unchanged." |
| `wiki/docs-audit-2026-11-28.md:32` | docs audit scored the option pair "solid", "Matches `sdks/go/client.go`". |

The issue says "no … **test** … constructs a client with it". There is one. The issue says "no … **documented recipe**"; `API.md` documents the semantics. The claim that there is no example or CLI caller is correct, and that is the whole of what survives.

Supporting checks:

| Command | Result |
| --- | --- |
| `grep -rn "^func New.*Client" --include=*.go sdks/go/` | only `NewClient` — no alternative constructor |
| `grep -n "httpClient" sdks/go/client.go` | field is unexported (`httpClient *http.Client`) |
| `git tag -l \| grep sdks/go` | only `sdks/go/v0.5.0` |
| `git show sdks/go/v0.5.0:sdks/go/client.go \| grep -A4 "func WithHTTPClient"` | **present** at the released tag, same signature |
| `git log -S"func WithHTTPClient" -- sdks/go/client.go` | added in `1742126` "Add minimal Go SDK", an ancestor of `sdks/go/v0.5.0` |

## Public-API exposure

Exported function in the root package `straw` of module `git.kwilabs.net/straw/straw-monorepo/sdks/go` — published, and **present in the released `sdks/go/v0.5.0` tag**.

Deletion **is** a breaking change for anyone pinned to `v0.5.0`. `COMPATIBILITY.md`: "the published `sdks/go` tag is the only contract external workers pin."

More than a signature removal, though. The unexported `callerHTTPClient` field exists *solely* to implement the documented precedence, and `WithTimeout` reads it to decide whether to build its own client. Deleting the option leaves that flag permanently false and the guard in `WithTimeout` dead — so the change would also require editing `API.md` and the changelog to withdraw a guarantee the SDK currently publishes. The issue's "keep `NewClient` and the rest of the public client surface unchanged" cannot be honoured: the surface's documented behaviour changes.

Classification: this is **neither** "unused helper nobody can use meaningfully" **nor** "unused because we never documented it". It is documented, tested, released API that happens to have no in-repo production caller — and it is the only public seam for supplying a custom `*http.Client` (custom transport, mTLS, proxy, connection pooling, TLS configuration), because the field is unexported and `NewClient` is the only constructor. Removing it is an API reduction with no replacement.

## Redundancy check

Searched by domain concept, not the issue's wording: "how does a caller control the HTTP client / transport used by the REST client".

- `grep -rn "WithHTTPClient"` — declaration, test, `API.md`, `CHANGELOG.md`, audit note.
- `grep -rn "callerHTTPClient"` — field declaration, set in the option, read in `WithTimeout`. No other mechanism.
- `grep -rn "^func New.*Client" --include=*.go sdks/go/` — no alternative constructor.

The cleanup is **not already done**, and there is no redundant implementation to point at: `WithHTTPClient` is the *only* way to inject a transport. That absence of a substitute is precisely why this is not a safe delete.

## Prior-rejection check

`.out-of-scope/` **did not exist** in this repo as of 2026-12-04 (confirmed by `ls`). Nothing to match against — this is the issue that caused the directory to be created.

Created during this pass: `.out-of-scope/unused-public-sdk-api.md`, concept "Removing public SDK API that has no in-repo caller". It records the decision, the reason, and #280 as the first prior request, so a future unused-symbol sweep surfaces the prior decision instead of re-litigating it. The file deliberately cross-references #281 as the counter-example that *was* actioned, so the two decisions read as one coherent policy rather than a contradiction.

## Reasoning

The verification failed on the issue's own terms: it asserts no test constructs a client with the option, and a dedicated two-case regression test does exactly that. Beyond the false premise, the symbol is released public API in the only shipped SDK tag, it is the sole transport-injection seam with the underlying field unexported and no alternative constructor, and removing it would retract a precedence rule documented in both `API.md` and the changelog. The standing directive not to chase backwards-compatibility does not rescue the request — that directive is about not building shims and deprecation layers, not about deleting documented public API because a grep came back empty. Even granting a clean break, one would not remove the only way to configure a transport without offering a replacement.

## Risks and blockers

- **Reopening cost:** if the maintainer genuinely wants to shrink the public REST-client surface, this is real work — `API.md`, `CHANGELOG.md`, the regression test, and the now-dead `callerHTTPClient` guard all move together. It should be framed as an API reduction, not a cleanup, and the comment says so explicitly and invites a reopen.
- **Policy tension, surfaced not decided:** `COMPATIBILITY.md` permits incompatible pre-1.0 minors with a changelog entry, and the working agreement permits clean breaks. That policy *would* allow this deletion. The recommendation rests on the false premise and the lost capability, not on a backwards-compatibility principle — stated plainly so the maintainer can overrule it on the merits.
- **No test fallout risk:** nothing to break; the risk is entirely in what gets removed.
- **Blocker for any agent:** none — this is a decision, not a task.

## Draft agent brief

None. `wontfix` does not take an agent brief. The tracker comment carries the evidence, the policy reasoning, the explicit invitation to reopen with a different framing, and a pointer to `.out-of-scope/unused-public-sdk-api.md`.

## Applied 2026-12-04

Label: needs-triage -> wontfix  (verified via GET: `['area/sdk-go', 'kind/cleanup', 'wontfix']`)
Comment posted: yes — wontfix explanation: premise fails (dedicated regression test, `API.md` + changelog documentation), symbol present in released `sdks/go/v0.5.0`, only transport-injection seam; links `.out-of-scope/unused-public-sdk-api.md`; invites reopen under an "API reduction" framing.
Closed: yes — `fj issue close 280 -w "…"` with a one-line reason summarising the same four grounds.
Verified label list after write: `#280 | closed | ['area/sdk-go', 'kind/cleanup', 'wontfix']` — `needs-triage` confirmed absent. Comment count 2 (triage comment + the close explanation `fj` posts automatically with `-w`).

Mechanics: comment via `fj issue comment 280 --body-file`, then `fj issue edit 280 labels --rm needs-triage --add wontfix`, then `fj issue close 280 -w "…"`. All verified by a subsequent `GET /api/v1/repos/straw/straw-monorepo/issues/280`.