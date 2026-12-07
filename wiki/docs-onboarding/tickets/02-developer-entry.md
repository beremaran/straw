# 02: developer entry point and workflow reconciliation

**What to build:** A developer's journey has one front door (root CONTRIBUTING.md) and a contributor handbook
that matches how this repository actually works: trunk-based direct push, the real toolchain pin, and the
full cross-project contract-change flow on one page.

**Blocked by:** None (can start immediately).

**Status:** ready-for-agent

Context pointers: spec [../spec.md](../spec.md) (Implementation Decisions: "Trunk-based development is the
documented workflow"); audit defects D7, D13 and journey §2.3 in
[../../docs-audit-2026-11-28.md](../../docs-audit-2026-11-28.md); the cross-project flow facts live in root
`AGENTS.md`, root `README.md` (How the parts connect / Releases), and `COMPATIBILITY.md`; current handbook:
`server/docs/public/development.md` (its checklist sections are verified accurate — keep them); doc style:
`server/.agents/skills/update-straw-documentation/SKILL.md`. User decision 2026-11-28: **trunk-based wins**.

Changes:

1. **New root `CONTRIBUTING.md`:** short front door — what the repo is (one line + repo-map pointer), the
   three paths (end user → docs manual; operator → operations; developer → `server/docs/public/development.md`
   — current path; ticket 04 rewrites this pointer), and the working agreement in a few bullets (trunk-based
   commit+push to main, `make check`, changelog entries for behavior changes, never edit generated files,
   report vulnerabilities via `SECURITY.md`).
2. **Rewrite `server/docs/public/development.md`:**
   - Setup: the canonical toolchain pin is `.tool-versions` (list the pinned tools: go 1.26.5, uv, buf 1.50.0,
     protoc 33.5, protoc-gen-go 1.36.10, golangci-lint 2.12.2) and `.python-version` (3.13); note that
     module-level `go` directives differ (server 1.26.5; bindings/go and sdks/go 1.25.0) and the workspace
     builds with the `.tool-versions` toolchain; note the `PATH` requirement (`~/.local/bin`) for local
     installs of buf/protoc/golangci-lint/uv.
   - Workflow: **trunk-based** — commit and push directly to `main`, no feature branches or pull requests
     (root `AGENTS.md` is canonical); PRs remain an optional mechanism for out-of-tree changes. Keep the
     existing pre-commit checklist (root `make check`, `make production-deploy-check` for deploy changes,
     `uv run ruff format .` for Python) — it is verified accurate.
   - **New cross-project section:** edit `proto/` → `make generate` → commit regenerated bindings in the same
     commit (never edit generated files) → update `COMPATIBILITY.md` → `make published-deps-check` before
     releasing; release ordering bindings → sdks → server; tag scheme `<project-path>/v<version>`.
3. **`.forgejo/pull_request_template.md`:** rewrite to match — state that the default is direct push to main
   (see CONTRIBUTING.md) and reframe the checklist as a self-check for any commit (checks green, changelog,
   docs updated).

- [ ] No remaining contradiction between development.md, the PR template, and root AGENTS.md (D7 gone)
- [ ] Setup names `.tool-versions`, buf, and protoc (D13 gone); the three `go` directives are explained
- [ ] The full proto→bindings→SDK→server flow appears on one page, consistent with root README + COMPATIBILITY
- [ ] Verified-accurate content from the old development.md is preserved, not lost
- [ ] `make docs-links` green; one commit in the worktree, reported with SHA
