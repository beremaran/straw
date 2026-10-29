# Straw Swift SDK

The official Swift SDK for Straw's public Control REST API and Egress worker protocol. One Swift Package supports both iOS and macOS. The `Straw` Control target remains Foundation-only; the optional `StrawEgress` target uses the versioned Straw Swift protobuf bindings.

## Requirements

- iOS 15 or newer
- macOS 12 or newer
- Swift 5.9 or newer

## Installation

Add the package in Xcode, or declare it in `Package.swift`:

```swift
dependencies: [
    .package(url: "https://github.com/beremaran/straw-sdk-ios.git", from: "0.2.0"),
]
```

Add `.product(name: "Straw", package: "straw-sdk-ios")` for the Control client or `.product(name: "StrawEgress", package: "straw-sdk-ios")` for worker support.

## Usage

```swift
import Straw

let client = StrawClient(
    baseURL: URL(string: "https://your-straw-control.example")!,
    apiKey: ProcessInfo.processInfo.environment["STRAW_API_KEY"]
)

let request = StrawRequest(
    method: "GET",
    url: URL(string: "https://example.com/data")!,
    headers: [StrawHeader(name: "Accept", value: "application/json")],
    routing: RoutingHints(tags: ["premium"], country: "AU")
)

do {
    let response = try await client.execute(request)
    print(response.status)
    print(response.body.data ?? Data())
} catch let error as StrawAPIError {
    print(error.httpStatus, error.response.code, error.response.message)
}
```

Header and inline body values use `Data`; the SDK converts them to and from Straw's base64 wire representation. GET, HEAD, and OPTIONS are replayable by default. Set `replayable: false` to explicitly disable replayability.

### Receipts

```swift
let payload = Data("large request body".utf8)
let receipt = try await client.createReceipt(
    direction: "request",
    sizeBytes: Int64(payload.count),
    sha256Hex: "<hex SHA-256>"
)

try await client.uploadReceiptPart(
    receiptID: receipt.receiptID,
    part: 1,
    data: payload,
    sha256Hex: "<part hex SHA-256>"
)
try await client.completeReceipt(receiptID: receipt.receiptID)
```

`downloadReceipt(receiptID:)` returns `Data` and is intended for objects that fit comfortably in memory.

## Egress Workers

`StrawEgress` implements worker protocol 1.2 for decoded HTTP executors. It registers and signs worker identity, maintains heartbeats and session replacement, admits assignments, validates request streams, applies bidirectional credit, streams responses, handles cancellation, and optionally resolves signed HTTP body references.

```swift
import StrawEgress

struct Executor: EgressExecutor {
    func execute(
        _ request: EgressRequest,
        context: EgressExecutionContext
    ) async throws -> EgressResponse {
        try await context.reportOutbound(
            EgressOutbound(targetHost: "example.com", targetPort: 443)
        )
        EgressResponse(
            status: 200,
            headers: [EgressHeader(name: "Content-Type", value: "text/plain")],
            body: Data("handled \(request.start.url)".utf8)
        )
    }
}

let worker = try EgressWorker(
    transport: connectedNATSTransport,
    identity: EgressIdentity(
        workerID: "worker-1",
        credentialID: "credential-1",
        executorType: "http",
        privateKeySeed: privateKeySeed
    ),
    capabilities: EgressCapabilities(
        allowedPools: [EgressPool(deploymentID: "default", poolID: "default")],
        supportedIngressModes: ["rest", "http_proxy"],
        maxConcurrency: 32,
        softwareVersion: "my-worker/1.0"
    ),
    executor: Executor(),
    bodyReferences: EgressHTTPBodyReferenceResolver()
)

try await worker.run()
```

Implement `EgressTransport` with a connected Core NATS client. The runtime needs request/reply, publish, subscribe, flush, reply-subject delivery, and automatic subscription restoration supplied by that client. Configure its inbox prefix with `EgressProtocol.workerInboxPrefix(workerID:)` and enforce the deployment's NATS authentication and ACL policy.

Cancel the task running `run()` to drain the session. `setDraining(_:)` rejects new assignments while active work continues. Persistent workers are operationally intended for macOS or server-style processes; iOS suspension can interrupt heartbeats.

## Scope

Call `reportOutbound(_:)` immediately before the executor starts DNS, connect, or proxy work. The Egress runtime supports decoded HTTP and S3-style signed HTTP body references. Raw tunnels and direct-stream body references are rejected rather than advertised. Destination policy enforcement, TLS/browser fingerprint execution, and upstream proxy credential rendering belong in the executor implementation.

Run the standalone checks with:

```sh
make check
```
