import Foundation

/// One ordered HTTP header value. Straw preserves header bytes and ordering.
public struct StrawHeader: Codable, Equatable, Sendable {
    public var name: String
    public var value: Data

    public init(name: String, value: Data) {
        self.name = name
        self.value = value
    }

    public init(name: String, value: String) {
        self.init(name: name, value: Data(value.utf8))
    }

    private enum CodingKeys: String, CodingKey {
        case name
        case value = "value_base64"
    }
}

/// Hard constraints used when Straw selects a worker for one request.
public struct RoutingHints: Encodable, Equatable, Sendable {
    public var tags: [String]
    public var country: String?
    public var region: String?
    public var ipType: String?
    public var stickySessionID: String?

    public init(
        tags: [String] = [],
        country: String? = nil,
        region: String? = nil,
        ipType: String? = nil,
        stickySessionID: String? = nil
    ) {
        self.tags = tags
        self.country = country
        self.region = region
        self.ipType = ipType
        self.stickySessionID = stickySessionID
    }

    private enum CodingKeys: String, CodingKey {
        case tags
        case country
        case region
        case ipType = "ip_type"
        case stickySessionID = "sticky_session_id"
    }

    public func encode(to encoder: Encoder) throws {
        var container = encoder.container(keyedBy: CodingKeys.self)
        if !tags.isEmpty {
            try container.encode(tags, forKey: .tags)
        }
        try container.encodeNonEmpty(country, forKey: .country)
        try container.encodeNonEmpty(region, forKey: .region)
        try container.encodeNonEmpty(ipType, forKey: .ipType)
        try container.encodeNonEmpty(stickySessionID, forKey: .stickySessionID)
    }
}

/// A request body sent inline or by durable receipt reference.
public struct StrawRequestBody: Encodable, Equatable, Sendable {
    public var mode: String
    public var data: Data?
    public var receiptID: String?

    public init(mode: String = "inline_base64", data: Data? = nil, receiptID: String? = nil) {
        self.mode = mode
        self.data = data
        self.receiptID = receiptID
    }

    public static func inline(_ data: Data) -> Self {
        Self(data: data)
    }

    public static func receipt(_ receiptID: String) -> Self {
        Self(mode: "receipt", receiptID: receiptID)
    }

    private enum CodingKeys: String, CodingKey {
        case mode
        case data = "data_base64"
        case receiptID = "receipt_id"
    }

    public func encode(to encoder: Encoder) throws {
        var container = encoder.container(keyedBy: CodingKeys.self)
        try container.encode(mode, forKey: .mode)
        if let data, !data.isEmpty {
            try container.encode(data, forKey: .data)
        }
        try container.encodeNonEmpty(receiptID, forKey: .receiptID)
    }
}

/// The request envelope accepted by `POST /api/v1/requests`.
public struct StrawRequest: Encodable, Equatable, Sendable {
    public var method: String
    public var url: URL
    public var headers: [StrawHeader]
    public var body: StrawRequestBody?
    public var routing: RoutingHints?
    public var fingerprintProfile: String?
    public var timeoutMilliseconds: UInt64?
    /// `nil` defaults GET, HEAD, and OPTIONS to true and all other methods to false.
    public var replayable: Bool?
    public var responseBodyMode: String?

    public init(
        method: String,
        url: URL,
        headers: [StrawHeader] = [],
        body: StrawRequestBody? = nil,
        routing: RoutingHints? = nil,
        fingerprintProfile: String? = nil,
        timeoutMilliseconds: UInt64? = nil,
        replayable: Bool? = nil,
        responseBodyMode: String? = nil
    ) {
        self.method = method
        self.url = url
        self.headers = headers
        self.body = body
        self.routing = routing
        self.fingerprintProfile = fingerprintProfile
        self.timeoutMilliseconds = timeoutMilliseconds
        self.replayable = replayable
        self.responseBodyMode = responseBodyMode
    }

    private enum CodingKeys: String, CodingKey {
        case method
        case url
        case headers
        case body
        case routing
        case fingerprintProfile = "fingerprint_profile"
        case timeoutMilliseconds = "timeout_ms"
        case replayable
        case responseBodyMode = "response_body_mode"
    }

    public func encode(to encoder: Encoder) throws {
        var container = encoder.container(keyedBy: CodingKeys.self)
        try container.encode(method, forKey: .method)
        try container.encode(url.absoluteString, forKey: .url)
        if !headers.isEmpty {
            try container.encode(headers, forKey: .headers)
        }
        try container.encodeIfPresent(body, forKey: .body)
        try container.encodeIfPresent(routing, forKey: .routing)
        try container.encodeNonEmpty(fingerprintProfile, forKey: .fingerprintProfile)
        if let timeoutMilliseconds, timeoutMilliseconds > 0 {
            try container.encode(timeoutMilliseconds, forKey: .timeoutMilliseconds)
        }
        try container.encode(replayable ?? defaultReplayable, forKey: .replayable)
        try container.encodeNonEmpty(responseBodyMode, forKey: .responseBodyMode)
    }

    private var defaultReplayable: Bool {
        switch method {
        case "GET", "HEAD", "OPTIONS":
            return true
        default:
            return false
        }
    }
}

/// The upstream response body returned by Straw.
public struct StrawResponseBody: Decodable, Equatable, Sendable {
    public let mode: String
    public let data: Data?
    public let truncated: Bool
    public let receiptID: String?
    public let sizeBytes: UInt64?
    public let sha256Hex: String?

    public init(
        mode: String,
        data: Data? = nil,
        truncated: Bool = false,
        receiptID: String? = nil,
        sizeBytes: UInt64? = nil,
        sha256Hex: String? = nil
    ) {
        self.mode = mode
        self.data = data
        self.truncated = truncated
        self.receiptID = receiptID
        self.sizeBytes = sizeBytes
        self.sha256Hex = sha256Hex
    }

    private enum CodingKeys: String, CodingKey {
        case mode
        case data = "data_base64"
        case truncated
        case receiptID = "receipt_id"
        case sizeBytes = "size_bytes"
        case sha256Hex = "sha256_hex"
    }

    public init(from decoder: Decoder) throws {
        let container = try decoder.container(keyedBy: CodingKeys.self)
        mode = try container.decodeIfPresent(String.self, forKey: .mode) ?? ""
        data = try container.decodeIfPresent(Data.self, forKey: .data)
        truncated = try container.decodeIfPresent(Bool.self, forKey: .truncated) ?? false
        receiptID = try container.decodeIfPresent(String.self, forKey: .receiptID)
        sizeBytes = try container.decodeIfPresent(UInt64.self, forKey: .sizeBytes)
        sha256Hex = try container.decodeIfPresent(String.self, forKey: .sha256Hex)
    }
}

/// Millisecond durations reported for each Straw request phase.
public struct StrawTiming: Decodable, Equatable, Sendable {
    public let routingMilliseconds: Int64
    public let assignmentMilliseconds: Int64
    public let egressMilliseconds: Int64
    public let totalMilliseconds: Int64

    public init(
        routingMilliseconds: Int64 = 0,
        assignmentMilliseconds: Int64 = 0,
        egressMilliseconds: Int64 = 0,
        totalMilliseconds: Int64 = 0
    ) {
        self.routingMilliseconds = routingMilliseconds
        self.assignmentMilliseconds = assignmentMilliseconds
        self.egressMilliseconds = egressMilliseconds
        self.totalMilliseconds = totalMilliseconds
    }

    private enum CodingKeys: String, CodingKey {
        case routingMilliseconds = "routing_ms"
        case assignmentMilliseconds = "assignment_ms"
        case egressMilliseconds = "egress_ms"
        case totalMilliseconds = "total_ms"
    }

    public init(from decoder: Decoder) throws {
        let container = try decoder.container(keyedBy: CodingKeys.self)
        routingMilliseconds = try container.decodeIfPresent(Int64.self, forKey: .routingMilliseconds) ?? 0
        assignmentMilliseconds = try container.decodeIfPresent(Int64.self, forKey: .assignmentMilliseconds) ?? 0
        egressMilliseconds = try container.decodeIfPresent(Int64.self, forKey: .egressMilliseconds) ?? 0
        totalMilliseconds = try container.decodeIfPresent(Int64.self, forKey: .totalMilliseconds) ?? 0
    }
}

/// A successful Straw request envelope. `status` is the upstream HTTP status.
public struct StrawResponse: Decodable, Equatable, Sendable {
    public let requestID: String
    public let status: Int
    public let headers: [StrawHeader]
    public let body: StrawResponseBody
    public let timing: StrawTiming

    public init(
        requestID: String,
        status: Int,
        headers: [StrawHeader] = [],
        body: StrawResponseBody,
        timing: StrawTiming = StrawTiming()
    ) {
        self.requestID = requestID
        self.status = status
        self.headers = headers
        self.body = body
        self.timing = timing
    }

    private enum CodingKeys: String, CodingKey {
        case requestID = "request_id"
        case status
        case headers
        case body
        case timing
    }

    public init(from decoder: Decoder) throws {
        let container = try decoder.container(keyedBy: CodingKeys.self)
        requestID = try container.decodeIfPresent(String.self, forKey: .requestID) ?? ""
        status = try container.decodeIfPresent(Int.self, forKey: .status) ?? 0
        headers = try container.decodeIfPresent([StrawHeader].self, forKey: .headers) ?? []
        body = try container.decode(StrawResponseBody.self, forKey: .body)
        timing = try container.decode(StrawTiming.self, forKey: .timing)
    }
}

/// A durable request or response body and its current lifecycle state.
public struct StrawReceipt: Decodable, Equatable, Sendable {
    public let receiptID: String
    public let direction: String
    public let state: String
    public let sizeBytes: Int64
    public let sha256Hex: String
    public let statusURL: String
    public let partUploadTemplate: String?
    public let completeURL: String?
    public let downloadURL: String?

    public init(
        receiptID: String,
        direction: String,
        state: String,
        sizeBytes: Int64,
        sha256Hex: String,
        statusURL: String = "",
        partUploadTemplate: String? = nil,
        completeURL: String? = nil,
        downloadURL: String? = nil
    ) {
        self.receiptID = receiptID
        self.direction = direction
        self.state = state
        self.sizeBytes = sizeBytes
        self.sha256Hex = sha256Hex
        self.statusURL = statusURL
        self.partUploadTemplate = partUploadTemplate
        self.completeURL = completeURL
        self.downloadURL = downloadURL
    }

    private enum CodingKeys: String, CodingKey {
        case receiptID = "receipt_id"
        case direction
        case state
        case sizeBytes = "size_bytes"
        case sha256Hex = "sha256_hex"
        case statusURL = "status_url"
        case partUploadTemplate = "part_upload_template"
        case completeURL = "complete_url"
        case downloadURL = "download_url"
    }

    public init(from decoder: Decoder) throws {
        let container = try decoder.container(keyedBy: CodingKeys.self)
        receiptID = try container.decodeIfPresent(String.self, forKey: .receiptID) ?? ""
        direction = try container.decodeIfPresent(String.self, forKey: .direction) ?? ""
        state = try container.decodeIfPresent(String.self, forKey: .state) ?? ""
        sizeBytes = try container.decodeIfPresent(Int64.self, forKey: .sizeBytes) ?? 0
        sha256Hex = try container.decodeIfPresent(String.self, forKey: .sha256Hex) ?? ""
        statusURL = try container.decodeIfPresent(String.self, forKey: .statusURL) ?? ""
        partUploadTemplate = try container.decodeIfPresent(String.self, forKey: .partUploadTemplate)
        completeURL = try container.decodeIfPresent(String.self, forKey: .completeURL)
        downloadURL = try container.decodeIfPresent(String.self, forKey: .downloadURL)
    }
}

extension KeyedEncodingContainer {
    fileprivate mutating func encodeNonEmpty(_ value: String?, forKey key: Key) throws {
        if let value, !value.isEmpty {
            try encode(value, forKey: key)
        }
    }
}
