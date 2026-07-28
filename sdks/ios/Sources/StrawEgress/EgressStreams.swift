import Foundation
import StrawProtos

actor EgressFrameInbox {
    enum Next: Sendable {
        case frame(Data)
        case timedOut
        case overflowed
        case closed
    }

    private struct Waiter {
        let id: UUID
        let continuation: CheckedContinuation<Next, Never>
    }

    private var queued: [Data] = []
    private var waiter: Waiter?
    private var timeoutTask: Task<Void, Never>?
    private var closed = false
    private var overflowed = false

    func yield(_ data: Data) {
        guard !closed else { return }
        if let waiter {
            self.waiter = nil
            timeoutTask?.cancel()
            timeoutTask = nil
            waiter.continuation.resume(returning: .frame(data))
        } else if queued.count < 32 {
            queued.append(data)
        } else {
            overflowed = true
            closed = true
        }
    }

    func finish() {
        closed = true
        timeoutTask?.cancel()
        timeoutTask = nil
        if let waiter {
            self.waiter = nil
            waiter.continuation.resume(returning: .closed)
        }
    }

    func overflow() {
        overflowed = true
        finish()
    }

    func next(timeout: TimeInterval) async -> Next {
        if !queued.isEmpty {
            return .frame(queued.removeFirst())
        }
        if overflowed {
            return .overflowed
        }
        if closed {
            return .closed
        }

        let id = UUID()
        return await withTaskCancellationHandler {
            await withCheckedContinuation { continuation in
                waiter = Waiter(id: id, continuation: continuation)
                timeoutTask = Task {
                    try? await Task.sleep(nanoseconds: timeout.nanoseconds)
                    self.expire(id: id)
                }
            }
        } onCancel: {
            Task { await self.cancel(id: id) }
        }
    }

    private func expire(id: UUID) {
        guard waiter?.id == id else { return }
        let continuation = waiter?.continuation
        waiter = nil
        timeoutTask = nil
        continuation?.resume(returning: .timedOut)
    }

    private func cancel(id: UUID) {
        guard waiter?.id == id else { return }
        let continuation = waiter?.continuation
        waiter = nil
        timeoutTask?.cancel()
        timeoutTask = nil
        continuation?.resume(returning: .closed)
    }
}

actor EgressCreditGate {
    private var credit: UInt64
    private let unlimited: Bool
    private var waiters: [UUID: CheckedContinuation<Void, Error>] = [:]

    init(initialCredit: UInt64) {
        credit = initialCredit
        unlimited = initialCredit == 0
    }

    func grant(_ bytes: UInt64) {
        guard !unlimited, bytes > 0 else { return }
        let (sum, overflow) = credit.addingReportingOverflow(bytes)
        credit = overflow ? .max : sum
        let current = waiters.values
        waiters.removeAll()
        for continuation in current {
            continuation.resume()
        }
    }

    func take(maximum: Int) async throws -> Int {
        guard maximum > 0 else { return 0 }
        if unlimited {
            return maximum
        }

        while credit == 0 {
            try Task.checkCancellation()
            try await waitForCredit()
        }

        let amount = min(credit, UInt64(maximum))
        credit -= amount
        return Int(amount)
    }

    private func waitForCredit() async throws {
        let id = UUID()
        try await withTaskCancellationHandler {
            try await withCheckedThrowingContinuation { continuation in
                waiters[id] = continuation
            }
        } onCancel: {
            Task { await self.cancel(id: id) }
        }
    }

    private func cancel(id: UUID) {
        waiters.removeValue(forKey: id)?.resume(throwing: CancellationError())
    }
}

struct EgressStreamValidator {
    enum Outcome {
        case accepted(Straw_V1_StreamFrame)
        case duplicate
    }

    private let attempt: UInt32
    private var expectedSequence: UInt64 = 1
    private var expectedOffset: UInt64 = 0
    private var uploadCredit: UInt64
    private var terminal = false

    init(attempt: UInt32, initialUploadCredit: UInt64) {
        self.attempt = attempt
        uploadCredit = initialUploadCredit
    }

    mutating func grantUploadCredit(_ bytes: UInt64) {
        let (sum, overflow) = uploadCredit.addingReportingOverflow(bytes)
        uploadCredit = overflow ? .max : sum
    }

    mutating func accept(_ payload: Data) throws -> Outcome {
        let envelope = try EgressProtocol.decode(payload)
        guard envelope.protocolMajor == StrawEgressProtocol.major,
            envelope.protocolMinor <= StrawEgressProtocol.minor,
            case .streamFrame(let frame)? = envelope.payload
        else {
            throw EgressWorkerError.protocolViolation("Invalid stream envelope")
        }
        guard !terminal else {
            throw EgressWorkerError.protocolViolation("Frame received after stream termination")
        }
        guard frame.attempt == attempt else {
            throw EgressWorkerError.protocolViolation("Stream attempt does not match assignment")
        }
        if frame.streamSeq < expectedSequence {
            return .duplicate
        }
        guard frame.streamSeq == expectedSequence else {
            throw EgressWorkerError.protocolViolation("Stream sequence gap")
        }
        guard let framePayload = frame.payload else {
            throw EgressWorkerError.protocolViolation("Stream frame has no payload")
        }

        if case .data(let data) = framePayload {
            guard data.offset == expectedOffset else {
                throw EgressWorkerError.protocolViolation("Stream data offset mismatch")
            }
            guard UInt64(data.data.count) <= uploadCredit else {
                throw EgressWorkerError.protocolViolation("Upload credit exceeded")
            }
            expectedOffset += UInt64(data.data.count)
            uploadCredit -= UInt64(data.data.count)
        }

        switch framePayload {
        case .end, .error, .cancelled:
            terminal = true
        default:
            break
        }
        expectedSequence += 1
        return .accepted(frame)
    }
}

actor EgressResponseWriter {
    private let transport: any EgressTransport
    private let subject: String
    private let source: Straw_V1_Envelope
    private let attempt: UInt32
    private var sequence: UInt64 = 0
    private var offset: UInt64 = 0
    private var terminal = false

    init(
        transport: any EgressTransport,
        subject: String,
        source: Straw_V1_Envelope,
        attempt: UInt32
    ) {
        self.transport = transport
        self.subject = subject
        self.source = source
        self.attempt = attempt
    }

    func sendUploadCredit(_ bytes: UInt64) async throws {
        guard bytes > 0 else { return }
        var credit = Straw_V1_CreditFrame()
        credit.uploadCreditBytes = bytes
        var frame = Straw_V1_StreamFrame()
        frame.credit = credit
        try await publish(frame)
    }

    func outbound(_ outbound: EgressOutbound) async throws {
        var outboundStart = Straw_V1_OutboundStartFrame()
        outboundStart.targetHost = outbound.targetHost
        outboundStart.targetPort = outbound.targetPort
        outboundStart.upstreamProxyID = outbound.upstreamProxyID
        outboundStart.attempt = attempt
        outboundStart.workerTimestampMs = Int64(Date().timeIntervalSince1970 * 1_000)
        outboundStart.executedFingerprintProfile = outbound.executedFingerprintProfile
        var outboundFrame = Straw_V1_StreamFrame()
        outboundFrame.outboundStart = outboundStart
        try await publish(outboundFrame)
    }

    func start(status: UInt32, headers: [EgressHeader]) async throws {
        var response = Straw_V1_ResponseStart()
        response.status = status
        response.headers = headers.map(\.protobuf)
        var frame = Straw_V1_StreamFrame()
        frame.responseStart = response
        try await publish(frame)
    }

    func data(_ data: Data) async throws {
        guard !data.isEmpty else { return }
        var value = Straw_V1_DataFrame()
        value.offset = offset
        value.data = data
        var frame = Straw_V1_StreamFrame()
        frame.data = value
        try await publish(frame)
        offset += UInt64(data.count)
    }

    func trailers(_ headers: [EgressHeader]) async throws {
        guard !headers.isEmpty else { return }
        var trailers = Straw_V1_TrailersFrame()
        trailers.headers = headers.map(\.protobuf)
        var frame = Straw_V1_StreamFrame()
        frame.trailers = trailers
        try await publish(frame)
    }

    func finish() async throws {
        var end = Straw_V1_EndFrame()
        end.success = true
        var frame = Straw_V1_StreamFrame()
        frame.end = end
        try await publish(frame, terminal: true)
    }

    func fail(_ error: Straw_V1_ErrorFrame) async throws {
        var frame = Straw_V1_StreamFrame()
        frame.error = error
        try await publish(frame, terminal: true)
    }

    func cancel(reason: String) async throws {
        var cancelled = Straw_V1_CancelledFrame()
        cancelled.reason = reason
        var frame = Straw_V1_StreamFrame()
        frame.cancelled = cancelled
        try await publish(frame, terminal: true)
    }

    private func publish(_ value: Straw_V1_StreamFrame, terminal newTerminal: Bool = false)
        async throws
    {
        guard !terminal else { return }
        let nextSequence = sequence + 1
        var frame = value
        frame.streamSeq = nextSequence
        frame.attempt = attempt
        let envelope = EgressProtocol.envelope(copying: source, payload: .streamFrame(frame))
        try await transport.publish(subject: subject, payload: EgressProtocol.encode(envelope))
        sequence = nextSequence
        terminal = newTerminal
    }
}

extension EgressHeader {
    fileprivate var protobuf: Straw_V1_Header {
        var header = Straw_V1_Header()
        header.name = name
        header.value = value
        return header
    }
}

extension TimeInterval {
    fileprivate var nanoseconds: UInt64 {
        guard isFinite, self > 0 else { return 0 }
        let maximumSeconds = Double(UInt64.max) / 1_000_000_000
        return self >= maximumSeconds ? UInt64.max : UInt64(self * 1_000_000_000)
    }
}
