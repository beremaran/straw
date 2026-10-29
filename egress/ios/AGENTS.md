# Repository guide

`StrawEgress/Core` owns deterministic, UI-independent settings and worker configuration behavior. `StrawEgress/`
owns the iPad UI, Keychain, process supervision (`ChildProcess` over `posix_spawn`), and health polling. Keep the app
on the canonical bundled `straw-egress` helper rather than reimplementing its HTTP executor or protocol.

Run `xcodegen generate` after changing `project.yml`. Run `./scripts/fetch-helpers.sh` after changing the pinned
helper version. Every worker configuration, credential, lifecycle, or metrics behavior change needs focused tests in
`Tests/`. Never put secret values in JSON, preferences, logs, fixtures, or command-line arguments.

Use four-space Swift indentation and keep `swift format lint --recursive StrawEgress Tests` clean. Preserve iPadOS 17
compatibility, drain-before-background behavior, graceful helper drain, secret redaction, and the strict pinned-helper
policy.
