import StrawEgressDesktopCore
import XCTest

final class WorkerLogEntryTests: XCTestCase {
    func testParsesStructuredLogAndRedactsSecrets() throws {
        let entry = try XCTUnwrap(
            WorkerLogEntry.parse(
                line: #"{"level":"ERROR","msg":"authentication secret-value rejected"}"#,
                redacting: ["secret-value"]
            )
        )

        XCTAssertEqual(entry.level, "ERROR")
        XCTAssertEqual(entry.message, "authentication [REDACTED] rejected")
    }

    func testRedactsDecodedJSONAndLongestSecretFirst() throws {
        let entry = try XCTUnwrap(
            WorkerLogEntry.parse(
                line: #"{"level":"ERROR","msg":"authentication sec\"ret rejected"}"#,
                redacting: ["sec", #"sec"ret"#]
            )
        )

        XCTAssertEqual(entry.message, "authentication [REDACTED] rejected")
    }
}
