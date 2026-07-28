import Foundation
import StrawProtos
import XCTest

@testable import StrawEgress

final class EgressTests: XCTestCase {
    func testSubjectsAndAssignmentAdmission() throws {
        XCTAssertEqual(EgressProtocol.registrationSubject, "straw.v1.control.register")
        XCTAssertEqual(
            try EgressProtocol.workerInboxPrefix(workerID: "worker_1"),
            "_INBOX.wrk.worker_1"
        )
        XCTAssertEqual(
            try EgressProtocol.assignmentSubject(workerID: "worker", sessionID: "session"),
            "straw.v1.executor.worker.session.assign"
        )
        XCTAssertEqual(
            try EgressProtocol.streamSubject(
                requestID: "request",
                workerID: "worker",
                sessionID: "session",
                direction: .executorToControl
            ),
            "straw.v1.req.request.worker.session.e2c"
        )
        XCTAssertThrowsError(try EgressProtocol.validateSubjectToken("unsafe.token"))

        var assignment = Straw_V1_AssignRequest()
        assignment.mode = .decodedHTTP
        XCTAssertEqual(
            EgressProtocol.evaluateAssignment(
                assignment,
                capacity: EgressCapacity(activeRequests: 1, maxConcurrency: 1)
            ),
            .assignAckRejectedCapacity
        )
        XCTAssertEqual(
            EgressProtocol.evaluateAssignment(
                assignment,
                capacity: EgressCapacity(draining: true)
            ),
            .assignAckRejectedDraining
        )
        assignment.mode = .rawTunnel
        XCTAssertEqual(
            EgressProtocol.evaluateAssignment(assignment, capacity: EgressCapacity()),
            .assignAckRejectedUnsupported
        )
    }

    func testRegistrationRequestUsesProtocolMinorTwoAndFreshSigningMaterial() throws {
        let identity = identity()
        let capabilities = EgressCapabilities(
            allowedPools: [
                EgressPool(
                    deploymentID: "deployment",
                    poolID: "pool",
                    upstreamProxyID: "proxy"
                )
            ],
            supportedFingerprintProfiles: ["chrome_120"],
            stableEgressIdentity: "stable",
            maxConcurrency: 4,
            softwareVersion: "test"
        )

        let first = try EgressProtocol.registerRequest(
            identity: identity,
            capabilities: capabilities,
            now: Date(timeIntervalSince1970: 1_700_000_000)
        )
        let second = try EgressProtocol.registerRequest(
            identity: identity,
            capabilities: capabilities,
            now: Date(timeIntervalSince1970: 1_700_000_000)
        )

        XCTAssertEqual(first.protocolMajor, 1)
        XCTAssertEqual(first.protocolMinor, 2)
        XCTAssertEqual(first.allowedPools.first?.upstreamProxyID, "proxy")
        XCTAssertEqual(first.stableEgressIdentity, "stable")
        XCTAssertEqual(first.nonce.count, 16)
        XCTAssertNotEqual(first.nonce, second.nonce)
        XCTAssertEqual(first.signedToken.count, 64)
    }

    func testInvalidAndConcurrentRuntimeConfigurationIsRejected() async throws {
        XCTAssertThrowsError(
            try EgressWorker(
                transport: FakeTransport(),
                identity: identity(),
                executor: RecordingExecutor(),
                configuration: EgressWorkerConfiguration(heartbeatInterval: .infinity)
            )
        )

        let transport = FakeTransport()
        let worker = try EgressWorker(
            transport: transport,
            identity: identity(),
            executor: RecordingExecutor(),
            configuration: EgressWorkerConfiguration(heartbeatInterval: 60)
        )
        let firstRun = Task { try await worker.run() }
        let assignmentSubject = try EgressProtocol.assignmentSubject(
            workerID: "worker",
            sessionID: "session"
        )
        try await eventually { await transport.hasSubscription(assignmentSubject) }

        do {
            try await worker.run()
            XCTFail("Expected concurrent run rejection")
        } catch let error as EgressWorkerError {
            XCTAssertEqual(error, .invalidConfiguration("Worker is already running"))
        }
        firstRun.cancel()
        try await firstRun.value
    }

    func testStreamValidatorAcceptsDuplicatesAndReplenishedCredit() throws {
        var validator = EgressStreamValidator(attempt: 2, initialUploadCredit: 3)
        let first = try streamEnvelope(
            sequence: 1,
            attempt: 2,
            payload: .data(dataFrame(offset: 0, data: Data("abc".utf8)))
        )
        guard case .accepted = try validator.accept(first) else {
            return XCTFail("Expected accepted frame")
        }
        guard case .duplicate = try validator.accept(first) else {
            return XCTFail("Expected duplicate frame")
        }

        validator.grantUploadCredit(2)
        let second = try streamEnvelope(
            sequence: 2,
            attempt: 2,
            payload: .data(dataFrame(offset: 3, data: Data("de".utf8)))
        )
        guard case .accepted = try validator.accept(second) else {
            return XCTFail("Expected accepted frame")
        }

        let gap = try streamEnvelope(
            sequence: 4,
            attempt: 2,
            payload: .credit(Straw_V1_CreditFrame())
        )
        XCTAssertThrowsError(try validator.accept(gap))
    }

    func testInvalidExecutorErrorCodeIsSanitized() {
        let frame = EgressExecutionError(
            code: .authFailure,
            message: "must not escape"
        ).protobuf()
        XCTAssertEqual(frame.code, .executorInternalError)
        XCTAssertEqual(frame.details["fact"], "invalid_executor_error_code")
        XCTAssertTrue(frame.message.isEmpty)
    }

    func testBodyReferenceRejectsObjectOutsideRequestScope() async {
        var object = Straw_V1_S3BodyRef()
        object.objectKey = "deployment/other/request/request/request/body"
        object.signedURL = "https://example.com/body"
        var reference = Straw_V1_BodyRefFrame()
        reference.s3 = object

        do {
            _ = try await EgressHTTPBodyReferenceResolver().resolve(
                reference,
                deploymentID: "deployment",
                requestID: "request"
            )
            XCTFail("Expected scope rejection")
        } catch let error as EgressExecutionError {
            XCTAssertEqual(error.code, .bodyRefUnavailable)
            XCTAssertEqual(error.details["fact"], "body_ref_scope_mismatch")
        } catch {
            XCTFail("Unexpected error: \(error)")
        }
    }

    func testZeroByteBodyReferenceIsConsumed() async throws {
        let transport = FakeTransport()
        let resolver = EmptyBodyResolver()
        let executor = RecordingExecutor()
        let worker = try EgressWorker(
            transport: transport,
            identity: identity(),
            executor: executor,
            bodyReferences: resolver,
            configuration: EgressWorkerConfiguration(
                heartbeatInterval: 60,
                frameIdleTimeout: 1,
                zeroBodyReferenceGracePeriod: 0.1
            )
        )
        let runTask = Task { try await worker.run() }
        let assignmentSubject = try EgressProtocol.assignmentSubject(
            workerID: "worker",
            sessionID: "session"
        )
        try await eventually { await transport.hasSubscription(assignmentSubject) }

        var assignment = Straw_V1_AssignRequest()
        assignment.mode = .decodedHTTP
        assignment.attempt = 1
        var envelope = Straw_V1_Envelope()
        envelope.requestID = "empty-reference"
        envelope.deploymentID = "deployment"
        envelope.protocolMajor = 1
        envelope.protocolMinor = 2
        envelope.attempt = 1
        envelope.assignRequest = assignment
        await transport.deliver(
            subject: assignmentSubject,
            message: EgressTransportMessage(
                subject: assignmentSubject,
                replySubject: "_INBOX.empty-reference",
                payload: try EgressProtocol.encode(envelope)
            )
        )

        let requestStream = try EgressProtocol.streamSubject(
            requestID: envelope.requestID,
            workerID: "worker",
            sessionID: "session",
            direction: .controlToExecutor
        )
        let responseStream = try EgressProtocol.streamSubject(
            requestID: envelope.requestID,
            workerID: "worker",
            sessionID: "session",
            direction: .executorToControl
        )
        try await eventually { await transport.hasSubscription(requestStream) }

        var start = Straw_V1_RequestStart()
        start.mode = .decodedHTTP
        await transport.deliver(
            subject: requestStream,
            message: EgressTransportMessage(
                subject: requestStream,
                payload: try streamEnvelope(
                    sequence: 1,
                    attempt: 1,
                    payload: .requestStart(start),
                    source: envelope
                )
            )
        )
        var reference = Straw_V1_BodyRefFrame()
        reference.expectedSizeBytes = 0
        await transport.deliver(
            subject: requestStream,
            message: EgressTransportMessage(
                subject: requestStream,
                payload: try streamEnvelope(
                    sequence: 2,
                    attempt: 1,
                    payload: .bodyRef(reference),
                    source: envelope
                )
            )
        )

        try await eventually {
            let frames = try await transport.streamFrames(subject: responseStream)
            return frames.contains { frame in
                if case .end = frame.payload { return true }
                return false
            }
        }
        let resolverCalls = await resolver.calls
        let requests = await executor.requests
        XCTAssertEqual(resolverCalls, 1)
        XCTAssertEqual(requests.first?.body, Data())

        runTask.cancel()
        try await runTask.value
    }

    func testWorkerRegistersHeartbeatsAndExecutesDecodedRequest() async throws {
        let transport = FakeTransport()
        let executor = RecordingExecutor()
        let worker = try EgressWorker(
            transport: transport,
            identity: identity(),
            capabilities: EgressCapabilities(maxConcurrency: 1, softwareVersion: "tests"),
            executor: executor,
            configuration: EgressWorkerConfiguration(
                heartbeatInterval: 60,
                registrationBackoffMinimum: 0.01,
                registrationBackoffMaximum: 0.02,
                frameIdleTimeout: 1,
                responseFrameBytes: 3
            )
        )

        let runTask = Task {
            try await worker.run()
        }
        let assignmentSubject = try EgressProtocol.assignmentSubject(
            workerID: "worker",
            sessionID: "session"
        )
        try await eventually {
            await transport.hasSubscription(assignmentSubject)
        }

        var assignment = Straw_V1_AssignRequest()
        assignment.mode = .decodedHTTP
        assignment.expectedUploadBytes = 5
        assignment.attempt = 1
        assignment.initialUploadCreditBytes = 5
        assignment.initialDownloadCreditBytes = 3

        var envelope = Straw_V1_Envelope()
        envelope.requestID = "request"
        envelope.deploymentID = "deployment"
        envelope.traceID = "trace"
        envelope.protocolMajor = 1
        envelope.protocolMinor = 2
        envelope.attempt = 1
        envelope.assignRequest = assignment

        await transport.deliver(
            subject: assignmentSubject,
            message: EgressTransportMessage(
                subject: assignmentSubject,
                replySubject: "_INBOX.assignment",
                payload: try EgressProtocol.encode(envelope)
            )
        )

        let requestStream = try EgressProtocol.streamSubject(
            requestID: "request",
            workerID: "worker",
            sessionID: "session",
            direction: .controlToExecutor
        )
        let responseStream = try EgressProtocol.streamSubject(
            requestID: "request",
            workerID: "worker",
            sessionID: "session",
            direction: .executorToControl
        )

        try await eventually {
            await transport.hasSubscription(requestStream)
        }
        let events = await transport.events()
        let subscribeIndex = try XCTUnwrap(events.firstIndex(of: "subscribe:\(requestStream)"))
        let ackIndex = try XCTUnwrap(events.firstIndex(of: "publish:_INBOX.assignment"))
        XCTAssertLessThan(subscribeIndex, ackIndex)
        XCTAssertTrue(events[(subscribeIndex + 1)..<ackIndex].contains("flush"))

        var start = Straw_V1_RequestStart()
        start.mode = .decodedHTTP
        start.method = "POST"
        start.url = "https://example.com"
        await transport.deliver(
            subject: requestStream,
            message: EgressTransportMessage(
                subject: requestStream,
                payload: try streamEnvelope(
                    sequence: 1,
                    attempt: 1,
                    payload: .requestStart(start),
                    source: envelope
                )
            )
        )
        await transport.deliver(
            subject: requestStream,
            message: EgressTransportMessage(
                subject: requestStream,
                payload: try streamEnvelope(
                    sequence: 2,
                    attempt: 1,
                    payload: .data(dataFrame(offset: 0, data: Data("hello".utf8))),
                    source: envelope
                )
            )
        )

        try await eventually {
            let frames = try await transport.streamFrames(subject: responseStream)
            return frames.contains { frame in
                if case .data = frame.payload { return true }
                return false
            }
        }
        var credit = Straw_V1_CreditFrame()
        credit.downloadCreditBytes = 8
        await transport.deliver(
            subject: requestStream,
            message: EgressTransportMessage(
                subject: requestStream,
                payload: try streamEnvelope(
                    sequence: 3,
                    attempt: 1,
                    payload: .credit(credit),
                    source: envelope
                )
            )
        )

        try await eventually {
            let frames = try await transport.streamFrames(subject: responseStream)
            return frames.contains { frame in
                if case .end = frame.payload { return true }
                return false
            }
        }

        let received = await executor.requests
        XCTAssertEqual(received.count, 1)
        XCTAssertEqual(received[0].body, Data("hello".utf8))
        let frames = try await transport.streamFrames(subject: responseStream)
        XCTAssertEqual(frames.map(\.streamSeq), Array(1...UInt64(frames.count)))
        XCTAssertTrue(
            frames.contains { frame in
                if case .credit(let value) = frame.payload {
                    return value.uploadCreditBytes == 5
                }
                return false
            })
        XCTAssertEqual(
            frames.compactMap { frame -> UInt32? in
                if case .responseStart(let value) = frame.payload { return value.status }
                return nil
            },
            [201]
        )
        let outboundIndex = try XCTUnwrap(
            frames.firstIndex { frame in
                if case .outboundStart = frame.payload { return true }
                return false
            })
        let responseIndex = try XCTUnwrap(
            frames.firstIndex { frame in
                if case .responseStart = frame.payload { return true }
                return false
            })
        XCTAssertLessThan(outboundIndex, responseIndex)
        XCTAssertEqual(
            frames.compactMap { frame -> Data? in
                if case .data(let value) = frame.payload { return value.data }
                return nil
            }.reduce(into: Data()) { $0.append($1) },
            Data("response".utf8)
        )

        runTask.cancel()
        try await runTask.value
        let subjects = await transport.requestSubjects()
        XCTAssertTrue(subjects.contains(EgressProtocol.registrationSubject))
        XCTAssertTrue(subjects.contains(EgressProtocol.heartbeatSubject))
    }

    func testHeartbeatRejectionCreatesFreshRegistration() async throws {
        let transport = FakeTransport(heartbeatRejections: 1)
        let worker = try EgressWorker(
            transport: transport,
            identity: identity(),
            executor: RecordingExecutor(),
            configuration: EgressWorkerConfiguration(
                heartbeatInterval: 60,
                registrationBackoffMinimum: 0.01,
                registrationBackoffMaximum: 0.02
            )
        )
        let runTask = Task { try await worker.run() }

        try await eventually {
            await transport.requestSubjects().filter {
                $0 == EgressProtocol.registrationSubject
            }.count >= 2
        }

        runTask.cancel()
        try await runTask.value
    }

    func testControlCancellationProducesCancelledTerminal() async throws {
        let transport = FakeTransport()
        let executor = BlockingExecutor()
        let worker = try EgressWorker(
            transport: transport,
            identity: identity(),
            executor: executor,
            configuration: EgressWorkerConfiguration(
                heartbeatInterval: 60,
                frameIdleTimeout: 1,
                drainTimeout: 0
            )
        )
        let runTask = Task { try await worker.run() }
        let assignmentSubject = try EgressProtocol.assignmentSubject(
            workerID: "worker",
            sessionID: "session"
        )
        try await eventually { await transport.hasSubscription(assignmentSubject) }

        var assignment = Straw_V1_AssignRequest()
        assignment.mode = .decodedHTTP
        assignment.attempt = 1
        var envelope = Straw_V1_Envelope()
        envelope.requestID = "cancel-request"
        envelope.protocolMajor = 1
        envelope.protocolMinor = 2
        envelope.attempt = 1
        envelope.assignRequest = assignment
        await transport.deliver(
            subject: assignmentSubject,
            message: EgressTransportMessage(
                subject: assignmentSubject,
                replySubject: "_INBOX.cancel",
                payload: try EgressProtocol.encode(envelope)
            )
        )

        let requestStream = try EgressProtocol.streamSubject(
            requestID: envelope.requestID,
            workerID: "worker",
            sessionID: "session",
            direction: .controlToExecutor
        )
        let responseStream = try EgressProtocol.streamSubject(
            requestID: envelope.requestID,
            workerID: "worker",
            sessionID: "session",
            direction: .executorToControl
        )
        try await eventually { await transport.hasSubscription(requestStream) }

        var start = Straw_V1_RequestStart()
        start.mode = .decodedHTTP
        await transport.deliver(
            subject: requestStream,
            message: EgressTransportMessage(
                subject: requestStream,
                payload: try streamEnvelope(
                    sequence: 1,
                    attempt: 1,
                    payload: .requestStart(start),
                    source: envelope
                )
            )
        )
        try await eventually {
            let frames = try await transport.streamFrames(subject: responseStream)
            return frames.contains { frame in
                if case .outboundStart = frame.payload { return true }
                return false
            }
        }
        var cancel = Straw_V1_CancelFrame()
        cancel.reason = "client_cancelled"
        await transport.deliver(
            subject: requestStream,
            message: EgressTransportMessage(
                subject: requestStream,
                payload: try streamEnvelope(
                    sequence: 2,
                    attempt: 1,
                    payload: .cancel(cancel),
                    source: envelope
                )
            )
        )

        try await eventually {
            let frames = try await transport.streamFrames(subject: responseStream)
            return frames.contains { frame in
                if case .cancelled(let value) = frame.payload {
                    return value.reason == "client_cancelled"
                }
                return false
            }
        }

        runTask.cancel()
        try await runTask.value
    }

    private func identity() -> EgressIdentity {
        EgressIdentity(
            workerID: "worker",
            credentialID: "credential",
            executorType: "http",
            privateKeySeed: Data((0..<32).map(UInt8.init))
        )
    }
}

private actor FakeTransport: EgressTransport {
    typealias Handler = @Sendable (EgressTransportMessage) async -> Void

    private var handlers: [String: [UUID: Handler]] = [:]
    private var recordedEvents: [String] = []
    private var recordedRequests: [String] = []
    private var publications: [(String, Data)] = []
    private var heartbeatRejections: Int

    init(heartbeatRejections: Int = 0) {
        self.heartbeatRejections = heartbeatRejections
    }

    func request(subject: String, payload: Data, timeout _: TimeInterval) async throws -> Data {
        recordedRequests.append(subject)
        let request = try EgressProtocol.decode(payload)
        if subject == EgressProtocol.registrationSubject {
            guard case .registerRequest(let registration)? = request.payload else {
                throw FakeError.invalidRequest
            }
            XCTAssertEqual(registration.protocolMinor, 2)
            var ack = Straw_V1_RegisterAck()
            ack.ok = true
            ack.sessionID = "session"
            return try EgressProtocol.encode(EgressProtocol.envelope(payload: .registerAck(ack)))
        }
        if subject == EgressProtocol.heartbeatSubject {
            var ack = Straw_V1_HeartbeatAck()
            if heartbeatRejections > 0 {
                heartbeatRejections -= 1
                ack.error = "unknown_worker_session"
            } else {
                ack.ok = true
            }
            return try EgressProtocol.encode(EgressProtocol.envelope(payload: .heartbeatAck(ack)))
        }
        throw FakeError.invalidRequest
    }

    func publish(subject: String, payload: Data) async throws {
        recordedEvents.append("publish:\(subject)")
        publications.append((subject, payload))
    }

    func subscribe(subject: String, handler: @escaping Handler) async throws
        -> any EgressSubscription
    {
        let id = UUID()
        handlers[subject, default: [:]][id] = handler
        recordedEvents.append("subscribe:\(subject)")
        return FakeSubscription { [weak self] in
            await self?.remove(subject: subject, id: id)
        }
    }

    func flush() async throws {
        recordedEvents.append("flush")
    }

    func hasSubscription(_ subject: String) -> Bool {
        !(handlers[subject]?.isEmpty ?? true)
    }

    func deliver(subject: String, message: EgressTransportMessage) async {
        let current = Array(handlers[subject]?.values ?? [:].values)
        for handler in current {
            await handler(message)
        }
    }

    func streamFrames(subject: String) throws -> [Straw_V1_StreamFrame] {
        try publications.compactMap { publishedSubject, payload in
            guard publishedSubject == subject else { return nil }
            let envelope = try EgressProtocol.decode(payload)
            guard case .streamFrame(let frame)? = envelope.payload else { return nil }
            return frame
        }
    }

    func events() -> [String] {
        recordedEvents
    }

    func requestSubjects() -> [String] {
        recordedRequests
    }

    private func remove(subject: String, id: UUID) {
        handlers[subject]?.removeValue(forKey: id)
    }
}

private struct FakeSubscription: EgressSubscription {
    let action: @Sendable () async -> Void

    func unsubscribe() async {
        await action()
    }
}

private actor RecordingExecutor: EgressExecutor {
    private(set) var requests: [EgressRequest] = []

    func execute(_ request: EgressRequest, context: EgressExecutionContext) async throws
        -> EgressResponse
    {
        requests.append(request)
        try await context.reportOutbound(
            EgressOutbound(targetHost: "example.com", targetPort: 443)
        )
        return EgressResponse(
            status: 201,
            headers: [EgressHeader(name: "Content-Type", value: "text/plain")],
            body: Data("response".utf8)
        )
    }
}

private struct BlockingExecutor: EgressExecutor {
    func execute(_: EgressRequest, context: EgressExecutionContext) async throws
        -> EgressResponse
    {
        try await context.reportOutbound(
            EgressOutbound(targetHost: "example.com", targetPort: 443)
        )
        try await Task.sleep(nanoseconds: 60_000_000_000)
        return EgressResponse(status: 200)
    }
}

private actor EmptyBodyResolver: EgressBodyReferenceResolver {
    private(set) var calls = 0

    func resolve(
        _: Straw_V1_BodyRefFrame,
        deploymentID _: String,
        requestID _: String
    ) async throws -> Data {
        calls += 1
        return Data()
    }
}

private enum FakeError: Error {
    case invalidRequest
}

private func dataFrame(offset: UInt64, data: Data) -> Straw_V1_DataFrame {
    var frame = Straw_V1_DataFrame()
    frame.offset = offset
    frame.data = data
    return frame
}

private func streamEnvelope(
    sequence: UInt64,
    attempt: UInt32,
    payload: Straw_V1_StreamFrame.OneOf_Payload,
    source: Straw_V1_Envelope? = nil
) throws -> Data {
    var frame = Straw_V1_StreamFrame()
    frame.streamSeq = sequence
    frame.attempt = attempt
    frame.payload = payload
    return try EgressProtocol.encode(EgressProtocol.envelope(copying: source, payload: .streamFrame(frame)))
}

private func eventually(
    timeout: TimeInterval = 2,
    condition: @escaping @Sendable () async throws -> Bool
) async throws {
    let deadline = Date().addingTimeInterval(timeout)
    while Date() < deadline {
        if try await condition() {
            return
        }
        try await Task.sleep(nanoseconds: 10_000_000)
    }
    XCTFail("Condition was not met before timeout")
}
