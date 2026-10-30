# Documentation policy

Public pages document shipped behavior and use consistent terms: Control, Egress worker, deployment, runtime snapshot,
receipt, and trust boundary.

`owners.json` is the single record of page ownership. It holds the owner, the last review date, and at least one
tested command for every page under `docs/public`, so pages themselves carry no ownership or review metadata in their
prose. `make doc-ownership-check` rejects an unowned or unlisted page, missing command evidence, or a feedback route that is
not the repository's new-issue template. `make doc-review-check` also rejects a review older than the cycle recorded in
the manifest. CI runs it every month, so a stale page shows as a failed scheduled run, not as a failed pull request.

API, configuration, and security pages require runtime or security-owner review; deployment and operations pages
require an operator review. Runnable examples state prerequisites, expected output, and cleanup, and public-surface
changes update the changelog and compatibility policy. `public-surface-check` verifies both source-declared names and
selected semantic anchors for high-risk API, security, deployment, operations, and integration contracts. Run
`make docs-check` and `make doc-ownership-check`, plus the
applicable examples. A quarterly sweep re-verifies owners, dates, links, commands,
defaults, limits, failure behavior, and security boundaries.

Report a problem through the [documentation issue template](https://git.kwilabs.net/straw/straw-monorepo/issues/new?template=.forgejo%2FISSUE_TEMPLATE%2Fdocumentation.yml)
and name the page.

No analytics are collected today. If privacy-compatible analytics are added, this page must first document purpose,
retention, collection, and opt-out; only failed searches, setup exits, and aggregated themes may guide new maintained
recipes.
