// swift-tools-version: 5.9

import PackageDescription

let package = Package(
    name: "straw-sdk-ios",
    platforms: [
        .iOS(.v15),
        .macOS(.v12),
    ],
    products: [
        .library(name: "Straw", targets: ["Straw"])
    ],
    targets: [
        .target(name: "Straw"),
        .testTarget(name: "StrawTests", dependencies: ["Straw"]),
    ]
)
