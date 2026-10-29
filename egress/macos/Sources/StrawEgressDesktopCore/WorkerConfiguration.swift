import Foundation

extension DesktopSettings {
    public static let natsUsernameEnvironment = "STRAW_DESKTOP_NATS_USER"
    public static let natsPasswordEnvironment = "STRAW_DESKTOP_NATS_PASSWORD"

    public func workerConfigurationData() throws -> Data {
        try validate(natsUsername: authentication == .userPassword ? "stored-in-keychain" : nil)

        let nats = WorkerConfigurationFile.NATS(
            servers: natsServers.map { $0.trimmingCharacters(in: .whitespacesAndNewlines) },
            userCredentialsFile: authentication == .credentialsFile
                ? (credentialsFile as NSString).expandingTildeInPath
                : nil,
            usernameEnvironment: authentication == .userPassword ? Self.natsUsernameEnvironment : nil,
            passwordEnvironment: authentication == .userPassword ? Self.natsPasswordEnvironment : nil,
            reconnectAttempts: 10,
            reconnectWaitMilliseconds: 2_000,
            pingIntervalMilliseconds: 30_000,
            maximumPingFailures: 3
        )
        let egress = WorkerConfigurationFile.Egress(
            workerID: workerID,
            heartbeatIntervalMilliseconds: 5_000,
            healthPort: healthPort,
            nats: nats,
            capabilities: .init(
                allowedPools: [.init(deploymentID: "default", poolID: poolID)],
                maximumConcurrency: maxConcurrency
            ),
            upstreamConnectionPool: .init(enabled: false),
            http2: .init(enabled: false, fallbackCacheTTLMilliseconds: 300_000)
        )
        let file = WorkerConfigurationFile(configVersion: "v1", egress: egress)
        let encoder = JSONEncoder()
        encoder.outputFormatting = [.prettyPrinted, .sortedKeys, .withoutEscapingSlashes]
        var data = try encoder.encode(file)
        data.append(0x0A)
        return data
    }
}

private struct WorkerConfigurationFile: Encodable {
    let configVersion: String
    let egress: Egress

    enum CodingKeys: String, CodingKey {
        case configVersion = "config_version"
        case egress
    }

    struct Egress: Encodable {
        let workerID: String
        let heartbeatIntervalMilliseconds: Int
        let healthPort: Int
        let nats: NATS
        let capabilities: Capabilities
        let upstreamConnectionPool: UpstreamConnectionPool
        let http2: HTTP2

        enum CodingKeys: String, CodingKey {
            case workerID = "worker_id"
            case heartbeatIntervalMilliseconds = "heartbeat_interval_ms"
            case healthPort = "health_port"
            case nats
            case capabilities
            case upstreamConnectionPool = "upstream_connection_pool"
            case http2
        }
    }

    struct NATS: Encodable {
        let servers: [String]
        let userCredentialsFile: String?
        let usernameEnvironment: String?
        let passwordEnvironment: String?
        let reconnectAttempts: Int
        let reconnectWaitMilliseconds: Int
        let pingIntervalMilliseconds: Int
        let maximumPingFailures: Int

        enum CodingKeys: String, CodingKey {
            case servers
            case userCredentialsFile = "user_credentials_file"
            case usernameEnvironment = "username_env"
            case passwordEnvironment = "password_env"
            case reconnectAttempts = "reconnect_attempts"
            case reconnectWaitMilliseconds = "reconnect_wait_ms"
            case pingIntervalMilliseconds = "ping_interval_ms"
            case maximumPingFailures = "max_ping_failures"
        }
    }

    struct Capabilities: Encodable {
        let allowedPools: [Pool]
        let maximumConcurrency: Int

        enum CodingKeys: String, CodingKey {
            case allowedPools = "allowed_pools"
            case maximumConcurrency = "max_concurrency"
        }
    }

    struct Pool: Encodable {
        let deploymentID: String
        let poolID: String

        enum CodingKeys: String, CodingKey {
            case deploymentID = "deployment_id"
            case poolID = "pool_id"
        }
    }

    struct UpstreamConnectionPool: Encodable {
        let enabled: Bool
    }

    struct HTTP2: Encodable {
        let enabled: Bool
        let fallbackCacheTTLMilliseconds: Int

        enum CodingKeys: String, CodingKey {
            case enabled
            case fallbackCacheTTLMilliseconds = "fallback_cache_ttl_ms"
        }
    }
}
