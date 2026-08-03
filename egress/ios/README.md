# Straw Egress for iPad

A native iPadOS app that runs an iPad as a Straw Egress node. The app supervises the canonical
[`straw-egress`](https://github.com/beremaran/straw-oss) worker, keeps NATS secrets in Keychain, shows local readiness
and worker metrics, restarts after failures, and drains in-flight requests before stopping.

Straw workers connect to the deployment's NATS servers and register with Control through the worker protocol.

## Requirements

- iPadOS 17 or newer
- Xcode 15 or newer with Swift 5.9 or newer
- A running Straw Control deployment and its NATS connection details

## Build and run

Open `StrawEgress.xcodeproj` in Xcode, select your signing team and device, and run.

## Configure a node

TBD.
