import Foundation

/// An async client for Straw's public Control REST API.
public final class StrawClient: @unchecked Sendable {
    private let baseURL: URL
    private let apiKey: String?
    private let transport: any StrawHTTPTransport

    /// Creates a client. The session controls timeouts, caching, proxies, and TLS policy.
    public convenience init(
        baseURL: URL,
        apiKey: String? = nil,
        session: URLSession = .shared
    ) {
        self.init(baseURL: baseURL, apiKey: apiKey, transport: URLSessionTransport(session: session))
    }

    init(baseURL: URL, apiKey: String? = nil, transport: any StrawHTTPTransport) {
        self.baseURL = baseURL
        self.apiKey = apiKey
        self.transport = transport
    }

    /// Executes an HTTP request through Straw.
    public func execute(_ request: StrawRequest) async throws -> StrawResponse {
        try await sendJSON(
            method: "POST",
            components: ["api", "v1", "requests"],
            body: try encode(request),
            as: StrawResponse.self
        )
    }

    /// Creates or idempotently returns a durable upload receipt.
    public func createReceipt(
        direction: String,
        sizeBytes: Int64,
        sha256Hex: String,
        idempotencyKey: String? = nil
    ) async throws -> StrawReceipt {
        let input = CreateReceiptInput(
            direction: direction,
            sizeBytes: sizeBytes,
            sha256Hex: sha256Hex,
            idempotencyKey: idempotencyKey
        )
        return try await sendJSON(
            method: "POST",
            components: ["api", "v1", "receipts"],
            body: try encode(input),
            as: StrawReceipt.self
        )
    }

    /// Uploads or replaces one one-based receipt part.
    public func uploadReceiptPart(
        receiptID: String,
        part: Int,
        data: Data,
        sha256Hex: String? = nil
    ) async throws -> StrawReceipt {
        var request = makeRequest(
            method: "PUT",
            components: ["api", "v1", "receipts", receiptID, "parts", String(part)]
        )
        request.httpBody = data
        request.setValue("application/octet-stream", forHTTPHeaderField: "Content-Type")
        request.setValue(String(data.count), forHTTPHeaderField: "Content-Length")
        if let sha256Hex, !sha256Hex.isEmpty {
            request.setValue(sha256Hex, forHTTPHeaderField: "X-Straw-Part-SHA256")
        }
        return try await decodeJSONResponse(for: request, as: StrawReceipt.self)
    }

    /// Verifies all uploaded parts and makes a receipt eligible for use.
    public func completeReceipt(receiptID: String) async throws -> StrawReceipt {
        try await sendJSON(
            method: "POST",
            components: ["api", "v1", "receipts", receiptID, "complete"],
            body: nil,
            as: StrawReceipt.self
        )
    }

    /// Returns the current durable receipt state.
    public func getReceipt(receiptID: String) async throws -> StrawReceipt {
        let request = makeRequest(method: "GET", components: ["api", "v1", "receipts", receiptID])
        return try await decodeJSONResponse(for: request, as: StrawReceipt.self)
    }

    /// Downloads the stored receipt content into memory.
    public func downloadReceipt(receiptID: String) async throws -> Data {
        let request = makeRequest(
            method: "GET",
            components: ["api", "v1", "receipts", receiptID, "content"]
        )
        let (data, response) = try await transport.data(for: request)
        guard response.statusCode == 200 else {
            throw makeAPIError(status: response.statusCode, data: data)
        }
        return data
    }

    private func sendJSON<Response: Decodable>(
        method: String,
        components: [String],
        body: Data?,
        as type: Response.Type
    ) async throws -> Response {
        var request = makeRequest(method: method, components: components)
        request.httpBody = body
        request.setValue("application/json", forHTTPHeaderField: "Content-Type")
        return try await decodeJSONResponse(for: request, as: type)
    }

    private func decodeJSONResponse<Response: Decodable>(
        for request: URLRequest,
        as type: Response.Type
    ) async throws -> Response {
        let (data, response) = try await transport.data(for: request)
        guard (200..<300).contains(response.statusCode) else {
            throw makeAPIError(status: response.statusCode, data: data)
        }
        return try decoder().decode(type, from: data)
    }

    private func makeRequest(method: String, components: [String]) -> URLRequest {
        let url = components.reduce(baseURL) { partialURL, component in
            partialURL.appendingPathComponent(component)
        }
        var request = URLRequest(url: url)
        request.httpMethod = method
        request.setValue("application/json", forHTTPHeaderField: "Accept")
        if let apiKey, !apiKey.isEmpty {
            request.setValue("Bearer \(apiKey)", forHTTPHeaderField: "Authorization")
        }
        return request
    }

    private func makeAPIError(status: Int, data: Data) -> StrawAPIError {
        let response = (try? decoder().decode(StrawErrorResponse.self, from: data)) ?? StrawErrorResponse()
        return StrawAPIError(httpStatus: status, response: response, responseBody: data)
    }

    private func encode<Value: Encodable>(_ value: Value) throws -> Data {
        let encoder = JSONEncoder()
        encoder.dataEncodingStrategy = .base64
        return try encoder.encode(value)
    }

    private func decoder() -> JSONDecoder {
        let decoder = JSONDecoder()
        decoder.dataDecodingStrategy = .base64
        return decoder
    }
}

private struct CreateReceiptInput: Encodable {
    let direction: String
    let sizeBytes: Int64
    let sha256Hex: String
    let idempotencyKey: String?

    private enum CodingKeys: String, CodingKey {
        case direction
        case sizeBytes = "size_bytes"
        case sha256Hex = "sha256_hex"
        case idempotencyKey = "idempotency_key"
    }

    func encode(to encoder: Encoder) throws {
        var container = encoder.container(keyedBy: CodingKeys.self)
        try container.encode(direction, forKey: .direction)
        try container.encode(sizeBytes, forKey: .sizeBytes)
        try container.encode(sha256Hex, forKey: .sha256Hex)
        if let idempotencyKey, !idempotencyKey.isEmpty {
            try container.encode(idempotencyKey, forKey: .idempotencyKey)
        }
    }
}

protocol StrawHTTPTransport: Sendable {
    func data(for request: URLRequest) async throws -> (Data, HTTPURLResponse)
}

private struct URLSessionTransport: StrawHTTPTransport {
    let session: URLSession

    func data(for request: URLRequest) async throws -> (Data, HTTPURLResponse) {
        let (data, response) = try await session.data(for: request)
        guard let response = response as? HTTPURLResponse else {
            throw StrawClientError.invalidHTTPResponse
        }
        return (data, response)
    }
}
