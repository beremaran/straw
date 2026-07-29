import Foundation

public struct WorkerLogEntry: Identifiable, Equatable, Sendable {
    public let id: UUID
    public let timestamp: Date
    public let level: String
    public let message: String

    public init(id: UUID = UUID(), timestamp: Date = Date(), level: String, message: String) {
        self.id = id
        self.timestamp = timestamp
        self.level = level
        self.message = message
    }

    public static func parse(line: String, redacting secrets: [String] = []) -> WorkerLogEntry? {
        let trimmed = line.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !trimmed.isEmpty else { return nil }

        if let data = trimmed.data(using: .utf8),
            let object = try? JSONSerialization.jsonObject(with: data) as? [String: Any]
        {
            let level = (object["level"] as? String ?? "INFO").uppercased()
            let message = object["msg"] as? String ?? trimmed
            return WorkerLogEntry(level: level, message: redact(message, secrets: secrets))
        }
        return WorkerLogEntry(level: "INFO", message: redact(trimmed, secrets: secrets))
    }

    private static func redact(_ value: String, secrets: [String]) -> String {
        secrets
            .filter { !$0.isEmpty }
            .sorted { $0.count > $1.count }
            .reduce(value) { partial, secret in
                partial.replacingOccurrences(of: secret, with: "[REDACTED]")
            }
    }
}
