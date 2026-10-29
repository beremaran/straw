import Foundation
import StrawEgressDesktopCore
import XCTest

final class WorkerConfigurationTests: XCTestCase {
    func testPasswordConfigurationContainsEnvironmentNamesButNoSecrets() throws {
        let settings = DesktopSettings(
            workerID: "mac-worker-1",
            natsServers: ["tls://nats.example:4222"],
            authentication: .userPassword,
            poolID: "desktop",
            maxConcurrency: 8,
            healthPort: 18_090
        )

        let data = try settings.workerConfigurationData()
        let text = try XCTUnwrap(String(data: data, encoding: .utf8))
        let root = try XCTUnwrap(JSONSerialization.jsonObject(with: data) as? [String: Any])
        let egress = try XCTUnwrap(root["egress"] as? [String: Any])
        let nats = try XCTUnwrap(egress["nats"] as? [String: Any])
        let capabilities = try XCTUnwrap(egress["capabilities"] as? [String: Any])

        XCTAssertEqual(root["config_version"] as? String, "v1")
        XCTAssertEqual(egress["worker_id"] as? String, "mac-worker-1")
        XCTAssertEqual(nats["username_env"] as? String, DesktopSettings.natsUsernameEnvironment)
        XCTAssertEqual(nats["password_env"] as? String, DesktopSettings.natsPasswordEnvironment)
        XCTAssertNil(nats["username"])
        XCTAssertNil(nats["password"])
        XCTAssertEqual(capabilities["max_concurrency"] as? Int, 8)
        XCTAssertFalse(text.contains("worker-user"))
        XCTAssertTrue(text.hasSuffix("\n"))
    }

    func testCredentialsFileConfigurationOmitsPasswordEnvironment() throws {
        let settings = DesktopSettings(
            workerID: "mac-worker-1",
            authentication: .credentialsFile,
            credentialsFile: "/tmp/nats.creds"
        )

        let data = try settings.workerConfigurationData()
        let root = try XCTUnwrap(JSONSerialization.jsonObject(with: data) as? [String: Any])
        let egress = try XCTUnwrap(root["egress"] as? [String: Any])
        let nats = try XCTUnwrap(egress["nats"] as? [String: Any])

        XCTAssertEqual(nats["user_credentials_file"] as? String, "/tmp/nats.creds")
        XCTAssertNil(nats["username_env"])
        XCTAssertNil(nats["password_env"])
    }
}
