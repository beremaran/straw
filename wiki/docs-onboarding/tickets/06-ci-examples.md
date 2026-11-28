# 06: CI executes the shipped examples; CI descriptions tell the truth

**What to build:** Documented examples cannot rot: the stack CI job runs the shipped curl and CLI examples
against the booted Compose stack, and the documentation's description of CI (job list, what `ok` aggregates,
what the stack job does) matches the workflow file exactly.

**Blocked by:** None (can start immediately).

**Status:** ready-for-agent

Context pointers: user decision 2026-11-28 (guardrail: CI runs the shipped examples); audit defect D5 and
§4.2/§4.1 in [../../docs-audit-2026-11-28.md](../../docs-audit-2026-11-28.md) (stack job ports 14222/18222/
18080/19090; `ok` needs `[libraries, server]` only); the 2026-11-27 decision that `stack` stays advisory
until it proves stable on a live runner (see `wiki/sprint-2026-11-improvements.md` Follow-ups) — **do not
promote `stack` into `ok`'s aggregation** in this ticket.

Changes:

1. **`scripts/ci/stack-smoke.sh`:** after the existing REST + CONNECT assertions, execute the shipped
   examples against the running stack: `server/examples/curl/request.sh` and `server/examples/cli/request.sh`
   (the latter builds the CLI from `server/`). Read each example's env/argument conventions and point them at
   the stack's ports without breaking their documented default invocation (the examples must still work the
   way `server/examples/README.md` documents them). Go and Python examples stay compile/syntax-checked (out
   of scope).
2. **`server/Makefile` `scripts-check`:** fix the multi-operand `bash -n` trap (currently only the first
   operand is syntax-checked) — loop over the files.
3. **CI descriptions (the docs side of D5):**
   - root `README.md` CI section: three jobs list `.forgejo/**` (not "both jobs"); state precisely that `ok`
     aggregates `libraries` + `server` and that `stack` is advisory (not aggregated) pending live-runner
     stability; describe the stack job as building the local Compose stack and running the REST, CONNECT, and
     shipped-example requests.
   - `server/docs/public/test-strategy.md`: the `ok` job sentence ("aggregates the jobs that ran" → the
     precise aggregation) and the stack job's step list to match the extended smoke script.
4. **`.forgejo/workflows/ci.yml`:** only if the extended smoke script needs job env or timeout changes;
   otherwise leave it untouched.

- [ ] Local Docker run of `scripts/ci/stack-smoke.sh` passes with both examples executing
      (Docker 29.8.2 on this box; export PATH="$HOME/.local/bin:$PATH")
- [ ] Mutation test: temporarily break an example → job fails → restore
- [ ] `bash -n` now genuinely checks every listed script (verify by mutation or by reading the loop)
- [ ] README + test-strategy descriptions match `ci.yml` and the smoke script line for line (audit §4.2 style)
- [ ] `make docs-links` green; one commit in the worktree, reported with SHA
- [ ] If no Forgejo runner is reachable, record that CI acceptance is pending a live run (chief logs it in the wiki)
