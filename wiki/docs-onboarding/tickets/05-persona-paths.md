# 05: persona front doors and the docs router

**What to build:** Three onboarding paths, each taking its reader to first success, plus a router that makes
every page in the manual reachable. This is the new onboarding content the restructure was built for.

**Blocked by:** 04 (manual move).

**Status:** ready-for-agent

Context pointers: IA map in [../spec.md](../spec.md); the product-boundary text ("What Straw does / does not
do") currently in `docs/index.md` (moved by 04) is the seed for the router's boundary section; the
verified-accurate deep pages are the audit's "solid" rows in
[../../docs-audit-2026-11-28.md](../../docs-audit-2026-11-28.md) §1 — link into them, do not restate them;
doc style: `server/.agents/skills/update-straw-documentation/SKILL.md` (task-oriented, explicit
prerequisites, no placeholder behavior the repo doesn't ship).

Pages:

1. **`docs/index.md` (rewrite):** the router — product boundary (absorb from the moved front page), a
   "Start here" with the three persona paths, and a full manual map listing **every** page (nothing orphaned:
   cli, proxy-ingress, egress-worker, admin-api, receipts, object-storage-receipts, test-strategy,
   documentation-policy, all four ADRs included).
2. **`docs/end-users/index.md` (new):** choose an interface — a short comparison of REST request API,
   forward-proxy/CONNECT ingress, Go SDK, Python SDK, and CLI (when to use which; all point at existing
   pages), then the first-success goal: quickstart → first request.
3. **`docs/operators/index.md` (new):** the operator path — install → deploy (local stack / production
   example, linking `server/deploy/local/README.md` and `server/deploy/production/README.md`) → configure →
   secure → monitor (link `deploy/monitoring/prometheus-alerts.yml` via operations.md) → administer at
   runtime → upgrade (link COMPATIBILITY.md + root README Releases). First-success goal: a deployed,
   monitored, secured stack.
4. **`docs/developers/index.md` (new):** the developer path — clone → toolchain (link development.md
   setup) → run the checks → make a first change → the cross-project contract-change flow (link the
   development.md section + COMPATIBILITY.md) → release. Link the ADRs (`decisions/`), `test-strategy.md`,
   and `documentation-policy.md`.
5. **Root `README.md`:** a Documentation section (or top-of-file pointer) to `docs/index.md` as the manual's
   front door.

- [ ] Every page under `docs/` is reachable from `docs/index.md` (no orphans; verify by grep)
- [ ] Each persona path page names its first-success outcome in its first lines
- [ ] No restatement of deep-page content — paths link, they don't duplicate
- [ ] `make docs-links` green; one commit in the worktree, reported with SHA
