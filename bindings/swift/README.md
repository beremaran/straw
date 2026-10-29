# Straw Swift Protobuf Bindings

Generated Swift bindings for the public Straw worker protocol. This package is generated from [`straw-protos`](https://github.com/beremaran/straw-protos) and includes canonical Ed25519 registration signing.

## Requirements

- iOS 15 or newer
- macOS 12 or newer
- Swift 5.9 or newer

## Installation

```swift
dependencies: [
    .package(url: "https://github.com/beremaran/straw-protos-swift.git", exact: "0.4.1")
]
```

Add `.product(name: "StrawProtos", package: "straw-protos-swift")` to your target and import the module:

```swift
import StrawProtos

var envelope = Straw_V1_Envelope()
envelope.protocolMajor = 1
envelope.protocolMinor = 2
let wire = try envelope.serializedData()
```

The generated public names retain SwiftProtobuf's package-derived `Straw_V1_` prefix. Bytes use `Foundation.Data` and unknown protobuf fields and enum values are preserved.

## Generation

Release `v0.4.1` contains bindings generated from `straw-protos@v0.4.0` plus a bytewise signing-helper correction. From a sibling canonical source checkout:

```sh
buf generate ../straw-protos --template buf.gen.yaml
make check
```

Generation and dependency versions are recorded in `PROVENANCE.json`. Do not edit `straw.pb.swift` by hand.
