import StrawEgressDesktopCore
import XCTest

final class WorkerMetricsTests: XCTestCase {
    func testParsesGaugesAndSumsAssignmentOutcomes() {
        let metrics = WorkerMetrics.parse(
            """
            # HELP straw_egress_active_requests Active requests
            straw_egress_active_requests 2
            straw_egress_concurrency_limit 8
            straw_egress_assignments_total{outcome="success"} 12
            straw_egress_assignments_total{outcome="error"} 3
            """
        )

        XCTAssertEqual(metrics, WorkerMetrics(activeRequests: 2, concurrencyLimit: 8, completedAssignments: 15))
    }
}
