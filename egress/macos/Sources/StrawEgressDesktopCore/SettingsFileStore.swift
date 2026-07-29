import Foundation

public struct SettingsFileStore: Sendable {
    public let directory: URL

    public init(directory: URL) {
        self.directory = directory
    }

    public static func applicationSupport() -> SettingsFileStore {
        let base = FileManager.default.urls(for: .applicationSupportDirectory, in: .userDomainMask)[0]
        return SettingsFileStore(directory: base.appendingPathComponent("Straw Egress", isDirectory: true))
    }

    public var settingsURL: URL {
        directory.appendingPathComponent("settings.json")
    }

    public var workerConfigurationURL: URL {
        directory.appendingPathComponent("worker.json")
    }

    public var workerLockURL: URL {
        directory.appendingPathComponent("worker.lock")
    }

    public func runtimeConfigurationURL(identifier: UUID) -> URL {
        directory.appendingPathComponent("worker-\(identifier.uuidString.lowercased()).json")
    }

    public func loadSettings() throws -> DesktopSettings? {
        guard FileManager.default.fileExists(atPath: settingsURL.path) else { return nil }
        let data = try Data(contentsOf: settingsURL)
        return try JSONDecoder().decode(DesktopSettings.self, from: data)
    }

    public func saveSettings(_ settings: DesktopSettings) throws {
        try ensureDirectory()
        let encoder = JSONEncoder()
        encoder.outputFormatting = [.prettyPrinted, .sortedKeys, .withoutEscapingSlashes]
        var data = try encoder.encode(settings)
        data.append(0x0A)
        try writePrivate(data, to: settingsURL)
    }

    public func saveWorkerConfiguration(_ data: Data) throws {
        try ensureDirectory()
        try writePrivate(data, to: workerConfigurationURL)
    }

    public func saveRuntimeConfiguration(_ data: Data, to url: URL) throws {
        try ensureDirectory()
        guard url.deletingLastPathComponent().standardizedFileURL == directory.standardizedFileURL else {
            throw SettingsFileStoreError.invalidRuntimeConfigurationPath
        }
        try writePrivate(data, to: url)
    }

    private func ensureDirectory() throws {
        try FileManager.default.createDirectory(
            at: directory,
            withIntermediateDirectories: true,
            attributes: [.posixPermissions: 0o700]
        )
        try FileManager.default.setAttributes([.posixPermissions: 0o700], ofItemAtPath: directory.path)
    }

    private func writePrivate(_ data: Data, to url: URL) throws {
        try data.write(to: url, options: .atomic)
        try FileManager.default.setAttributes([.posixPermissions: 0o600], ofItemAtPath: url.path)
    }
}

public enum SettingsFileStoreError: LocalizedError {
    case invalidRuntimeConfigurationPath

    public var errorDescription: String? {
        "Runtime configuration must remain inside the app support directory."
    }
}
