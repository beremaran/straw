# 01: rot fixes (first-run commands and stale claims)

**What to build:** The five audited defects that break a copy-pasted command or contradict the code are fixed
in place, so the pages a newcomer opens first are trustworthy. Docs-only; old paths (ticket 04 moves them).

**Blocked by:** None (can start immediately).

**Status:** ready-for-agent

Context pointers: spec [../spec.md](../spec.md); audit defects D1, D3, D4, D6, D9 in
[../../docs-audit-2026-11-28.md](../../docs-audit-2026-11-28.md) §3.1 (each defect names the exact file:line);
doc style: `server/.agents/skills/update-straw-documentation/SKILL.md`.

Fixes (no other page is touched):

1. **D1 — `server/docs/public/cli.md:6`:** the build command must work as written. Build from `server/`
   (`cd straw-monorepo/server` first, then `go build -o ./bin/straw ./cmd/straw`), matching
   `server/examples/cli/request.sh`.
2. **D3 — `server/deploy/local/README.md:5-7,18`:** `make dev` / `make down` run from `server/`, not the
   repository root (the root Makefile has neither target). Match quickstart.md's wording.
3. **D4 — `COMPATIBILITY.md:75`:** "adapts all 79 profile definitions" → "adapts 76 profile definitions from
   `tls-client` v1.15.1" (the section's own list and `MappedTLSClients` both contain exactly 76).
4. **D6 — `COMPATIBILITY.md` matrix note:** state the truth as of this commit — sdks/go v0.5.0 pins
   bindings/go v0.5.0; bindings/go v0.5.1 is the canonical no-code re-release of the same content; the pin
   bump rides the next sdks/go release. Docs only; do NOT change any `go.mod`.
5. **D10 — release process note:** in COMPATIBILITY.md's release guidance and the root README's Releases
   section, one line: cutting a project's tag updates the supported matrix in the same commit.
6. **D9 — `proto/README.md:13-14`:** remove the duplicated sentence.

- [ ] Each fix matches the audit's "Verified-OK" spot checks where the audit verified the correct side
- [ ] `make docs-links` green (export PATH="$HOME/.local/bin:$PATH")
- [ ] No file outside the list above is modified; no go.mod, Makefile, or CI change
- [ ] One commit in the worktree, reported with SHA
