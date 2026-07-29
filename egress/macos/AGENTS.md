# Repository guide

`Sources/StrawEgressDesktopCore` owns deterministic, UI-independent settings and worker configuration behavior.
`Sources/StrawEgressDesktop` owns macOS UI, Keychain, ServiceManagement, process lifecycle, and health polling. Keep the
desktop app on the canonical bundled `straw-egress` helper rather than reimplementing its HTTP executor or protocol.

Run `make check` for normal changes and `make app` for packaging changes. Every worker configuration, credential,
lifecycle, or metrics behavior change needs focused tests. Never put secret values in JSON, preferences, logs, fixtures,
or command-line arguments.

Use four-space Swift indentation. Preserve macOS 13 compatibility, the menu-bar-only lifecycle, graceful helper drain,
strict checksum verification, and universal Intel/Apple Silicon packaging.
