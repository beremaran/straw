# Issue tracker: Forgejo (fj CLI)

Issues and specs for this repo live in the Forgejo instance at `git.kwilabs.net`
(repo `straw/straw-monorepo`, remote `origin`). All operations go through the `fj` CLI,
run from inside a clone (`fj` infers the repo from `git remote`).

Generic `fj` usage, the REST API token location, and verified `fj` quirks live in the
user's global agent directives (`~/AGENTS.md`, Forgejo section). This file holds only
what is specific to this repo.

## Labels

Labels are managed via the Forgejo REST API: the `fj` CLI has no label subcommand.

- List: `GET https://git.kwilabs.net/api/v1/repos/straw/straw-monorepo/labels`
- Create: `POST https://git.kwilabs.net/api/v1/repos/straw/straw-monorepo/labels` with JSON body `{"name": "...", "color": "..."}`.

## Conventions

- **Create an issue**: blank issues are disabled here — pass `--template feature_request`.
- **Blocking**: Forgejo issue dependencies are the canonical UI-visible representation
  (`fj issue depend add <child> <blocker>`). A ticket is unblocked when every dependency
  is closed. Fallback where dependencies are unavailable: a `Blocked by: #<n>, #<n>` line
  at the top of the child body.

## Pull requests as a triage surface

**PRs as a request surface: no.** _(Set to `yes` if this repo treats external PRs as feature requests; `/triage` reads this flag.)_

This repo is trunk-based: work lands by direct push to `main`, and the working agreement in the root
`AGENTS.md` says not to open feature branches or pull requests. Forgejo PRs exist technically but are not a workflow here.

## When a skill says "publish to the issue tracker"

Create a Forgejo issue with `fj issue create --template feature_request`.

## When a skill says "fetch the relevant ticket"

Read it as in the global `fj` usage notes: `fj issue view <n>` for title + body, its
`comments` subcommand for comment bodies.

## Wayfinding operations

Used by `/wayfinder`. The **map** is a single issue with **child** issues as tickets.

- **Map**: a single issue labelled `wayfinder:map`, holding the Notes / Decisions-so-far / Fog body.
  Create it with `fj issue create`, then apply the label (create the label via the API first if missing).
- **Child ticket**: an issue with `Part of #<map>` at the top of its body, plus a task-list entry in the map body.
  Labels: `wayfinder:<type>` (`research`/`prototype`/`grilling`/`task`). Once claimed, the ticket is assigned to the driving dev.
- **Blocking**: see **Blocking** under Conventions.
- **Frontier query**: list the map's open children (the task-list set from the map body), drop any with an open blocker or an assignee; first in map order wins.
- **Claim**: `fj issue assign <n> beremaran`, the session's first write.
- **Resolve**: `fj issue comment <n> "<answer>"`, then `fj issue close <n> -w "resolved"`, then append a context pointer (gist + link) to the map's Decisions-so-far.
