// swift-tools-version: 5.9

import PackageDescription

let package = Package(
    name: "straw-protos-swift",
    platforms: [
        .iOS(.v15),
        .macOS(.v12),
    ],
    products: [
        .library(name: "StrawProtos", targets: ["StrawProtos"])
    ],
    dependencies: [
        .package(
            url: "https://github.com/apple/swift-protobuf.git",
            exact: "1.29.0"
        )
    ],
    targets: [
        .target(
            name: "StrawProtos",
            dependencies: [
                .product(name: "SwiftProtobuf", package: "swift-protobuf")
            ]
        ),
        .testTarget(name: "StrawProtosTests", dependencies: ["StrawProtos"]),
    ]
)
