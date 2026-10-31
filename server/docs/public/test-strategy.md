# Verification strategy

## Automated checks

The [CI workflow](../../../.forgejo/workflows/ci.yml) selects jobs by changed project paths. For Straw changes, its
`server` job runs `make -C server check` and `make -C server production-deploy-check`. The `check` target runs the
format, test, lint, dependency, public-surface, examples, and shell-script checks listed in the
[server Makefile](../../Makefile).
The workflow also defines library, Harvester, and Playwright Stealth jobs for their respective changes.

The [release workflow](../../../.forgejo/workflows/release.yml) runs on project version tags and invokes the release
script. It does not run the manual checks below.

## Manual checks

Other local Makefile targets such as `race`, `fuzz-smoke`, `protocol-compatibility`, deployment smoke checks,
`examples-live`, `image-content-check`, `license-check`, and `release-artifact-check` remain manual. The workflows do
not invoke these targets.
