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
        .package(
            url: "https://github.com/beremaran/straw-protos-swift.git",
            exact: "0.4.1"
        )
    ],
    targets: [
        .target(name: "Straw"),
        .target(
            name: "StrawEgress",
            dependencies: [
                .product(name: "StrawProtos", package: "straw-protos-swift")
            ]
        ),
        .testTarget(name: "StrawTests", dependencies: ["Straw"]),
        .testTarget(
            name: "StrawEgressTests",
            dependencies: [
                "StrawEgress",
                .product(name: "StrawProtos", package: "straw-protos-swift"),
            ]
        ),
    ]
)
