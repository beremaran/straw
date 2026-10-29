import Foundation

enum HelperLocator {
    static func locateHelper() throws -> URL {
        let bundled = Bundle.main.bundleURL
            .appendingPathComponent("Contents", isDirectory: true)
            .appendingPathComponent("Helpers", isDirectory: true)
            .appendingPathComponent("straw-egress")
        if FileManager.default.isExecutableFile(atPath: bundled.path) {
            return bundled
        }

        let development = URL(fileURLWithPath: FileManager.default.currentDirectoryPath)
            .appendingPathComponent(".build", isDirectory: true)
            .appendingPathComponent("helper", isDirectory: true)
            .appendingPathComponent("straw-egress")
        if FileManager.default.isExecutableFile(atPath: development.path) {
            return development
        }

        throw HelperLocatorError.notFound
    }

    static func locateWatchdog() throws -> URL {
        let bundled = Bundle.main.bundleURL
            .appendingPathComponent("Contents", isDirectory: true)
            .appendingPathComponent("Helpers", isDirectory: true)
            .appendingPathComponent("worker-watchdog")
        if FileManager.default.isExecutableFile(atPath: bundled.path) {
            return bundled
        }

        if let executableDirectory = Bundle.main.executableURL?.deletingLastPathComponent() {
            let development = executableDirectory.appendingPathComponent("StrawEgressWatchdog")
            if FileManager.default.isExecutableFile(atPath: development.path) {
                return development
            }
        }

        throw HelperLocatorError.watchdogNotFound
    }
}

enum HelperLocatorError: LocalizedError {
    case notFound
    case watchdogNotFound

    var errorDescription: String? {
        switch self {
        case .notFound:
            return "The straw-egress helper is missing. Build the app with `make app` or run `make helper`."
        case .watchdogNotFound:
            return "The worker watchdog is missing. Build the app with `make app` or run it with `make dev`."
        }
    }
}
