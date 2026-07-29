import Foundation

public struct WorkerMetrics: Equatable, Sendable {
    public var activeRequests: Int
    public var concurrencyLimit: Int
    public var completedAssignments: Int

    public init(activeRequests: Int = 0, concurrencyLimit: Int = 0, completedAssignments: Int = 0) {
        self.activeRequests = activeRequests
        self.concurrencyLimit = concurrencyLimit
        self.completedAssignments = completedAssignments
    }

    public static func parse(_ text: String) -> WorkerMetrics {
        var result = WorkerMetrics()
        for line in text.split(whereSeparator: \Character.isNewline) {
            guard !line.hasPrefix("#") else { continue }
            let fields = line.split(whereSeparator: \Character.isWhitespace)
            guard fields.count >= 2, let value = Double(fields[1]), value.isFinite else { continue }
            let name = fields[0]
            if name == "straw_egress_active_requests" {
                result.activeRequests = Int(value)
            } else if name == "straw_egress_concurrency_limit" {
                result.concurrencyLimit = Int(value)
            } else if name.hasPrefix("straw_egress_assignments_total") {
                result.completedAssignments += Int(value)
            }
        }
        return result
    }
}
