# 04: move the manual into the top-level docs/ tree

**What to build:** The manual lives at `docs/` organized by persona; `server/docs` is gone; every link in the
repository resolves; the code↔docs contract check passes against the new paths. One atomic commit
(expand–contract) so `main` is never left with dangling references.

**Blocked by:** 01 (rot fixes), 02 (developer entry), 03 (end-user fixes) — content must be settled before the move.

**Status:** ready-for-agent

Context pointers: the IA map is in [../spec.md](../spec.md) (Solution section — it is the contract for this
ticket); audit §3.5/§4.4 in [../../docs-audit-2026-11-28.md](../../docs-audit-2026-11-28.md);
`server/scripts/verify-public-surface.py` is the code↔docs contract check that must keep passing.

Move map (git mv, then rewrite relative links in the moved files):

| From (`server/docs/public/`) | To |
| --- | --- |
| `index.md` | `docs/index.md` (first version of the router; ticket 05 rewrites it) |
| `architecture.md` | `docs/architecture.md` |
| `quickstart.md`, `proxy-ingress.md`, `cli.md`, `sdk-go.md`, `sdk-python.md` | `docs/end-users/` |
| `api/requests.md` | `docs/end-users/request-api.md` |
| `api/receipts.md` | `docs/end-users/receipts.md` |
| `egress_worker.md` | `docs/end-users/egress-worker.md` |
| `installation.md`, `configuration.md`, `operations.md`, `security.md`, `runtime-administration.md` | `docs/operators/` |
| `api/admin.md` | `docs/operators/admin-api.md` |
| `object-storage-receipts.md` | `docs/operators/object-storage-receipts.md` |
| `development.md`, `test-strategy.md`, `documentation-policy.md` | `docs/developers/` |
| `server/docs/decisions/000*.md` | `docs/developers/decisions/` |

Also in the same commit:

- Rewrite intra-manual relative links (cross-page links and cross-file anchors) in all moved files.
- Update every inbound reference. Verified complete list as of `f52a747e`
  (`grep -rn "docs/public" --include=*.md --include=*.py --include=*.sh --include=*.yml`):

  | File | What to update |
  | --- | --- |
  | `SECURITY.md:27` | link → `docs/operators/security.md` |
  | `server/README.md:71-76,87` | 8 links to their new locations |
  | `server/CHANGELOG.md:111` | link → `docs/operators/operations.md#roll-out-upstream-proxy-pools` (pointer fix only — do not rewrite the historical prose; `:68` is an inline-code mention, not a link — leave it) |
  | `server/ROADMAP.md:24` | link → `docs/operators/installation.md#release-checklist` |
  | `server/examples/README.md:13` | link → `docs/operators/object-storage-receipts.md` |
  | `server/CONTRIBUTING.md:3` | pointer → `docs/developers/development.md` |
  | `server/AGENTS.md:11-14,24` | 5 references → new locations |
  | `server/.agents/skills/update-straw-documentation/SKILL.md` | description line + IA section → new locations |
  | `server/scripts/verify-public-surface.py:8` | docs scan path → new `docs/**` layout |
  | `server/deploy/production/README.md:13` | link → `docs/operators/operations.md#deploy` |
  | `scripts/ci/stack-smoke.sh:87` | comment path → `docs/end-users/request-api.md` |
  | `CONTRIBUTING.md` (root, added by ticket 02) | 4 links + the `docs/public` code-span mention → new locations |

  No other file references `docs/public` (verified: root `README.md`, `COMPATIBILITY.md`, and
  `.forgejo/ISSUE_TEMPLATE/documentation.yml` do not — skip them).
- `server/scripts/verify-public-surface.py`: point its docs scan at the new `docs/**` layout (it must still
  verify config fields, routes, metrics, and flags against the moved pages).
- Delete the now-empty `server/docs` tree.
- Preserve `slug:` front matter on all moved pages unchanged.

- [ ] `find server/docs` returns nothing; `git status` clean in the worktree
- [ ] `make docs-links` green (this is the gate that the whole rewire is correct)
- [ ] `make -C server check` green (public-surface check against the new paths)
- [ ] root `make check` green
- [ ] No page content changed beyond link rewrites (diff review: moves + link lines only)
- [ ] One commit in the worktree, reported with SHA
