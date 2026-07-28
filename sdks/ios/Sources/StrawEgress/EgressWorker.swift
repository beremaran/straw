import Foundation
import StrawProtos

/// Timing, buffering, and lifecycle options for an Egress worker.
public struct EgressWorkerConfiguration: Sendable, Equatable {
    public var heartbeatInterval: TimeInterval
    public var registrationTimeout: TimeInterval
    public var heartbeatTimeout: TimeInterval
    public var registrationBackoffMinimum: TimeInterval
    public var registrationBackoffMaximum: TimeInterval
    public var frameIdleTimeout: TimeInterval
    public var drainTimeout: TimeInterval
    public var zeroBodyReferenceGracePeriod: TimeInterval
    public var responseFrameBytes: Int
    public var maximumRequestBodyBytes: Int
    public var maximumFramePayloadBytes: Int

    public init(
        heartbeatInterval: TimeInterval = 5,
        registrationTimeout: TimeInterval = 5,
        heartbeatTimeout: TimeInterval = 5,
        registrationBackoffMinimum: TimeInterval = 1,
        registrationBackoffMaximum: TimeInterval = 30,
        frameIdleTimeout: TimeInterval = 15,
        drainTimeout: TimeInterval = 60,
        zeroBodyReferenceGracePeriod: TimeInterval = 0.005,
        responseFrameBytes: Int = 32 * 1_024,
        maximumRequestBodyBytes: Int = 16 * 1_024 * 1_024,
        maximumFramePayloadBytes: Int = 2 * 1_024 * 1_024
    ) {
        self.heartbeatInterval = heartbeatInterval
        self.registrationTimeout = registrationTimeout
        self.heartbeatTimeout = heartbeatTimeout
        self.registrationBackoffMinimum = registrationBackoffMinimum
        self.registrationBackoffMaximum = registrationBackoffMaximum
        self.frameIdleTimeout = frameIdleTimeout
        self.drainTimeout = drainTimeout
        self.zeroBodyReferenceGracePeriod = zeroBodyReferenceGracePeriod
        self.responseFrameBytes = responseFrameBytes
        self.maximumRequestBodyBytes = maximumRequestBodyBytes
        self.maximumFramePayloadBytes = maximumFramePayloadBytes
    }
}

/// Long-lived protocol 1.2 decoded-HTTP worker runtime.
public actor EgressWorker {
    private let transport: any EgressTransport
    private let identity: EgressIdentity
    private let capabilities: EgressCapabilities
    private let executor: any EgressExecutor
    private let bodyReferences: (any EgressBodyReferenceResolver)?
    private let configuration: EgressWorkerConfiguration

    private var sessionID: String?
    private var draining: Bool
    private var running = false
    private var acceptingAssignments = false
    private var activeRequestIDs: Set<String> = []
    private var pendingRequestIDs: Set<String> = []
    private var assignmentTasks: [String: Task<Void, Never>] = [:]

    public init(
        transport: any EgressTransport,
        identity: EgressIdentity,
        capabilities: EgressCapabilities = EgressCapabilities(),
        executor: any EgressExecutor,
        bodyReferences: (any EgressBodyReferenceResolver)? = nil,
        configuration: EgressWorkerConfiguration = EgressWorkerConfiguration()
    ) throws {
        try EgressProtocol.validateSubjectToken(identity.workerID)
        guard identity.privateKeySeed.count == 32 else {
            throw EgressWorkerError.invalidConfiguration(
                "Ed25519 private-key seed must contain 32 bytes"
            )
        }
        guard configuration.heartbeatInterval.isFinite,
            configuration.heartbeatInterval > 0,
            configuration.registrationTimeout.isFinite,
            configuration.registrationTimeout > 0,
            configuration.heartbeatTimeout.isFinite,
            configuration.heartbeatTimeout > 0,
            configuration.registrationBackoffMinimum.isFinite,
            configuration.registrationBackoffMinimum > 0,
            configuration.registrationBackoffMaximum.isFinite,
            configuration.registrationBackoffMaximum
                >= configuration.registrationBackoffMinimum,
            configuration.frameIdleTimeout.isFinite,
            configuration.frameIdleTimeout > 0,
            configuration.drainTimeout.isFinite,
            configuration.drainTimeout >= 0,
            configuration.zeroBodyReferenceGracePeriod.isFinite,
            configuration.zeroBodyReferenceGracePeriod >= 0,
            configuration.responseFrameBytes > 0,
            configuration.maximumRequestBodyBytes >= 0,
            configuration.maximumFramePayloadBytes > 65_536,
            configuration.responseFrameBytes
                <= configuration.maximumFramePayloadBytes - 65_536
        else {
            throw EgressWorkerError.invalidConfiguration("Worker timing or size option is invalid")
        }

        self.transport = transport
        self.identity = identity
        self.capabilities = capabilities
        self.executor = executor
        self.bodyReferences = bodyReferences
        self.configuration = configuration
        draining = capabilities.initialDraining
    }

    public var activeRequests: UInt32 {
        UInt32(clamping: activeRequestIDs.count)
    }

    public var isDraining: Bool {
        draining
    }

    /// Rejects or resumes new assignments without interrupting active work.
    public func setDraining(_ draining: Bool) {
        self.draining = draining
    }

    /// Registers and serves assignments until the calling task is cancelled.
    public func run() async throws {
        guard !running else {
            throw EgressWorkerError.invalidConfiguration("Worker is already running")
        }
        running = true
        acceptingAssignments = true
        draining = capabilities.initialDraining
        defer { running = false }

        var backoff = configuration.registrationBackoffMinimum

        while !Task.isCancelled {
            do {
                let registeredSession = try await register()
                sessionID = registeredSession
                backoff = configuration.registrationBackoffMinimum
                let lost = try await runSession(registeredSession)
                sessionID = nil
                if !lost {
                    break
                }
                await stopAssignments(permanently: false)
            } catch is CancellationError {
                break
            } catch let error as EgressWorkerError {
                if case .invalidConfiguration = error {
                    throw error
                }
                try await sleep(seconds: backoff)
                backoff = min(backoff * 2, configuration.registrationBackoffMaximum)
            } catch {
                try await sleep(seconds: backoff)
                backoff = min(backoff * 2, configuration.registrationBackoffMaximum)
            }
        }

        if let sessionID {
            try? await heartbeat(sessionID: sessionID, forceDraining: true)
        }
        await stopAssignments(permanently: true)
        sessionID = nil
    }

    private func register() async throws -> String {
        let request = try EgressProtocol.registerRequest(
            identity: identity,
            capabilities: capabilities
        )
        let envelope = EgressProtocol.envelope(payload: .registerRequest(request))
        let responseData: Data
        do {
            responseData = try await transport.request(
                subject: EgressProtocol.registrationSubject,
                payload: EgressProtocol.encode(envelope),
                timeout: configuration.registrationTimeout
            )
        } catch {
            throw EgressWorkerError.transport(String(describing: error))
        }

        let response = try EgressProtocol.decode(responseData)
        guard response.protocolMajor == StrawEgressProtocol.major,
            response.protocolMinor == StrawEgressProtocol.minor,
            case .registerAck(let ack)? = response.payload
        else {
            throw EgressWorkerError.protocolViolation("Registration acknowledgement is missing")
        }
        guard ack.ok else {
            throw EgressWorkerError.registrationRejected(ack.error)
        }
        guard !ack.sessionID.isEmpty else {
            throw EgressWorkerError.protocolViolation(
                "Registration succeeded without a session identifier"
            )
        }
        return ack.sessionID
    }

    private func runSession(_ sessionID: String) async throws -> Bool {
        let subject = try EgressProtocol.assignmentSubject(
            workerID: identity.workerID,
            sessionID: sessionID
        )
        let subscription = try await transport.subscribe(subject: subject) { [weak self] message in
            await self?.handleAssignment(message, sessionID: sessionID)
        }
        do {
            try await transport.flush()
        } catch {
            await subscription.unsubscribe()
            throw EgressWorkerError.transport(String(describing: error))
        }

        do {
            do {
                try await heartbeat(sessionID: sessionID)
            } catch EgressWorkerError.heartbeatRejected {
                await subscription.unsubscribe()
                return true
            } catch {
                // A later heartbeat can recover a transient transport failure.
            }

            while !Task.isCancelled {
                try await sleep(seconds: configuration.heartbeatInterval)
                do {
                    try await heartbeat(sessionID: sessionID)
                } catch EgressWorkerError.heartbeatRejected {
                    await subscription.unsubscribe()
                    return true
                } catch {
                    continue
                }
            }
        } catch {
            await subscription.unsubscribe()
            throw error
        }

        try? await heartbeat(sessionID: sessionID, forceDraining: true)
        await subscription.unsubscribe()
        return false
    }

    private func heartbeat(sessionID: String, forceDraining: Bool = false) async throws {
        let active = UInt32(clamping: activeRequestIDs.count)
        var request = Straw_V1_HeartbeatRequest()
        request.workerID = identity.workerID
        request.sessionID = sessionID
        request.health = .ready
        request.activeRequests = active
        request.maxConcurrency = capabilities.maxConcurrency
        request.availableCapacity = availableCapacity(active: active)
        request.draining = forceDraining || draining
        request.workerTimestampMs = Int64(Date().timeIntervalSince1970 * 1_000)

        let envelope = EgressProtocol.envelope(payload: .heartbeatRequest(request))
        let responseData: Data
        do {
            responseData = try await transport.request(
                subject: EgressProtocol.heartbeatSubject,
                payload: EgressProtocol.encode(envelope),
                timeout: configuration.heartbeatTimeout
            )
        } catch {
            throw EgressWorkerError.transport(String(describing: error))
        }
        let response = try EgressProtocol.decode(responseData)
        guard response.protocolMajor == StrawEgressProtocol.major,
            response.protocolMinor == StrawEgressProtocol.minor,
            case .heartbeatAck(let ack)? = response.payload
        else {
            throw EgressWorkerError.protocolViolation("Heartbeat acknowledgement is missing")
        }
        guard ack.ok else {
            throw EgressWorkerError.heartbeatRejected(ack.error)
        }
    }

    private func handleAssignment(_ message: EgressTransportMessage, sessionID: String) async {
        guard let replySubject = message.replySubject else { return }
        guard message.payload.count <= configuration.maximumFramePayloadBytes else {
            await reply(
                subject: replySubject,
                source: nil,
                code: .assignAckRejectedError,
                error: "assignment_too_large"
            )
            return
        }

        let envelope: Straw_V1_Envelope
        do {
            envelope = try EgressProtocol.decode(message.payload)
        } catch {
            await reply(
                subject: replySubject,
                source: nil,
                code: .assignAckRejectedError,
                error: "invalid_envelope"
            )
            return
        }

        guard envelope.protocolMajor == StrawEgressProtocol.major,
            envelope.protocolMinor <= StrawEgressProtocol.minor,
            case .assignRequest(let assignment)? = envelope.payload,
            !envelope.requestID.isEmpty,
            acceptingAssignments,
            !activeRequestIDs.contains(envelope.requestID)
        else {
            await reply(
                subject: replySubject,
                source: envelope,
                code: .assignAckRejectedError,
                error: "invalid_assignment"
            )
            return
        }

        var code = EgressProtocol.evaluateAssignment(
            assignment,
            capacity: capacitySnapshot()
        )
        guard code == .assignAckAccepted else {
            await reply(subject: replySubject, source: envelope, code: code)
            return
        }

        let inbox = EgressFrameInbox()
        let responseSubject: String
        let streamSubscription: any EgressSubscription
        do {
            let maximumFramePayloadBytes = configuration.maximumFramePayloadBytes
            let requestSubject = try EgressProtocol.streamSubject(
                requestID: envelope.requestID,
                workerID: identity.workerID,
                sessionID: sessionID,
                direction: .controlToExecutor
            )
            responseSubject = try EgressProtocol.streamSubject(
                requestID: envelope.requestID,
                workerID: identity.workerID,
                sessionID: sessionID,
                direction: .executorToControl
            )
            streamSubscription = try await transport.subscribe(subject: requestSubject) { message in
                if message.payload.count <= maximumFramePayloadBytes {
                    await inbox.yield(message.payload)
                } else {
                    await inbox.overflow()
                }
            }
            try await transport.flush()
        } catch {
            await reply(
                subject: replySubject,
                source: envelope,
                code: .assignAckRejectedError,
                error: "stream_subscription_failed"
            )
            return
        }

        code = EgressProtocol.evaluateAssignment(assignment, capacity: capacitySnapshot())
        guard code == .assignAckAccepted,
            !activeRequestIDs.contains(envelope.requestID)
        else {
            await streamSubscription.unsubscribe()
            await reply(
                subject: replySubject,
                source: envelope,
                code: code == .assignAckAccepted ? .assignAckRejectedError : code,
                error: code == .assignAckAccepted ? "duplicate_request" : ""
            )
            return
        }

        activeRequestIDs.insert(envelope.requestID)
        pendingRequestIDs.insert(envelope.requestID)
        let requestID = envelope.requestID
        let admission = EgressAdmissionGate()
        let task = Task { [weak self] in
            guard await admission.wait() else {
                await inbox.finish()
                await streamSubscription.unsubscribe()
                await self?.finishAssignment(requestID)
                return
            }
            guard let self else {
                await inbox.finish()
                await streamSubscription.unsubscribe()
                return
            }
            await self.executeAssignment(
                assignment,
                envelope: envelope,
                inbox: inbox,
                responseSubject: responseSubject
            )
            await inbox.finish()
            await streamSubscription.unsubscribe()
            await self.finishAssignment(requestID)
        }
        assignmentTasks[requestID] = task

        let acknowledged = await reply(
            subject: replySubject,
            source: envelope,
            code: .assignAckAccepted
        )
        pendingRequestIDs.remove(requestID)
        let resolved = await admission.resolve(acknowledged)
        if acknowledged, !resolved {
            let writer = EgressResponseWriter(
                transport: transport,
                subject: responseSubject,
                source: envelope,
                attempt: assignment.attempt
            )
            try? await writer.cancel(reason: "worker_shutdown")
        }
    }

    private func executeAssignment(
        _ assignment: Straw_V1_AssignRequest,
        envelope: Straw_V1_Envelope,
        inbox: EgressFrameInbox,
        responseSubject: String
    ) async {
        let writer = EgressResponseWriter(
            transport: transport,
            subject: responseSubject,
            source: envelope,
            attempt: assignment.attempt
        )
        var validator = EgressStreamValidator(
            attempt: assignment.attempt,
            initialUploadCredit: assignment.initialUploadCreditBytes
        )

        do {
            let request = try await readRequest(
                assignment,
                envelope: envelope,
                inbox: inbox,
                writer: writer,
                validator: &validator
            )
            try await execute(
                request,
                assignment: assignment,
                envelope: envelope,
                inbox: inbox,
                writer: writer,
                validator: validator
            )
        } catch let cancellation as EgressControlCancellation {
            try? await writer.cancel(reason: cancellation.reason)
        } catch let failure as EgressExecutionError {
            try? await writer.fail(failure.protobuf())
        } catch is CancellationError {
            try? await writer.cancel(reason: "worker_shutdown")
        } catch {
            var frame = Straw_V1_ErrorFrame()
            frame.code = .protocolError
            frame.category = .transport
            frame.message = "Worker protocol error"
            frame.details = ["fact": "worker_protocol_error"]
            try? await writer.fail(frame)
        }
    }

    private func readRequest(
        _ assignment: Straw_V1_AssignRequest,
        envelope: Straw_V1_Envelope,
        inbox: EgressFrameInbox,
        writer: EgressResponseWriter,
        validator: inout EgressStreamValidator
    ) async throws -> EgressRequest {
        guard assignment.expectedUploadBytes >= 0 else {
            throw EgressWorkerError.protocolViolation("Expected upload size is negative")
        }
        let expected = UInt64(assignment.expectedUploadBytes)
        var start: Straw_V1_RequestStart?
        var body = Data()
        var bodyRepresentation: EgressRequestBodyRepresentation?
        var awaitingZeroBodyReference = expected == 0 && bodyReferences != nil

        while start == nil || UInt64(body.count) < expected || awaitingZeroBodyReference {
            var timeout = requestFrameTimeout(
                deadlineUnixMilliseconds: envelope.deadlineUnixMs
            )
            guard timeout > 0 else {
                throw EgressControlCancellation(reason: "deadline_exceeded")
            }
            if start != nil, awaitingZeroBodyReference {
                timeout = min(timeout, configuration.zeroBodyReferenceGracePeriod)
            }
            switch await inbox.next(timeout: timeout) {
            case .timedOut:
                if start != nil, awaitingZeroBodyReference {
                    awaitingZeroBodyReference = false
                    continue
                }
                if envelope.deadlineUnixMs > 0,
                    envelope.deadlineUnixMs <= Int64(Date().timeIntervalSince1970 * 1_000)
                {
                    throw EgressControlCancellation(reason: "deadline_exceeded")
                }
                throw EgressWorkerError.protocolViolation("Request stream timed out")
            case .overflowed:
                throw EgressWorkerError.protocolViolation("Request stream buffer overflowed")
            case .closed:
                throw CancellationError()
            case .frame(let payload):
                switch try validator.accept(payload) {
                case .duplicate:
                    continue
                case .accepted(let frame):
                    guard let framePayload = frame.payload else {
                        throw EgressWorkerError.protocolViolation("Stream frame has no payload")
                    }
                    switch framePayload {
                    case .requestStart(let value):
                        guard start == nil, value.mode == .decodedHTTP else {
                            throw EgressWorkerError.protocolViolation("Invalid request start")
                        }
                        start = value
                    case .data(let value):
                        guard start != nil else {
                            throw EgressWorkerError.protocolViolation(
                                "Request data arrived before request start"
                            )
                        }
                        guard bodyRepresentation != .reference else {
                            throw EgressWorkerError.protocolViolation(
                                "Inline data cannot follow a body reference"
                            )
                        }
                        bodyRepresentation = .inline
                        awaitingZeroBodyReference = false
                        guard
                            body.count <= configuration.maximumRequestBodyBytes
                                - value.data.count
                        else {
                            throw EgressExecutionError(
                                code: .bodyTooLarge,
                                category: .streaming,
                                details: ["fact": "inline_request_body_too_large"]
                            )
                        }
                        body.append(value.data)
                        try await writer.sendUploadCredit(UInt64(value.data.count))
                        validator.grantUploadCredit(UInt64(value.data.count))
                    case .bodyRef(let reference):
                        guard start != nil, body.isEmpty, bodyRepresentation == nil,
                            let bodyReferences
                        else {
                            throw EgressExecutionError(
                                code: .bodyRefUnavailable,
                                category: .streaming,
                                details: ["fact": "body_ref_unsupported"]
                            )
                        }
                        guard reference.expectedSizeBytes == expected,
                            reference.expectedSizeBytes
                                <= UInt64(configuration.maximumRequestBodyBytes)
                        else {
                            throw EgressExecutionError(
                                code: .bodyRefUnavailable,
                                category: .streaming,
                                details: ["fact": "body_ref_size_invalid"]
                            )
                        }
                        bodyRepresentation = .reference
                        awaitingZeroBodyReference = false
                        body = try await resolveBodyReference(
                            resolver: bodyReferences,
                            reference,
                            deploymentID: envelope.deploymentID,
                            requestID: envelope.requestID,
                            envelope: envelope,
                            inbox: inbox,
                            validator: &validator
                        )
                        guard body.count <= configuration.maximumRequestBodyBytes else {
                            throw EgressExecutionError(
                                code: .bodyTooLarge,
                                category: .streaming,
                                details: ["fact": "body_ref_too_large"]
                            )
                        }
                    case .cancel(let cancellation):
                        throw EgressControlCancellation(reason: cancellation.reason)
                    case .credit:
                        continue
                    default:
                        throw EgressWorkerError.protocolViolation(
                            "Unexpected frame while reading request body"
                        )
                    }
                }
            }
        }

        guard UInt64(body.count) == expected, let start else {
            throw EgressWorkerError.protocolViolation("Request body size does not match assignment")
        }
        return EgressRequest(
            requestID: envelope.requestID,
            deploymentID: envelope.deploymentID,
            traceID: envelope.traceID,
            attempt: assignment.attempt,
            start: start,
            body: body
        )
    }

    private func resolveBodyReference(
        resolver: any EgressBodyReferenceResolver,
        _ reference: Straw_V1_BodyRefFrame,
        deploymentID: String,
        requestID: String,
        envelope: Straw_V1_Envelope,
        inbox: EgressFrameInbox,
        validator: inout EgressStreamValidator
    ) async throws -> Data {
        let resolution = EgressBodyResolution()
        let task = Task {
            do {
                let body = try await resolver.resolve(
                    reference,
                    deploymentID: deploymentID,
                    requestID: requestID
                )
                await resolution.complete(.success(body))
            } catch is CancellationError {
                await resolution.complete(.cancelled)
            } catch let failure as EgressExecutionError {
                await resolution.complete(.failure(failure))
            } catch {
                await resolution.complete(
                    .failure(
                        EgressExecutionError(
                            code: .bodyRefUnavailable,
                            category: .streaming,
                            details: ["fact": "body_ref_download_failed"]
                        )
                    )
                )
            }
        }
        defer { task.cancel() }

        while true {
            if let result = await resolution.result {
                switch result {
                case .success(let body):
                    return body
                case .failure(let failure):
                    throw failure
                case .cancelled:
                    throw CancellationError()
                }
            }

            let remaining = requestFrameTimeout(
                deadlineUnixMilliseconds: envelope.deadlineUnixMs
            )
            guard remaining > 0 else {
                throw EgressControlCancellation(reason: "deadline_exceeded")
            }
            switch await inbox.next(timeout: min(remaining, 0.05)) {
            case .timedOut:
                continue
            case .overflowed:
                throw EgressWorkerError.protocolViolation("Request stream buffer overflowed")
            case .closed:
                throw CancellationError()
            case .frame(let payload):
                switch try validator.accept(payload) {
                case .duplicate:
                    continue
                case .accepted(let frame):
                    switch frame.payload {
                    case .credit:
                        continue
                    case .cancel(let cancellation):
                        throw EgressControlCancellation(reason: cancellation.reason)
                    default:
                        throw EgressWorkerError.protocolViolation(
                            "Unexpected frame during body reference download"
                        )
                    }
                }
            }
        }
    }

    private func execute(
        _ request: EgressRequest,
        assignment: Straw_V1_AssignRequest,
        envelope: Straw_V1_Envelope,
        inbox: EgressFrameInbox,
        writer: EgressResponseWriter,
        validator: EgressStreamValidator
    ) async throws {
        let credit = EgressCreditGate(initialCredit: assignment.initialDownloadCreditBytes)
        do {
            try await withThrowingTaskGroup(of: Void.self) { group in
                group.addTask { [executor, configuration] in
                    try await Self.publishResponse(
                        executor: executor,
                        request: request,
                        writer: writer,
                        credit: credit,
                        chunkBytes: configuration.responseFrameBytes
                    )
                }
                group.addTask { [configuration] in
                    var validator = validator
                    while true {
                        switch await inbox.next(timeout: configuration.frameIdleTimeout) {
                        case .timedOut:
                            throw EgressWorkerError.protocolViolation("Response stream timed out")
                        case .overflowed:
                            throw EgressWorkerError.protocolViolation(
                                "Response stream buffer overflowed"
                            )
                        case .closed:
                            throw CancellationError()
                        case .frame(let payload):
                            switch try validator.accept(payload) {
                            case .duplicate:
                                continue
                            case .accepted(let frame):
                                switch frame.payload {
                                case .credit(let value):
                                    await credit.grant(value.downloadCreditBytes)
                                case .cancel(let value):
                                    throw EgressControlCancellation(reason: value.reason)
                                default:
                                    throw EgressWorkerError.protocolViolation(
                                        "Unexpected frame during response"
                                    )
                                }
                            }
                        }
                    }
                }
                if envelope.deadlineUnixMs > 0 {
                    group.addTask {
                        let delay = max(
                            0,
                            Double(envelope.deadlineUnixMs) / 1_000
                                - Date().timeIntervalSince1970
                        )
                        try await sleep(seconds: delay)
                        throw EgressControlCancellation(reason: "deadline_exceeded")
                    }
                }

                do {
                    _ = try await group.next()
                    group.cancelAll()
                    while try await group.next() != nil {}
                } catch {
                    group.cancelAll()
                    while (try? await group.next()) != nil {}
                    throw error
                }
            }
        } catch let cancellation as EgressControlCancellation {
            throw cancellation
        } catch is CancellationError {
            throw CancellationError()
        }
    }

    private static func publishResponse(
        executor: any EgressExecutor,
        request: EgressRequest,
        writer: EgressResponseWriter,
        credit: EgressCreditGate,
        chunkBytes: Int
    ) async throws {
        do {
            let expectedProxyID =
                request.start.hasUpstreamProxy
                ? request.start.upstreamProxy.upstreamProxyID : ""
            let context = EgressExecutionContext { outbound in
                guard !outbound.targetHost.isEmpty,
                    outbound.targetPort > 0,
                    outbound.upstreamProxyID == expectedProxyID,
                    request.start.fingerprintInstruction.isEmpty
                        || outbound.executedFingerprintProfile
                            == request.start.fingerprintInstruction
                else {
                    throw EgressExecutionError(
                        code: .executorInternalError,
                        details: ["fact": "invalid_outbound_evidence"]
                    )
                }
                try await writer.outbound(outbound)
            }
            let response = try await executor.execute(request, context: context)
            guard await context.hasReportedOutbound else {
                throw EgressExecutionError(
                    code: .executorInternalError,
                    details: ["fact": "missing_outbound_evidence"]
                )
            }
            try await writer.start(status: response.status, headers: response.headers)
            for try await part in response.body {
                var index = part.startIndex
                while index < part.endIndex {
                    try Task.checkCancellation()
                    let available = min(chunkBytes, part.distance(from: index, to: part.endIndex))
                    let count = try await credit.take(maximum: available)
                    let end = part.index(index, offsetBy: count)
                    try await writer.data(Data(part[index..<end]))
                    index = end
                }
            }
            try await writer.trailers(response.trailers)
            try await writer.finish()
        } catch let failure as EgressExecutionError {
            try await writer.fail(failure.protobuf())
        } catch is CancellationError {
            throw CancellationError()
        } catch {
            var frame = Straw_V1_ErrorFrame()
            frame.code = .executorInternalError
            frame.category = .egress
            frame.message = "Executor failed"
            frame.details = ["fact": "executor_failed"]
            try await writer.fail(frame)
        }
    }

    @discardableResult
    private func reply(
        subject: String,
        source: Straw_V1_Envelope?,
        code: Straw_V1_AssignAckCode,
        error: String = ""
    ) async -> Bool {
        var ack = Straw_V1_AssignAck()
        ack.code = code
        ack.error = error
        let envelope = EgressProtocol.envelope(copying: source, payload: .assignAck(ack))
        do {
            try await transport.publish(subject: subject, payload: EgressProtocol.encode(envelope))
            return true
        } catch {
            return false
        }
    }

    private func capacitySnapshot() -> EgressCapacity {
        EgressCapacity(
            draining: draining,
            activeRequests: UInt32(clamping: activeRequestIDs.count),
            maxConcurrency: capabilities.maxConcurrency,
            supportedModes: [.decodedHTTP]
        )
    }

    private func availableCapacity(active: UInt32) -> UInt32 {
        guard capabilities.maxConcurrency > 0, active < capabilities.maxConcurrency else {
            return 0
        }
        return capabilities.maxConcurrency - active
    }

    private func requestFrameTimeout(deadlineUnixMilliseconds: Int64) -> TimeInterval {
        guard deadlineUnixMilliseconds > 0 else {
            return configuration.frameIdleTimeout
        }
        let remaining =
            Double(deadlineUnixMilliseconds) / 1_000 - Date().timeIntervalSince1970
        return min(configuration.frameIdleTimeout, max(remaining, 0))
    }

    private func finishAssignment(_ requestID: String) {
        activeRequestIDs.remove(requestID)
        assignmentTasks.removeValue(forKey: requestID)
    }

    private func stopAssignments(permanently: Bool) async {
        let previousDraining = draining
        draining = true
        acceptingAssignments = false
        let deadline = Date().addingTimeInterval(configuration.drainTimeout)
        while !assignmentTasks.isEmpty || !pendingRequestIDs.isEmpty, Date() < deadline {
            await uncancelledSleep(nanoseconds: 50_000_000)
        }
        let tasks = Array(assignmentTasks.values)
        for task in tasks {
            task.cancel()
        }
        for task in tasks {
            await task.value
        }
        assignmentTasks.removeAll()
        activeRequestIDs.removeAll()
        pendingRequestIDs.removeAll()
        if !permanently {
            draining = previousDraining
            acceptingAssignments = true
        }
    }
}

private struct EgressControlCancellation: Error, Sendable {
    let reason: String
}

private enum EgressRequestBodyRepresentation {
    case inline
    case reference
}

private enum EgressBodyResolutionResult: Sendable {
    case success(Data)
    case failure(EgressExecutionError)
    case cancelled
}

private actor EgressBodyResolution {
    private(set) var result: EgressBodyResolutionResult?

    func complete(_ result: EgressBodyResolutionResult) {
        guard self.result == nil else { return }
        self.result = result
    }
}

private actor EgressAdmissionGate {
    private var result: Bool?
    private var waiter: CheckedContinuation<Bool, Never>?

    func wait() async -> Bool {
        if let result {
            return result
        }
        if Task.isCancelled {
            return false
        }
        return await withTaskCancellationHandler {
            await withCheckedContinuation { continuation in
                if let result {
                    continuation.resume(returning: result)
                } else {
                    waiter = continuation
                }
            }
        } onCancel: {
            Task { await self.cancel() }
        }
    }

    @discardableResult
    func resolve(_ result: Bool) -> Bool {
        guard self.result == nil else { return false }
        self.result = result
        waiter?.resume(returning: result)
        waiter = nil
        return true
    }

    private func cancel() {
        resolve(false)
    }
}

private func sleep(seconds: TimeInterval) async throws {
    guard seconds > 0 else {
        try Task.checkCancellation()
        return
    }
    let maximumSeconds = Double(UInt64.max) / 1_000_000_000
    let nanoseconds = seconds >= maximumSeconds ? UInt64.max : UInt64(seconds * 1_000_000_000)
    try await Task.sleep(nanoseconds: nanoseconds)
}

private func uncancelledSleep(nanoseconds: UInt64) async {
    await Task.detached {
        try? await Task.sleep(nanoseconds: nanoseconds)
    }.value
}
