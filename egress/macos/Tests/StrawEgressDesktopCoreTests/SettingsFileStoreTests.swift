import Foundation
import StrawEgressDesktopCore
import XCTest

final class SettingsFileStoreTests: XCTestCase {
    func testRoundTripUsesOwnerOnlyFiles() throws {
        let directory = FileManager.default.temporaryDirectory
            .appendingPathComponent(UUID().uuidString, isDirectory: true)
        defer { try? FileManager.default.removeItem(at: directory) }
        let store = SettingsFileStore(directory: directory)
        let settings = DesktopSettings(workerID: "worker-1")

        try store.saveSettings(settings)
        try store.saveWorkerConfiguration(try settings.workerConfigurationData())
        let runtimeURL = store.runtimeConfigurationURL(
            identifier: UUID(uuidString: "12345678-1234-1234-1234-1234567890ab")!
        )
        try store.saveRuntimeConfiguration(try settings.workerConfigurationData(), to: runtimeURL)

        XCTAssertEqual(try store.loadSettings(), settings)
        XCTAssertEqual(try permissions(at: directory), 0o700)
        XCTAssertEqual(try permissions(at: store.settingsURL), 0o600)
        XCTAssertEqual(try permissions(at: store.workerConfigurationURL), 0o600)
        XCTAssertEqual(try permissions(at: runtimeURL), 0o600)
        XCTAssertNotEqual(runtimeURL, store.workerConfigurationURL)
    }

    private func permissions(at url: URL) throws -> Int {
        let attributes = try FileManager.default.attributesOfItem(atPath: url.path)
        return try XCTUnwrap(attributes[.posixPermissions] as? Int) & 0o777
    }
}
