// swift-tools-version: 5.9

import PackageDescription

let package = Package(
    name: "straw-sdk-ios",
    platforms: [
        .iOS(.v15),
        .macOS(.v12),
    ],
    products: [
        .library(name: "Straw", targets: ["Straw"]),
        .library(name: "StrawEgress", targets: ["StrawEgress"]),
    ],
    dependencies: [
        .package(path: "../../bindings/swift")
    ],
    targets: [
        .target(name: "Straw"),
        .target(
            name: "StrawEgress",
            dependencies: [
                .product(name: "StrawProtos", package: "swift")
            ]
        ),
        .testTarget(name: "StrawTests", dependencies: ["Straw"]),
        .testTarget(
            name: "StrawEgressTests",
            dependencies: [
                "StrawEgress",
                .product(name: "StrawProtos", package: "swift"),
            ]
        ),
    ]
)
