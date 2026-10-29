import Foundation
import XCTest

@testable import StrawEgress

final class AppSettingsTests: XCTestCase {
  func testNewInstallationUsesStableSafeShape() throws {
    let settings = AppSettings.newInstallation(
      identifier: UUID(uuidString: "12345678-1234-1234-1234-1234567890ab")!
    )

    XCTAssertEqual(settings.workerID, "egress-ipad-12345678")
    XCTAssertEqual(settings.natsServers, ["nats://127.0.0.1:4222"])
    XCTAssertEqual(settings.poolID, "default")
    XCTAssertEqual(settings.maxConcurrency, 4)
    XCTAssertNoThrow(try settings.validate())
  }

  func testValidationRejectsUnsafeIdentityAndBounds() {
    var settings = AppSettings(workerID: "worker.with.dots")
    XCTAssertThrowsError(try settings.validate()) { error in
      XCTAssertEqual(error as? AppSettingsError, .invalidWorkerID)
    }

    settings.workerID = "worker-1"
    settings.healthPort = 0
    XCTAssertThrowsError(try settings.validate()) { error in
      XCTAssertEqual(error as? AppSettingsError, .invalidHealthPort)
    }
  }

  func testUserPasswordRequiresUsername() {
    let settings = AppSettings(workerID: "worker-1", authentication: .userPassword)
    XCTAssertThrowsError(try settings.validate(natsUsername: "")) { error in
      XCTAssertEqual(error as? AppSettingsError, .natsUsernameRequired)
    }
    XCTAssertNoThrow(try settings.validate(natsUsername: "worker-user"))
  }

  func testNATSServerRejectsEmbeddedCredentials() {
    let settings = AppSettings(
      workerID: "worker-1",
      natsServers: ["tls://user:secret@nats.example:4222"]
    )

    XCTAssertThrowsError(try settings.validate()) { error in
      XCTAssertEqual(error as? AppSettingsError, .credentialsInNATSServer)
    }
  }

  func testNATSServerRequiresSupportedURL() {
    let settings = AppSettings(workerID: "worker-1", natsServers: ["nats.example:4222"])

    XCTAssertThrowsError(try settings.validate()) { error in
      XCTAssertEqual(error as? AppSettingsError, .invalidNATSServer)
    }
  }

  func testNATSServerRejectsOutOfRangePort() {
    let settings = AppSettings(workerID: "worker-1", natsServers: ["nats://host:99999"])

    XCTAssertThrowsError(try settings.validate()) { error in
      XCTAssertEqual(error as? AppSettingsError, .invalidNATSServer)
    }
  }
}
