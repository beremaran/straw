# Compatibility

During pre-1.0 development, only coordinated current SDK and Straw runtime releases are covered. Older combinations are best effort.

## v0.2.x

- Swift 5.9+
- iOS 15+
- macOS 12+
- Straw Control REST API v1
- Egress worker protocol 1.2 for decoded HTTP
- `straw-protos-swift v0.4.1`
- SwiftProtobuf 1.29.0 through the Egress target

The `Straw` target has no third-party runtime dependencies. Selecting `StrawEgress` links the versioned protobuf package and SwiftProtobuf. Minor releases may add optional model fields without changing the wire keys documented in `API.md`.

## v0.1.x

- Control REST API and receipts only
- Egress worker protocol not supported
