# Straw Egress for iPad

A native iPadOS app that runs an iPad as a Straw Egress node. The app supervises the canonical
[`straw-egress`](https://github.com/beremaran/straw-oss) worker, keeps NATS secrets in the iPad Keychain, shows local
readiness and worker metrics, restarts after failures, and drains in-flight requests before stopping.

Straw workers connect to the deployment's NATS servers and register with Control through the worker protocol.

## How it works

The app embeds the pinned `straw-egress` helper binary (v0.3.0, same as the macOS app) in the bundle. On launch it
materializes an executable copy inside its data container and supervises it with `posix_spawn`:

- writes a runtime `worker.json` with worker ID, NATS servers, and capabilities
- passes NATS username/password through environment variables read from Keychain (never stored in JSON)
- parses the helper's structured JSON logs and redacts secrets in the activity view
- polls `/readyz` and `/metrics` on the local health port every 2 seconds
- drains (SIGTERM, 80 s deadline, then SIGKILL) when stopped or when the iPad leaves the foreground
- restarts with exponential backoff after unexpected exits

## Requirements

- iPadOS 17 or newer (an iPad, or the iPad simulator)
- Xcode 15 or newer
- Go 1.26 or newer, to build the helper (device builds also need the iOS SDK)
- A running Straw Control deployment and its NATS connection details

## Build and run

```sh
./scripts/fetch-helpers.sh   # builds the pinned straw-egress helper for device + simulator
xcodegen generate            # generates StrawEgress.xcodeproj from project.yml
open StrawEgress.xcodeproj   # select your signing team and iPad, then Run
```

For a simulator-only loop, the build phase embeds whichever helpers exist under `Vendor/Helpers/`; the app falls back
to the other architecture's binary if only one is present. Device installs need a development signing team.

## Local smoke test

With `nats-server` and `straw-control` running on the Mac (simulator shares the host loopback):

```sh
nats-server &
straw-control -config control-config.json &
# from straw-oss, after building the CLI:
straw request --url http://example.com/
```

The dashboard's Completed counter advances and `straw_egress_assignments_total{outcome="success"}` increments.

## Configure a node

Open **Settings** in the app and configure:

- **Worker ID** – unique within the deployment (default `egress-ipad-<hex>`)
- **NATS servers** – one per line, `nats://`, `tls://`, `ws://`, or `wss://`
- **Authentication** – none, Keychain-backed username/password, or a NATS credentials file
- **Pool** – the pool ID this node serves (default `default`)
- **Concurrency**, **health port**, and **start at launch**

## Tests

```sh
xcodebuild test -project StrawEgress.xcodeproj -scheme StrawEgress \
  -destination 'platform=iOS Simulator,name=iPad Pro 13-inch (M5)'
```

Every settings, configuration, credentials, and metrics behavior has a focused unit test.
