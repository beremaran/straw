import Foundation
import StrawProtos

/// Worker protocol version implemented by this SDK.
public enum StrawEgressProtocol {
    public static let major: UInt32 = 1
    public static let minor: UInt32 = 2
}

/// A message delivered by an Egress transport subscription.
public struct EgressTransportMessage: Sendable {
    public let subject: String
    public let replySubject: String?
    public let payload: Data

    public init(subject: String, replySubject: String? = nil, payload: Data) {
        self.subject = subject
        self.replySubject = replySubject
        self.payload = payload
    }
}

/// A cancellable NATS subscription used by the worker runtime.
public protocol EgressSubscription: Sendable {
    func unsubscribe() async
}

/// Minimal Core NATS operations required by the Egress worker runtime.
public protocol EgressTransport: Sendable {
    func request(subject: String, payload: Data, timeout: TimeInterval) async throws -> Data
    func publish(subject: String, payload: Data) async throws
    func subscribe(
        subject: String,
        handler: @escaping @Sendable (EgressTransportMessage) async -> Void
    ) async throws -> any EgressSubscription
    func flush() async throws
}

/// Stable worker credential and signing identity.
public struct EgressIdentity: Sendable, Equatable {
    public var workerID: String
    public var credentialID: String
    public var executorType: String
    public var privateKeySeed: Data

    public init(
        workerID: String,
        credentialID: String,
        executorType: String,
        privateKeySeed: Data
    ) {
        self.workerID = workerID
        self.credentialID = credentialID
        self.executorType = executorType
        self.privateKeySeed = privateKeySeed
    }
}

/// Pool membership advertised during registration.
public struct EgressPool: Sendable, Equatable {
    public var deploymentID: String
    public var poolID: String
    public var upstreamProxyID: String

    public init(deploymentID: String, poolID: String, upstreamProxyID: String = "") {
        self.deploymentID = deploymentID
        self.poolID = poolID
        self.upstreamProxyID = upstreamProxyID
    }
}

/// Worker capabilities advertised to Control.
public struct EgressCapabilities: Sendable, Equatable {
    public var allowedPools: [EgressPool]
    public var tags: [String]
    public var countries: [String]
    public var regions: [String]
    public var ipTypes: [String]
    public var supportedIngressModes: [String]
    public var supportedFingerprintProfiles: [String]
    public var stableEgressIdentity: String
    public var maxConcurrency: UInt32
    public var softwareVersion: String
    public var initialDraining: Bool

    public init(
        allowedPools: [EgressPool] = [],
        tags: [String] = [],
        countries: [String] = [],
        regions: [String] = [],
        ipTypes: [String] = [],
        supportedIngressModes: [String] = [],
        supportedFingerprintProfiles: [String] = [],
        stableEgressIdentity: String = "",
        maxConcurrency: UInt32 = 0,
        softwareVersion: String = "",
        initialDraining: Bool = false
    ) {
        self.allowedPools = allowedPools
        self.tags = tags
        self.countries = countries
        self.regions = regions
        self.ipTypes = ipTypes
        self.supportedIngressModes = supportedIngressModes
        self.supportedFingerprintProfiles = supportedFingerprintProfiles
        self.stableEgressIdentity = stableEgressIdentity
        self.maxConcurrency = maxConcurrency
        self.softwareVersion = softwareVersion
        self.initialDraining = initialDraining
    }
}

/// Admission state used when an assignment arrives.
public struct EgressCapacity: Sendable, Equatable {
    public var draining: Bool
    public var activeRequests: UInt32
    public var maxConcurrency: UInt32
    public var supportedModes: [Straw_V1_RequestMode]

    public init(
        draining: Bool = false,
        activeRequests: UInt32 = 0,
        maxConcurrency: UInt32 = 0,
        supportedModes: [Straw_V1_RequestMode] = [.decodedHTTP]
    ) {
        self.draining = draining
        self.activeRequests = activeRequests
        self.maxConcurrency = maxConcurrency
        self.supportedModes = supportedModes
    }
}

/// Ordered, duplicate-preserving HTTP header.
public struct EgressHeader: Sendable, Equatable {
    public var name: String
    public var value: Data

    public init(name: String, value: Data) {
        self.name = name
        self.value = value
    }

    public init(name: String, value: String) {
        self.init(name: name, value: Data(value.utf8))
    }
}

/// Fully received decoded HTTP request passed to an executor.
public struct EgressRequest: Sendable {
    public let requestID: String
    public let deploymentID: String
    public let traceID: String
    public let attempt: UInt32
    public let start: Straw_V1_RequestStart
    public let body: Data

    public init(
        requestID: String,
        deploymentID: String,
        traceID: String,
        attempt: UInt32,
        start: Straw_V1_RequestStart,
        body: Data
    ) {
        self.requestID = requestID
        self.deploymentID = deploymentID
        self.traceID = traceID
        self.attempt = attempt
        self.start = start
        self.body = body
    }
}

/// Decoded HTTP response returned by an executor.
public struct EgressResponse: Sendable {
    public let status: UInt32
    public let headers: [EgressHeader]
    public let body: AsyncThrowingStream<Data, Error>
    public let trailers: [EgressHeader]

    public init(
        status: UInt32,
        headers: [EgressHeader] = [],
        body: AsyncThrowingStream<Data, Error>,
        trailers: [EgressHeader] = []
    ) {
        self.status = status
        self.headers = headers
        self.body = body
        self.trailers = trailers
    }

    public init(
        status: UInt32,
        headers: [EgressHeader] = [],
        body: Data = Data(),
        trailers: [EgressHeader] = []
    ) {
        self.init(
            status: status,
            headers: headers,
            body: AsyncThrowingStream { continuation in
                if !body.isEmpty {
                    continuation.yield(body)
                }
                continuation.finish()
            },
            trailers: trailers
        )
    }
}

/// Evidence describing the concrete outbound selected by an executor.
public struct EgressOutbound: Sendable, Equatable {
    public var targetHost: String
    public var targetPort: UInt32
    public var upstreamProxyID: String
    public var executedFingerprintProfile: String

    public init(
        targetHost: String,
        targetPort: UInt32,
        upstreamProxyID: String = "",
        executedFingerprintProfile: String = ""
    ) {
        self.targetHost = targetHost
        self.targetPort = targetPort
        self.upstreamProxyID = upstreamProxyID
        self.executedFingerprintProfile = executedFingerprintProfile
    }
}

/// Per-request reporting context supplied to an executor.
public actor EgressExecutionContext {
    private let reporter: @Sendable (EgressOutbound) async throws -> Void
    private var reported = false

    init(reporter: @escaping @Sendable (EgressOutbound) async throws -> Void) {
        self.reporter = reporter
    }

    /// Reports the concrete outbound immediately before DNS, connect, or proxy work begins.
    public func reportOutbound(_ outbound: EgressOutbound) async throws {
        guard !reported else {
            throw EgressWorkerError.protocolViolation("Outbound evidence was reported twice")
        }
        try await reporter(outbound)
        reported = true
    }

    var hasReportedOutbound: Bool {
        reported
    }
}

/// Executes decoded HTTP requests accepted by an Egress worker.
public protocol EgressExecutor: Sendable {
    func execute(_ request: EgressRequest, context: EgressExecutionContext) async throws
        -> EgressResponse
}

/// Resolves an object-backed request body reference.
public protocol EgressBodyReferenceResolver: Sendable {
    func resolve(
        _ reference: Straw_V1_BodyRefFrame,
        deploymentID: String,
        requestID: String
    ) async throws -> Data
}

/// Structured failure an executor can return to Control.
public struct EgressExecutionError: Error, Sendable {
    public var code: Straw_V1_ErrorCode
    public var category: Straw_V1_ErrorCategory
    public var message: String
    public var retryable: Bool
    public var retryAfterMilliseconds: UInt64
    public var details: [String: String]

    public init(
        code: Straw_V1_ErrorCode,
        category: Straw_V1_ErrorCategory = .egress,
        message: String = "",
        retryable: Bool = false,
        retryAfterMilliseconds: UInt64 = 0,
        details: [String: String] = [:]
    ) {
        self.code = code
        self.category = category
        self.message = message
        self.retryable = retryable
        self.retryAfterMilliseconds = retryAfterMilliseconds
        self.details = details
    }

    func protobuf() -> Straw_V1_ErrorFrame {
        var frame = Straw_V1_ErrorFrame()
        if code.isExecutorAllowed {
            frame.code = code
            frame.category = category
            frame.message = message
            frame.retryable = retryable
            frame.retryAfterMs = retryAfterMilliseconds
            frame.details = details
        } else {
            frame.code = .executorInternalError
            frame.category = .egress
            frame.details = ["fact": "invalid_executor_error_code"]
        }
        return frame
    }
}

extension Straw_V1_ErrorCode {
    fileprivate var isExecutorAllowed: Bool {
        switch self {
        case .destinationDenied, .timeoutExceeded, .unsupportedFingerprint,
            .upstreamDnsFailure, .upstreamTlsFailure, .upstreamConnectionRefused,
            .upstreamConnectTimeout, .upstreamReset, .upstreamProxyFailure,
            .streamUploadAborted, .streamDownloadAborted, .bodyRefUnavailable,
            .bodyTooLarge, .executorInternalError:
            return true
        default:
            return false
        }
    }
}

/// Runtime or protocol failure that prevents a worker session from continuing.
public enum EgressWorkerError: Error, Sendable, Equatable, LocalizedError {
    case invalidConfiguration(String)
    case registrationRejected(String)
    case heartbeatRejected(String)
    case protocolViolation(String)
    case transport(String)

    public var errorDescription: String? {
        switch self {
        case .invalidConfiguration(let message), .protocolViolation(let message):
            return message
        case .registrationRejected(let message):
            return "Registration rejected: \(message)"
        case .heartbeatRejected(let message):
            return "Heartbeat rejected: \(message)"
        case .transport(let message):
            return "Egress transport failed: \(message)"
        }
    }
}
