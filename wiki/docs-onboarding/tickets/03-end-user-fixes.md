# 03: end-user interface discoverability and SDK split

**What to build:** Every shipped interface (REST, forward-proxy, Go SDK, Python SDK, CLI) is reachable from
the quickstart, the SDK guide is split per language and names only real versions, and the two orphaned API
reference pages get inbound links from the workflow pages that describe the same surface.

**Blocked by:** None (can start immediately).

**Status:** ready-for-agent

Context pointers: spec [../spec.md](../spec.md); audit defect D2 and §2.1/§3.1 in
[../../docs-audit-2026-11-28.md](../../docs-audit-2026-11-28.md); the verified field list is
`sdks/go/types.go:195-202` (per audit); doc style: `server/.agents/skills/update-straw-documentation/SKILL.md`.
All changes in place under `server/docs/public/` (ticket 04 moves them to `docs/end-users/`).

Changes:

1. **Split `server/docs/public/sdk.md` into `sdk-go.md` + `sdk-python.md`** (delete `sdk.md`): divide the
   existing content along its Go/Python sections; each page stands alone with its own install, examples,
   options, and links. **D2:** remove the "The exact `v0.4.0` Go tag …" sentence — the fields shown are
   supported as of `v0.5.0` on the `git.kwilabs.net` module path (verified in `sdks/go/types.go`); pre-v0.5.0
   legacy `github.com/beremaran/straw-*` paths are historical and covered by the root README's install note —
   link there, don't restate. Python page: v0.2.1 released, 0.3.0 unreleased — keep the released-version
   framing (matrix is release-based).
2. **`server/docs/public/quickstart.md`:** the "try the CLI and SDKs" next-steps link must reach the CLI
   (`cli.md`) and both SDK pages, not just `sdk.md`.
3. **Inbound links for the orphans:** `runtime-administration.md` links `api/admin.md` (the REST reference for
   the same surface); `object-storage-receipts.md` links `api/receipts.md` (the REST reference for receipt
   endpoints). One link each, placed where the workflow is described.

- [ ] `grep -r "v0.4.0" server/docs/public/` returns nothing as an install target
- [ ] From quickstart.md, all five interfaces are one link away
- [ ] `api/admin.md` and `api/receipts.md` each have ≥1 inbound link from a workflow page
- [ ] `sdk-go.md`/`sdk-python.md` contain all content of the old `sdk.md` (split, not trimmed);
      `egress_worker.md#custom-workers` cross-links updated to the right new page
- [ ] `make docs-links` green; one commit in the worktree, reported with SHA
