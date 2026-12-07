# Verification strategy

## Automated checks

The [CI workflow](../../.forgejo/workflows/ci.yml) runs on every push to `main` and every pull request. Its check
jobs each carry a path filter and skip when none of their listed paths changed, so a change to one project does not
re-check the others; a change to the workflow file itself runs every job. The `libraries` job runs
`make check-libraries` and the supported Python version checks. The `server` job runs `make -C server check`,
`make -C server fuzz-smoke`, `make -C sdks/go fuzz-smoke`, and `make -C server production-deploy-check`. The `stack`
job builds and boots the local Compose stack, waits for the control health endpoint and a registered egress worker,
then runs one request through the REST API, one CONNECT through the forward-proxy ingress, and the shipped curl and
CLI examples from [`server/examples`](../../server/examples/README.md); it always tears the stack down, including on
failure. The `ok` job aggregates the `libraries` and `server` jobs only, treats a skipped job as a pass, and fails
if either of them failed. The `stack` job is advisory until it proves stable on the live runner, so its result does
not reach `ok`; `CI / ok` is the required check. The `check`
target runs the format, test, lint, public-surface, examples, and shell-script checks listed in the
[server Makefile](../../server/Makefile).

The [release workflow](../../.forgejo/workflows/release.yml) runs on project version tags and invokes the release
script. It does not run the manual checks below.

## Manual checks

Other local Makefile targets such as `race` and `diagnostic-bundle` remain manual. The workflows do not invoke these
targets.

Preserve logs, Compose state summaries, and sanitized failure artifacts. Never preserve request URLs, headers, bodies,
tokens, or signed receipt URLs. Fuzz targets must be bounded and seeded by conformance fixtures or prior failures;
parsers, URLs/headers, DNS, envelopes, object metadata, receipt records, and frame sequences are priority surfaces.
