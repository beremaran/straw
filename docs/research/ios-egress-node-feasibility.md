# iOS and iPadOS Egress node feasibility

Last reviewed: 2026-07-29

## Summary

An iPhone or iPad can run a useful Straw Egress worker while the app stays in the foreground. A
normal iOS or iPadOS app cannot promise continuous service after the user locks the device or opens
another app.

The practical target is a dedicated, powered iPad kept in the Straw app with Guided Access or
supervised Single App Mode. If the worker must remain available with the screen locked, use macOS,
Linux, a router, or another server-style device.

## What the Swift SDK already provides

`StrawEgress` implements worker protocol 1.2 for decoded HTTP executors. It provides:

- signed worker registration;
- heartbeats, retry, and session replacement;
- assignment admission and concurrency limits;
- request validation and bidirectional credit;
- streamed responses;
- cancellation and draining;
- signed HTTP body-reference resolution.

The SDK checks passed during this review: 16 tests passed and the release build completed.

The app must still provide:

- a connected Core NATS implementation of `EgressTransport`;
- the outbound HTTP executor;
- destination policy enforcement;
- app configuration, secure key storage, status, and life-cycle handling.

The current SDK rejects raw tunnels and direct-stream body references. The executor owns destination
policy checks, TLS or browser fingerprint work, and upstream proxy credentials. It is not a drop-in
replacement for every feature in the official Go Egress worker.

Local references:

- [`straw-sdk-ios` Egress worker documentation](../straw-sdk-ios/README.md#egress-workers)
- [`EgressTransport` interface](../straw-sdk-ios/Sources/StrawEgress/EgressTypes.swift)
- [`EgressWorker` runtime](../straw-sdk-ios/Sources/StrawEgress/EgressWorker.swift)
- [Official Go executor](../straw-oss/internal/egress/executor.go)
- [Straw proxy ingress and raw CONNECT](../straw-oss/docs/public/proxy-ingress.md)

## iOS life-cycle limit

Apple normally suspends an app soon after it enters the background. A short UIKit background task
only lets an app finish work already in progress. It does not support a permanent NATS subscription
or a five-second heartbeat loop.

Scheduled processing tasks also do not solve this. The system decides when they run, can stop them,
and grants minutes rather than continuous service.

A background `URLSession` can continue queued HTTP uploads and downloads in another process, but it
cannot run the NATS assignment loop. Its background transfers also follow redirects, which conflicts
with Straw's no-redirect contract.

A packet tunnel provider is not a sound way to keep a generic worker alive. Apple reserves it for
real VPN tunnel work and warns against using it to host a proxy or listener.

Apple references:

- [Extending an app's background execution time](https://developer.apple.com/documentation/uikit/extending-your-app-s-background-execution-time)
- [Configuring background execution modes](https://developer.apple.com/documentation/xcode/configuring-background-execution-modes)
- [`BGProcessingTask`](https://developer.apple.com/documentation/backgroundtasks/bgprocessingtask)
- [Downloading files in the background](https://developer.apple.com/documentation/foundation/downloading-files-in-the-background)
- [TN3120: Expected packet tunnel uses](https://developer.apple.com/documentation/technotes/tn3120-expected-use-cases-for-network-extension-packet-tunnel-providers)
- [`isIdleTimerDisabled`](https://developer.apple.com/documentation/uikit/uiapplication/isidletimerdisabled)
- [Guided Access on iPad](https://support.apple.com/guide/ipad/ipada16d1374/ipados)

## Effort estimate

Assumption: one senior iOS engineer working full-time.

| Target | Estimated effort | Result |
| --- | ---: | --- |
| Proof of concept | 1–2 weeks | Foreground app, basic NATS link, decoded HTTP |
| Useful dedicated-iPad worker | 4–6 weeks | Secure direct HTTP/HTTPS, policy checks, Keychain, status, reconnects, device tests |
| Production kiosk worker | 8–12 weeks | Strong recovery, network-change handling, logs, conformance tests, managed-device setup |
| Near parity with official Egress | 4–6+ months | Upstream proxies, raw tunnels, HTTP/2 work, and more executor features |

Exact browser TLS fingerprint parity may not be practical with Apple's networking and TLS stack.

## Recommended first release

- Run only while the app is visible.
- Keep the device connected to power.
- Use a dedicated iPad with Guided Access or managed Single App Mode.
- Start with direct decoded HTTP/HTTPS.
- Advertise only `rest` and, after tests, decoded `http_proxy`.
- Do not advertise fingerprint profiles that the executor cannot reproduce.
- Do not advertise raw `connect`.
- Use low concurrency until device tests establish safe memory, heat, and data use.
- Store NATS credentials and the worker signing seed in Keychain.
- Add an external alert when Control marks the worker offline.

The NATS-maintained [Swift client](https://github.com/nats-io/nats.swift) supports iOS, Core NATS,
authentication, and TLS. It is the first transport candidate, but subscription recovery and network
changes need on-device tests.

## Open decisions

- Is foreground-only kiosk operation acceptable?
- Must requests leave through cellular data, or is Wi-Fi useful too?
- Is the first release for the subscriber's own Straw deployment or for third-party traffic?
- Which request modes, methods, and destinations will the worker allow?
- Is official Go Egress parity a goal, or is a limited mobile pool enough?
