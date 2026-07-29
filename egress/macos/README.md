# Straw Egress for macOS

A native, menu-bar-first macOS app that runs this Mac as a Straw Egress node. It supervises the canonical
[`straw-egress`](https://github.com/beremaran/straw-oss) worker, keeps NATS secrets in Keychain, shows local readiness
and worker metrics, restarts after failures or sleep, and drains in-flight requests before stopping or quitting.

The app has no Control URL setting. Straw workers connect to the deployment's NATS servers and register with Control
through the worker protocol.

## Requirements

- macOS 13 or newer
- Xcode 15 or newer with Swift 5.9 or newer
- Internet access while packaging, to download the pinned helper release
- A running Straw Control deployment and its NATS connection details

## Build and run

```sh
make app
open "dist/Straw Egress.app"
```

`make app` produces an ad-hoc-signed universal app for Apple Silicon and Intel. It downloads the two
`straw-egress v0.3.0` Darwin artifacts over HTTPS, verifies their pinned SHA-256 checksums, merges them into a universal
helper, builds the Swift executable for both architectures, and verifies the completed bundle's signature.

For development on the current architecture:

```sh
make dev
```

For regular use, move `Straw Egress.app` into `/Applications` before enabling **Open app at login**. Local ad-hoc
signing is not suitable for third-party distribution; release builds need a Developer ID signature and notarization.

## Configure a node

Open the menu-bar item, choose **Settings**, and configure:

- **Worker ID**: a unique ID within the Straw deployment. A unique installation ID is generated on first launch.
- **Pool**: the direct-local executor pool this Mac should claim. The default is `default`.
- **Maximum concurrency**: the number of assignments this Mac accepts at once. The default is `4`.
- **NATS servers**: one or more `nats://` or `tls://` endpoints.
- **Authentication**: no authentication, username/password, or a NATS `.creds` file.
- **Health port**: the canonical helper's health and Prometheus port. The default is `8090`.

Saving settings gracefully drains and restarts a running worker. The status item remains available when all windows are
closed; there is no Dock icon. **Stop & Drain** rejects new assignments, allows current work to finish for the helper's
60-second grace period, and then stops the process.

## Runtime behavior

- Uses Straw worker protocol 1.2 through the official `straw-egress v0.3.0` helper.
- Supports direct-local REST, HTTP proxy, and CONNECT assignments, including the canonical destination policy,
  TLS/fingerprint executor, body references, stream flow control, and structured errors.
- Polls `/readyz` and `/metrics` over loopback every two seconds.
- Displays active requests, negotiated capacity, process uptime, completed assignments, and a 250-entry in-memory log.
- Restarts a failed helper with exponential backoff up to 30 seconds.
- Rechecks the worker immediately after macOS wakes from sleep.
- Runs the helper behind a bundled watchdog that holds a single-worker lock and drains the helper if the GUI crashes.
- Sends `SIGTERM` for graceful drain and enforces an 80-second app-side upper bound before forced termination.

The desktop settings UI intentionally configures direct-local pools only. Upstream-provider proxy profiles and their
provider-specific credentials are not exposed in this first desktop release.

## Local data

The app writes these owner-only files:

```text
~/Library/Application Support/Straw Egress/settings.json
~/Library/Application Support/Straw Egress/worker.json
~/Library/Application Support/Straw Egress/worker.lock
```

`settings.json` contains non-secret UI settings. `worker.json` is the generated strict Straw v1 configuration and
contains only Keychain environment-variable names, never username/password values. NATS username/password values are
stored as generic-password items in macOS Keychain. A selected NATS credentials file remains at its original path.
An immutable, owner-only `worker-<launch-id>.json` is used while each helper runs and is deleted by the watchdog.

The helper's health server currently follows canonical `straw-egress` behavior and listens on all interfaces. The app
only reads it over `127.0.0.1`; use the macOS firewall or host network policy to prevent remote access to the selected
health port.

## Development

```sh
make check  # shell syntax, Swift formatting, tests, release build
make app    # universal helper, universal app, signing verification
```

The source is split into:

- `StrawEgressDesktopCore`: settings validation, strict worker config generation, private file storage, metrics, logs
- `StrawEgressDesktop`: SwiftUI/AppKit UI, Keychain, login item, process supervision, health polling
- `scripts`: pinned helper acquisition and reproducible `.app` assembly

See [SECURITY.md](SECURITY.md) before connecting a worker to a production deployment.
