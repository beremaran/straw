# Issue tracker: Forgejo (fj CLI)

Issues and specs for this repo live in the Forgejo instance at `git.kwilabs.net`
(repo `straw/straw-monorepo`, remote `origin`). All operations go through the `fj` CLI,
run from inside a clone (`fj` infers the repo from `git remote`).

Labels are managed via the Forgejo REST API: the `fj` CLI has no label subcommand.

## Authentication for the REST API

The `fj` CLI stores one token per host in its config file. Read it and pass it as `Authorization: token <TOKEN>`:

- **macOS**: `~/Library/Application Support/forgejo-cli.forgejo-cli/keys.json` → `.hosts["git.kwilabs.net"].token`
- **Linux**: `<TODO — unverified; expected at $XDG_DATA_HOME (default ~/.local/share)/forgejo-cli.forgejo-cli/keys.json, same JSON shape>`

```sh
FJ_KEYS="$HOME/Library/Application Support/forgejo-cli.forgejo-cli/keys.json"  # macOS path; on Linux see above
TOKEN=$(python3 -c "import json,sys;print(json.load(open(sys.argv[1]))['hosts']['git.kwilabs.net']['token'])" "$FJ_KEYS")
```

## Conventions

- **Create an issue**: `fj issue create "Title" --body "..."` (or `--body-file <file>` for long bodies).
  If the repo disables blank issues, pass `--template <name>` or `--no-template`.
- **Read an issue**: `fj issue view <n>` (title + body); `fj issue view <n> comments` lists comment bodies —
  the default `view` does not show them.
- **List / search issues**: `fj issue search [query] -s open|closed|all --all`, with `-l <labels>`,
  `-a <assignee>`, `-c <creator>` filters.
- **Comment on an issue**: `fj issue comment <n> "..."` (or `--body-file`).
- **Edit title / body**: `fj issue edit <n> title "..."` / `fj issue edit <n> body "..."`.
- **Assign**: `fj issue assign <n> <user>`; unassign with `fj issue unassign`.
- **Close**: `fj issue close <n> -w "explanation"` (leaves the comment before closing).
- **Labels — apply / remove**: `fj issue edit <n> labels --add "<label>"` / `--rm "<label>"`.
  `--add` fails if the label does not exist yet: create it via the API first, then add.
- **Labels — list / create (API)**:
  - List: `GET https://git.kwilabs.net/api/v1/repos/straw/straw-monorepo/labels`
  - Create: `POST https://git.kwilabs.net/api/v1/repos/straw/straw-monorepo/labels` with JSON body `{"name": "...", "color": "..."}`.
  - Apply via API (when `fj` is unavailable): `POST .../repos/straw/straw-monorepo/issues/<n>/labels` with `{"labels": ["a", "b"]}` replaces the set. Verified: the `labels` field on `PATCH .../issues/<n>` is silently ignored.
- **Blocking**: Forgejo issue dependencies, the canonical UI-visible representation.
  Add an edge with `fj issue depend add <child> <blocker>` (or from the blocker's side,
  `fj issue block add <blocker> <child>`). Inspect with `fj issue depend list <n>`.
  A ticket is unblocked when every dependency is closed.
  Fallback where dependencies are unavailable: a `Blocked by: #<n>, #<n>` line at the top of the child body.

## Known fj quirks (verified)

- `fj issue edit <n> labels --add` fails on a label that does not exist — create it via the API first, then add.
- `fj issue view <n>` shows no comment bodies; read them with `GET /api/v1/repos/straw/straw-monorepo/issues/<n>/comments`.
- `fj issue search -l <label>` with a label that does not exist returns every issue (a false count). Check the label exists before trusting the count.
- With a YAML template, `fj issue create --template <name> --body-file <file>` expects the generated *form* format — textareas as `~~~~~ markdown … ~~~~~` blocks, checkbox lines verbatim including `(required)` — not the final rendered markdown; anything else fails with "unexpected content on line N / modified content". Capture the form by running create without a body under an `EDITOR` that copies its argument file and exits nonzero (aborts, no issue created), then fill only the entry fields.

## Pull requests as a triage surface

**PRs as a request surface: no.** _(Set to `yes` if this repo treats external PRs as feature requests; `/triage` reads this flag.)_

This repo is trunk-based: work lands by direct push to `main`, and the working agreement in the root
`AGENTS.md` says not to open feature branches or pull requests. Forgejo PRs exist technically but are not a workflow here.

## When a skill says "publish to the issue tracker"

Create a Forgejo issue with `fj issue create`.

## When a skill says "fetch the relevant ticket"

Read it as in **Read an issue** above.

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
