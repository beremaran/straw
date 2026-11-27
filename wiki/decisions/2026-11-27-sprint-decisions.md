# Decisions — 2026-11-27 (sprint kickoff)

User decisions, 2026-11-27, for the sprint addressing the review defects:

1. **Wiki lives inside the repo** at `wiki/` (pushed to the forge). Chosen over sibling folder or `~/.agents`.
2. **Delivery: merge to main + push.** No PRs (repo history is PR-based, but gh does not speak Forgejo and no
   token was provided). Each workstream is merged to local main and pushed as a small verifiable unit.
   Note: `main` was protected at kickoff (direct push rejected 2026-11-27); the user removed the protection rule
   the same day, so direct pushes work again. The wiki commit landed on main as `ffb602a3`.
3. **Branch pruning: full, including unmerged.** Delete merged branches (local + origin) and unmerged
   agent-workflow branches on origin (`t3/*`, `haiku/pr-*`, `drain/*`, `tmp/*`, `worktree-wf_*`).
   Safety precondition verified at kickoff: `GET /api/v1/repos/straw/straw-monorepo/pulls?state=open` → `[]`
   (no open PRs, so no branch is a PR head).
4. **Releases skipped this round.** No tags will be pushed (a tag triggers registry publication). The COMPATIBILITY.md
   fix therefore targets the current released state (server/v0.3.1, sdks/go/v0.5.0, sdks/python/v0.2.1,
   bindings/go/v0.5.1, bindings/python/v0.4.0). Cutting server 0.4.x + sdks/python 0.3.0 remains an open follow-up.

## Environment facts (verified 2026-11-27)

- Local toolchain: go 1.26.5 (/usr/local/go), uv 0.13.9, Docker 29.8.2, buf/protoc/protoc-gen-go/golangci-lint in
  `~/.local/bin`; SSH to git.kwilabs.net:2222 works (`ls-remote` OK).
- Import-leftover remotes `harvester-destination` (ssh://git@git.kwilabs.net:2222/straw/harvester.git) and
  `playwright-destination` (ssh://git@git.kwilabs.net:2222/straw/playwright_stealth.git) are scheduled for removal;
  URLs recorded here for reversibility. Stale remote-tracking refs exist for deleted remotes: `source/`,
  `straw-research/`, `migration/`.
- `server/integration/` is untracked (dead dir, stale `.pyc` only) — disk cleanup, not a commit.

## Traps learned (retro of W5, 2026-11-27)

- **Stray empty `/tmp/.git` dir** (root cause found by the W5 retro): Go's buildvcs root walk
  matches only `.git` *directories*, so a git *worktree* under /tmp (whose `.git` is a file)
  resolves upward to /tmp; with an empty `/tmp/.git` present, `go build`/`go test` fail with
  `error obtaining VCS status: exit status 128`. Hit by three sessions (W2, W3, W5).
  **Deleted 2026-11-27 (verified empty).** If the error recurs: `rmdir /tmp/.git` and check
  what recreated it. `go run` is unaffected (AutoVCS off).
- **`check-generated` ordering trap**: it compares regenerated bindings against HEAD, so after a
  proto change the regenerated files must be *committed before* `make check` passes. A one-line
  diagnostic hint on the failure path was added to the root Makefile (2026-11-27).
- **Throwaway Go programs**: the repo root is not a Go module — put scratch programs inside an
  existing workspace module (e.g. `bindings/go/`) to `go run` them.
