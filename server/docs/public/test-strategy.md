# Verification strategy

## Automated checks

The [CI workflow](../../../.forgejo/workflows/ci.yml) selects jobs by changed project paths. For Straw changes, its
`libraries` job runs `make check-libraries`, and its `server` job runs `make -C server check`,
`make -C server fuzz-smoke`, `make -C sdks/go fuzz-smoke`, and `make -C server production-deploy-check`. The `check`
target runs the format, test, lint, public-surface, examples, and shell-script checks listed in the
[server Makefile](../../Makefile).

The [release workflow](../../../.forgejo/workflows/release.yml) runs on project version tags and invokes the release
script. It does not run the manual checks below.

## Manual checks

Other local Makefile targets such as `race` and `diagnostic-bundle` remain manual. The workflows do not invoke these
targets.

Preserve logs, Compose state summaries, and sanitized failure artifacts. Never preserve request URLs, headers, bodies,
tokens, or signed receipt URLs. Fuzz targets must be bounded and seeded by conformance fixtures or prior failures;
parsers, URLs/headers, DNS, envelopes, object metadata, receipt records, and frame sequences are priority surfaces.
