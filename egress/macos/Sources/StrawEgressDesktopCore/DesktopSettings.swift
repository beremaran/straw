import Foundation

public enum NATSAuthentication: String, Codable, CaseIterable, Identifiable, Sendable {
    case none
    case userPassword
    case credentialsFile

    public var id: String { rawValue }
}

public struct DesktopSettings: Codable, Equatable, Sendable {
    public var workerID: String
    public var natsServers: [String]
    public var authentication: NATSAuthentication
    public var credentialsFile: String
    public var poolID: String
    public var maxConcurrency: Int
    public var healthPort: Int
    public var runWorkerAtLaunch: Bool
    public var launchAppAtLogin: Bool

    public init(
        workerID: String,
        natsServers: [String] = ["nats://127.0.0.1:4222"],
        authentication: NATSAuthentication = .none,
        credentialsFile: String = "",
        poolID: String = "default",
        maxConcurrency: Int = 4,
        healthPort: Int = 8090,
        runWorkerAtLaunch: Bool = true,
        launchAppAtLogin: Bool = false
    ) {
        self.workerID = workerID
        self.natsServers = natsServers
        self.authentication = authentication
        self.credentialsFile = credentialsFile
        self.poolID = poolID
        self.maxConcurrency = maxConcurrency
        self.healthPort = healthPort
        self.runWorkerAtLaunch = runWorkerAtLaunch
        self.launchAppAtLogin = launchAppAtLogin
    }

    public static func newInstallation(identifier: UUID = UUID()) -> DesktopSettings {
        let suffix = identifier.uuidString.prefix(8).lowercased()
        return DesktopSettings(workerID: "egress-mac-\(suffix)")
    }

    public func validate(natsUsername: String? = nil) throws {
        guard Self.isSafeSubjectToken(workerID) else {
            throw DesktopSettingsError.invalidWorkerID
        }
        guard !natsServers.isEmpty, natsServers.allSatisfy({ !$0.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty }) else {
            throw DesktopSettingsError.natsServersRequired
        }
        for server in natsServers {
            guard let components = URLComponents(string: server.trimmingCharacters(in: .whitespacesAndNewlines)),
                let scheme = components.scheme?.lowercased(),
                ["nats", "tls", "ws", "wss"].contains(scheme),
                components.host?.isEmpty == false
            else {
                throw DesktopSettingsError.invalidNATSServer
            }
            guard components.user == nil, components.password == nil else {
                throw DesktopSettingsError.credentialsInNATSServer
            }
            if components.rangeOfPort != nil {
                guard let port = components.port, (1...65_535).contains(port) else {
                    throw DesktopSettingsError.invalidNATSServer
                }
            }
        }
        guard Self.isSafeSubjectToken(poolID) else {
            throw DesktopSettingsError.invalidPoolID
        }
        guard (1...65_535).contains(healthPort) else {
            throw DesktopSettingsError.invalidHealthPort
        }
        guard (1...10_000).contains(maxConcurrency) else {
            throw DesktopSettingsError.invalidConcurrency
        }
        if authentication == .credentialsFile,
            credentialsFile.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty
        {
            throw DesktopSettingsError.credentialsFileRequired
        }
        if authentication == .userPassword,
            natsUsername?.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty != false
        {
            throw DesktopSettingsError.natsUsernameRequired
        }
    }

    private static func isSafeSubjectToken(_ value: String) -> Bool {
        guard !value.isEmpty else { return false }
        return value.unicodeScalars.allSatisfy { scalar in
            CharacterSet.alphanumerics.contains(scalar) || scalar == "-" || scalar == "_"
        }
    }
}

public enum DesktopSettingsError: LocalizedError, Equatable {
    case invalidWorkerID
    case natsServersRequired
    case invalidNATSServer
    case credentialsInNATSServer
    case invalidPoolID
    case invalidHealthPort
    case invalidConcurrency
    case credentialsFileRequired
    case natsUsernameRequired

    public var errorDescription: String? {
        switch self {
        case .invalidWorkerID:
            return "Worker ID may contain only letters, numbers, hyphens, and underscores."
        case .natsServersRequired:
            return "Enter at least one NATS server."
        case .invalidNATSServer:
            return "Each NATS server must be a nats://, tls://, ws://, or wss:// URL with a host."
        case .credentialsInNATSServer:
            return "NATS server URLs cannot contain credentials. Choose a Keychain-backed authentication method instead."
        case .invalidPoolID:
            return "Pool ID may contain only letters, numbers, hyphens, and underscores."
        case .invalidHealthPort:
            return "Health port must be between 1 and 65535."
        case .invalidConcurrency:
            return "Concurrency must be between 1 and 10000."
        case .credentialsFileRequired:
            return "Choose a NATS credentials file."
        case .natsUsernameRequired:
            return "Enter the NATS username."
        }
    }
}
