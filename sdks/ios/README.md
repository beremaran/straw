# Straw Swift SDK

The official Swift client for Straw's public Control REST API. One Swift Package supports both iOS and macOS with no third-party runtime dependencies.

## Requirements

- iOS 15 or newer
- macOS 12 or newer
- Swift 5.9 or newer

## Installation

Add the package in Xcode, or declare it in `Package.swift`:

```swift
dependencies: [
    .package(url: "https://github.com/beremaran/straw-sdk-ios.git", from: "0.1.0"),
]
```

Then add `.product(name: "Straw", package: "straw-sdk-ios")` to your target dependencies.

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

## Scope

This release covers the Control REST API and durable receipts. It does not advertise Egress worker support. A Swift Egress runtime requires released Straw Swift protobuf bindings and a separately tested worker transport.

Run the standalone checks with:

```sh
make check
```
