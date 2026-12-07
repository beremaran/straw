# Removing public SDK API that has no in-repo caller

This project does not remove exported, documented public SDK API on the grounds that
nothing inside the monorepo calls it.

## Why this is out of scope

The published SDK tag is the contract external workers pin. A symbol being unused in
`server/`, in the examples, or in the SDK's own runtime says nothing about whether an
external consumer depends on it: the server tracks the SDK at `main` through the Go
workspace, while tagged external workers track a released tag. In-repo usage is therefore
not evidence of public value, and its absence is not evidence of deadness.

The question a cleanup request has to answer is not "does anything in this repo call it"
but "is this a capability with no replacement". Two checks decide it:

- **Is the symbol reachable another way?** If the underlying field is unexported and there
  is no alternative constructor, removing the symbol strictly reduces what a consumer can
  do. That is an API reduction, not a cleanup.
- **Is it documented?** A symbol described in the SDK's `API.md`, its `CHANGELOG.md`, or
  end-user documentation is a published commitment. Deleting the code means retracting the
  documentation and the changelogged behaviour alongside it.

Removing genuinely unused surface is still welcome — but only when the symbol has never
shipped in a released tag, or when it is internal to the repository. Check the released
tags before arguing from "unused". A symbol added to `main` after the last SDK tag is free
to delete, and that single check is what separates a cleanup from an API break. See #281,
which was actioned on exactly that distinction.

Pre-1.0 policy does not override this. `COMPATIBILITY.md` permits incompatible minor
releases when the release notes identify the change, and the working agreement is not to
chase backwards-compatibility. But that is permission to break a contract *deliberately*,
with a changelog entry and a migration path — not a licence to delete documented public API
because a grep came back empty.

## Prior requests

- #280: "[Cleanup]: Remove unused WithHTTPClient client option" — rejected 2026-12-04.
  The request's premise did not hold. The option has a dedicated regression test covering
  both option orderings, its precedence over the timeout option is documented in the SDK's
  API boundary doc and its changelog, and it is the only public seam for supplying a custom
  `*http.Client` — `Client.httpClient` is unexported and `NewClient` is the only exported
  constructor. It is present in the released `sdks/go/v0.5.0` tag, so deletion would break
  tagged consumers and retract documented behaviour.