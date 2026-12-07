# Triage

Records of triage passes over `straw/straw-monorepo` on Forgejo. Each pass is a dated batch; each issue gets
its own report page under the batch directory. Sources (issue threads, verification commands) are cited, not
copied.

## Passes

- [2026-12-04: the `needs-triage` backlog](2026-12-04.md) — first full triage of the cleanup backlog: 15 issues,
  six area workers. Seven closed, eight moved on.

## Standing facts about this repo's triage surface

As of 2026-12-04:

- `.out-of-scope/` **did not exist** before the 2026-12-04 pass. Worker sdk-go-C created it mid-pass for #280's
  rejection (`unused-public-sdk-api.md`), so the triage skill's prior-rejection check now has something to read.
  It has no README saying what belongs in it or what shape an entry takes; that is worth writing deliberately
  rather than leaving the next rejection to improvise.
- All five state labels and the `area/*`, `kind/*`, `security` labels exist. Label IDs at that date:
  `needs-triage` 7095, `needs-info` 7096, `ready-for-agent` 7097, `ready-for-human` 7098, `wontfix` 7099.
  **Filter by label name, not these IDs** — see the note below.
- External PRs are **not** a request surface here: the repo is trunk-based with direct pushes to `main`. See
  [`docs/agents/issue-tracker.md`](../../docs/agents/issue-tracker.md).
- Triage decisions belong in the tracker and here, not in source. Workers on the 2026-12-04 pass were barred from
  editing source, `GLOSSARY.md`, or ADRs; the only files they wrote were reports under `wiki/triage/` and the one
  `.out-of-scope/` entry.

## Forgejo and `fj` quirks

These live in the user's global agent directives (`~/AGENTS.md`, Forgejo section), per the ownership rule in
[`docs/agents/issue-tracker.md`](../../docs/agents/issue-tracker.md): generic tracker behaviour is recorded once,
globally, and repo files hold only what is specific to this repo. This page deliberately does not restate them.

The ones that cost a worker real time on the 2026-12-04 pass, for orientation only — read the global notes for the
authoritative form:

- The issue-list `labels` parameter takes **names, not numeric IDs**; an ID is silently ignored and every open
  issue comes back. On this repo that measured 15 against 18.
- `fj issue close -w "<reason>"` posts the reason as a **comment body**, so a required disclaimer has to be inside
  the `-w` string.
- `GET .../comments/<id>` is a 405; read comment bodies from the list endpoint.

Each of these is recorded on the [batch page](2026-12-04.md) under Environment observations, with what it cost.