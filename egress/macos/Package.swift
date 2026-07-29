// swift-tools-version: 5.9

import PackageDescription

let package = Package(
    name: "straw-egress-macos",
    platforms: [
        .macOS(.v13)
    ],
    products: [
        .library(name: "StrawEgressDesktopCore", targets: ["StrawEgressDesktopCore"]),
        .executable(name: "StrawEgressDesktop", targets: ["StrawEgressDesktop"]),
        .executable(name: "StrawEgressWatchdog", targets: ["StrawEgressWatchdog"]),
    ],
    targets: [
        .target(name: "StrawEgressDesktopCore"),
        .executableTarget(
            name: "StrawEgressDesktop",
            dependencies: ["StrawEgressDesktopCore"],
            linkerSettings: [
                .linkedFramework("Security"),
                .linkedFramework("ServiceManagement"),
            ]
        ),
        .executableTarget(name: "StrawEgressWatchdog"),
        .testTarget(
            name: "StrawEgressDesktopCoreTests",
            dependencies: ["StrawEgressDesktopCore"]
        ),
    ]
)
