import Foundation

/// Straw's structured public error envelope.
public struct StrawErrorResponse: Decodable, Equatable, Sendable {
    public let category: String
    public let code: String
    public let message: String
    public let retryable: Bool
    public let requestID: String
    public let timeoutType: String?
    public let retryAfterMilliseconds: Int64?
    /// `nil` means the API omitted the upstream status; zero remains representable.
    public let upstreamStatus: UInt32?
    public let details: [String: String]

    public init(
        category: String = "",
        code: String = "",
        message: String = "",
        retryable: Bool = false,
        requestID: String = "",
        timeoutType: String? = nil,
        retryAfterMilliseconds: Int64? = nil,
        upstreamStatus: UInt32? = nil,
        details: [String: String] = [:]
    ) {
        self.category = category
        self.code = code
        self.message = message
        self.retryable = retryable
        self.requestID = requestID
        self.timeoutType = timeoutType
        self.retryAfterMilliseconds = retryAfterMilliseconds
        self.upstreamStatus = upstreamStatus
        self.details = details
    }

    private enum CodingKeys: String, CodingKey {
        case category
        case code
        case message
        case retryable
        case requestID = "request_id"
        case timeoutType = "timeout_type"
        case retryAfterMilliseconds = "retry_after_ms"
        case upstreamStatus = "upstream_status"
        case details
    }

    public init(from decoder: Decoder) throws {
        let container = try decoder.container(keyedBy: CodingKeys.self)
        category = try container.decodeIfPresent(String.self, forKey: .category) ?? ""
        code = try container.decodeIfPresent(String.self, forKey: .code) ?? ""
        message = try container.decodeIfPresent(String.self, forKey: .message) ?? ""
        retryable = try container.decodeIfPresent(Bool.self, forKey: .retryable) ?? false
        requestID = try container.decodeIfPresent(String.self, forKey: .requestID) ?? ""
        timeoutType = try container.decodeIfPresent(String.self, forKey: .timeoutType)
        retryAfterMilliseconds = try container.decodeIfPresent(Int64.self, forKey: .retryAfterMilliseconds)
        upstreamStatus = try container.decodeIfPresent(UInt32.self, forKey: .upstreamStatus)
        details = try container.decodeIfPresent([String: String].self, forKey: .details) ?? [:]
    }
}

/// A non-2xx response from the Straw Control API.
public struct StrawAPIError: Error, LocalizedError, Equatable, Sendable {
    public let httpStatus: Int
    public let response: StrawErrorResponse
    /// The original response bytes, retained when the server does not return JSON.
    public let responseBody: Data

    public init(httpStatus: Int, response: StrawErrorResponse, responseBody: Data = Data()) {
        self.httpStatus = httpStatus
        self.response = response
        self.responseBody = responseBody
    }

    public var errorDescription: String? {
        if !response.message.isEmpty {
            return response.message
        }
        if !response.code.isEmpty {
            return response.code
        }
        return "Straw API request failed with HTTP \(httpStatus)"
    }
}

/// Failures produced before a Straw response can be decoded.
public enum StrawClientError: Error, LocalizedError, Equatable, Sendable {
    case invalidHTTPResponse

    public var errorDescription: String? {
        switch self {
        case .invalidHTTPResponse:
            return "The Straw endpoint returned a non-HTTP response"
        }
    }
}
