import Foundation
import StrawProtos

/// NATS subject construction and worker-protocol helpers.
public enum EgressProtocol {
    public enum StreamDirection: String, Sendable {
        case controlToExecutor = "c2e"
        case executorToControl = "e2c"
    }

    public static let registrationSubject = "straw.v1.control.register"
    public static let heartbeatSubject = "straw.v1.control.heartbeat"

    public static func validateSubjectToken(_ token: String) throws {
        guard !token.isEmpty else {
            throw EgressWorkerError.invalidConfiguration("NATS subject token is required")
        }
        guard
            token.unicodeScalars.allSatisfy({
                CharacterSet.alphanumerics.contains($0) || $0 == "-" || $0 == "_"
            })
        else {
            throw EgressWorkerError.invalidConfiguration(
                "NATS subject token contains an unsafe character"
            )
        }
    }

    public static func workerInboxPrefix(workerID: String) throws -> String {
        try validateSubjectToken(workerID)
        return "_INBOX.wrk.\(workerID)"
    }

    public static func assignmentSubject(workerID: String, sessionID: String) throws -> String {
        try validateSubjectToken(workerID)
        try validateSubjectToken(sessionID)
        return "straw.v1.executor.\(workerID).\(sessionID).assign"
    }

    public static func streamSubject(
        requestID: String,
        workerID: String,
        sessionID: String,
        direction: StreamDirection
    ) throws -> String {
        try validateSubjectToken(requestID)
        try validateSubjectToken(workerID)
        try validateSubjectToken(sessionID)
        return "straw.v1.req.\(requestID).\(workerID).\(sessionID).\(direction.rawValue)"
    }

    public static func evaluateAssignment(
        _ request: Straw_V1_AssignRequest?,
        capacity: EgressCapacity
    ) -> Straw_V1_AssignAckCode {
        guard let request, request.mode != .unspecified else {
            return .assignAckRejectedError
        }
        if capacity.draining {
            return .assignAckRejectedDraining
        }
        if !capacity.supportedModes.isEmpty, !capacity.supportedModes.contains(request.mode) {
            return .assignAckRejectedUnsupported
        }
        if capacity.maxConcurrency > 0,
            capacity.activeRequests >= capacity.maxConcurrency
        {
            return .assignAckRejectedCapacity
        }
        return .assignAckAccepted
    }

    public static func encode(_ envelope: Straw_V1_Envelope) throws -> Data {
        try envelope.serializedData()
    }

    public static func decode(_ data: Data) throws -> Straw_V1_Envelope {
        do {
            return try Straw_V1_Envelope(serializedBytes: data)
        } catch {
            throw EgressWorkerError.protocolViolation("Invalid protobuf envelope: \(error)")
        }
    }

    static func registerRequest(
        identity: EgressIdentity,
        capabilities: EgressCapabilities,
        now: Date = Date()
    ) throws -> Straw_V1_RegisterRequest {
        guard identity.privateKeySeed.count == 32 else {
            throw EgressWorkerError.invalidConfiguration(
                "Ed25519 private-key seed must contain 32 bytes"
            )
        }

        var request = Straw_V1_RegisterRequest()
        request.workerID = identity.workerID
        request.credentialID = identity.credentialID
        request.executorType = identity.executorType
        request.protocolMajor = StrawEgressProtocol.major
        request.protocolMinor = StrawEgressProtocol.minor
        request.softwareVersion = capabilities.softwareVersion
        request.allowedPools = capabilities.allowedPools.map { pool in
            var value = Straw_V1_RegisterRequest.PoolRef()
            value.deploymentID = pool.deploymentID
            value.poolID = pool.poolID
            value.upstreamProxyID = pool.upstreamProxyID
            return value
        }
        request.tags = capabilities.tags
        request.countries = capabilities.countries
        request.regions = capabilities.regions
        request.ipTypes = capabilities.ipTypes
        request.supportedIngressModes = capabilities.supportedIngressModes
        request.supportedFingerprintProfiles = capabilities.supportedFingerprintProfiles
        request.stableEgressIdentity = capabilities.stableEgressIdentity
        request.maxConcurrency = capabilities.maxConcurrency
        request.initialDraining = capabilities.initialDraining
        request.nonce = Data((0..<16).map { _ in UInt8.random(in: .min ... .max) })
        request.issuedAtUnixMs = Int64(now.timeIntervalSince1970 * 1_000)
        request.signedToken = try StrawRegistrationSigning.sign(
            request,
            privateKeySeed: identity.privateKeySeed
        )
        return request
    }

    static func envelope(
        copying source: Straw_V1_Envelope? = nil,
        payload: Straw_V1_Envelope.OneOf_Payload
    ) -> Straw_V1_Envelope {
        var envelope = Straw_V1_Envelope()
        if let source {
            envelope.requestID = source.requestID
            envelope.deploymentID = source.deploymentID
            envelope.traceID = source.traceID
            envelope.deadlineUnixMs = source.deadlineUnixMs
            envelope.protocolMinor = source.protocolMinor
            envelope.attempt = source.attempt
            envelope.traceContext = source.traceContext
        } else {
            envelope.protocolMinor = StrawEgressProtocol.minor
        }
        envelope.protocolMajor = StrawEgressProtocol.major
        envelope.payload = payload
        return envelope
    }
}
