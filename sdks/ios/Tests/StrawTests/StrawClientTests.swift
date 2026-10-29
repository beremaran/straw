import Foundation
import XCTest

@testable import Straw

final class StrawClientTests: XCTestCase {
    func testExecuteSerializesRequestAndDecodesResponse() async throws {
        let transport = MockTransport(responses: [
            .json(
                status: 200,
                body: """
                    {
                      "request_id":"req_1",
                      "status":201,
                      "headers":[{"name":"X-Test","value_base64":"dmFsdWU="}],
                      "body":{"mode":"inline_base64","data_base64":"cmVzcG9uc2U=","truncated":false},
                      "timing":{"routing_ms":1,"assignment_ms":2,"egress_ms":3,"total_ms":6}
                    }
                    """
            )
        ])
        let client = StrawClient(
            baseURL: try XCTUnwrap(URL(string: "https://control.example/base")), apiKey: "secret", transport: transport)
        let request = StrawRequest(
            method: "GET",
            url: try XCTUnwrap(URL(string: "https://example.com/path")),
            headers: [StrawHeader(name: "Accept", value: "text/plain")],
            body: .inline(Data("request".utf8)),
            routing: RoutingHints(
                tags: ["premium"],
                country: "AU",
                region: "ap-southeast-2",
                ipType: "residential",
                stickySessionID: "cart-123"
            ),
            fingerprintProfile: "chrome",
            timeoutMilliseconds: 5_000,
            responseBodyMode: "inline_base64"
        )

        let response = try await client.execute(request)

        XCTAssertEqual(response.requestID, "req_1")
        XCTAssertEqual(response.status, 201)
        XCTAssertEqual(response.headers, [StrawHeader(name: "X-Test", value: "value")])
        XCTAssertEqual(response.body.data, Data("response".utf8))
        XCTAssertEqual(response.timing.totalMilliseconds, 6)

        let recordedRequests = await transport.requests
        let sent = try XCTUnwrap(recordedRequests.first)
        XCTAssertEqual(sent.httpMethod, "POST")
        XCTAssertEqual(sent.url?.path, "/base/api/v1/requests")
        XCTAssertEqual(sent.value(forHTTPHeaderField: "Authorization"), "Bearer secret")
        XCTAssertEqual(sent.value(forHTTPHeaderField: "Content-Type"), "application/json")
        let json = try XCTUnwrap(try JSONSerialization.jsonObject(with: XCTUnwrap(sent.httpBody)) as? [String: Any])
        XCTAssertEqual(json["method"] as? String, "GET")
        XCTAssertEqual(json["url"] as? String, "https://example.com/path")
        XCTAssertEqual(json["replayable"] as? Bool, true)
        XCTAssertEqual(json["fingerprint_profile"] as? String, "chrome")
        XCTAssertEqual(json["timeout_ms"] as? Int, 5_000)
        let routing = try XCTUnwrap(json["routing"] as? [String: Any])
        XCTAssertEqual(routing["sticky_session_id"] as? String, "cart-123")
        let headers = try XCTUnwrap(json["headers"] as? [[String: Any]])
        XCTAssertEqual(headers[0]["value_base64"] as? String, "dGV4dC9wbGFpbg==")
        let body = try XCTUnwrap(json["body"] as? [String: Any])
        XCTAssertEqual(body["data_base64"] as? String, "cmVxdWVzdA==")
    }

    func testReplayableDefaultsAndExplicitOverride() async throws {
        let transport = MockTransport(responses: Array(repeating: .success, count: 4))
        let client = StrawClient(baseURL: try XCTUnwrap(URL(string: "https://control.example")), transport: transport)
        let url = try XCTUnwrap(URL(string: "https://example.com"))

        _ = try await client.execute(StrawRequest(method: "HEAD", url: url))
        _ = try await client.execute(StrawRequest(method: "options", url: url))
        _ = try await client.execute(StrawRequest(method: "POST", url: url))
        _ = try await client.execute(StrawRequest(method: "GET", url: url, replayable: false))

        let requests = await transport.requests
        let values = try requests.map { request -> Bool in
            let json = try XCTUnwrap(
                try JSONSerialization.jsonObject(with: XCTUnwrap(request.httpBody)) as? [String: Any])
            return try XCTUnwrap(json["replayable"] as? Bool)
        }
        XCTAssertEqual(values, [true, false, false, false])
    }

    func testAPIErrorPreservesStructuredAndRawResponse() async throws {
        let body = """
            {"category":"egress","code":"upstream_proxy_failure","message":"Proxy rejected CONNECT","retryable":true,"request_id":"req_error","retry_after_ms":250,"upstream_status":407,"details":{"fact":"upstream_proxy_authentication_failed"}}
            """
        let transport = MockTransport(responses: [.json(status: 401, body: body)])
        let client = StrawClient(baseURL: try XCTUnwrap(URL(string: "https://control.example")), transport: transport)

        do {
            _ = try await client.execute(
                StrawRequest(method: "GET", url: try XCTUnwrap(URL(string: "https://example.com"))))
            XCTFail("Expected StrawAPIError")
        } catch let error as StrawAPIError {
            XCTAssertEqual(error.httpStatus, 401)
            XCTAssertEqual(error.response.code, "upstream_proxy_failure")
            XCTAssertEqual(error.response.upstreamStatus, 407)
            XCTAssertEqual(error.response.details["fact"], "upstream_proxy_authentication_failed")
            XCTAssertEqual(error.errorDescription, "Proxy rejected CONNECT")
            XCTAssertEqual(error.responseBody, Data(body.utf8))
        }
    }

    func testMalformedAPIErrorHasUsefulFallback() async throws {
        let transport = MockTransport(responses: [.init(status: 502, data: Data("bad gateway".utf8))])
        let client = StrawClient(baseURL: try XCTUnwrap(URL(string: "https://control.example")), transport: transport)

        do {
            _ = try await client.getReceipt(receiptID: "receipt")
            XCTFail("Expected StrawAPIError")
        } catch let error as StrawAPIError {
            XCTAssertEqual(error.httpStatus, 502)
            XCTAssertEqual(error.responseBody, Data("bad gateway".utf8))
            XCTAssertEqual(error.errorDescription, "Straw API request failed with HTTP 502")
        }
    }

    func testReceiptLifecycleUsesExpectedRoutesAndHeaders() async throws {
        let receipt = """
            {"receipt_id":"receipt/id","direction":"request","state":"uploading","size_bytes":4,"sha256_hex":"sum","status_url":"/status"}
            """
        let transport = MockTransport(responses: [
            .json(status: 201, body: receipt),
            .json(status: 200, body: receipt),
            .json(status: 200, body: receipt),
            .json(status: 200, body: receipt),
            .init(status: 200, data: Data("body".utf8)),
        ])
        let client = StrawClient(
            baseURL: try XCTUnwrap(URL(string: "https://control.example")), apiKey: "secret", transport: transport)

        let created = try await client.createReceipt(
            direction: "request",
            sizeBytes: 4,
            sha256Hex: "sum",
            idempotencyKey: "idempotent"
        )
        _ = try await client.uploadReceiptPart(
            receiptID: created.receiptID,
            part: 1,
            data: Data("body".utf8),
            sha256Hex: "part-sum"
        )
        _ = try await client.completeReceipt(receiptID: created.receiptID)
        _ = try await client.getReceipt(receiptID: created.receiptID)
        let downloaded = try await client.downloadReceipt(receiptID: created.receiptID)

        XCTAssertEqual(downloaded, Data("body".utf8))
        let requests = await transport.requests
        XCTAssertEqual(requests.map(\.httpMethod), ["POST", "PUT", "POST", "GET", "GET"])
        XCTAssertEqual(
            requests.map { $0.url?.path },
            [
                "/api/v1/receipts",
                "/api/v1/receipts/receipt/id/parts/1",
                "/api/v1/receipts/receipt/id/complete",
                "/api/v1/receipts/receipt/id",
                "/api/v1/receipts/receipt/id/content",
            ])
        XCTAssertEqual(requests[1].value(forHTTPHeaderField: "Content-Length"), "4")
        XCTAssertEqual(requests[1].value(forHTTPHeaderField: "X-Straw-Part-SHA256"), "part-sum")
        XCTAssertTrue(requests.allSatisfy { $0.value(forHTTPHeaderField: "Authorization") == "Bearer secret" })
        let createJSON = try XCTUnwrap(
            try JSONSerialization.jsonObject(with: XCTUnwrap(requests[0].httpBody)) as? [String: Any])
        XCTAssertEqual(createJSON["idempotency_key"] as? String, "idempotent")
    }

    func testDownloadRequiresHTTP200() async throws {
        let transport = MockTransport(responses: [.json(status: 206, body: "{}")])
        let client = StrawClient(baseURL: try XCTUnwrap(URL(string: "https://control.example")), transport: transport)

        do {
            _ = try await client.downloadReceipt(receiptID: "receipt")
            XCTFail("Expected StrawAPIError")
        } catch let error as StrawAPIError {
            XCTAssertEqual(error.httpStatus, 206)
        }
    }
}

private actor MockTransport: StrawHTTPTransport {
    struct Response: Sendable {
        let status: Int
        let data: Data

        static let success = json(
            status: 200,
            body: """
                {"request_id":"req","status":200,"body":{"mode":"inline_base64","truncated":false},"timing":{}}
                """
        )

        static func json(status: Int, body: String) -> Self {
            Self(status: status, data: Data(body.utf8))
        }
    }

    private var queuedResponses: [Response]
    private(set) var requests: [URLRequest] = []

    init(responses: [Response]) {
        queuedResponses = responses
    }

    func data(for request: URLRequest) async throws -> (Data, HTTPURLResponse) {
        requests.append(request)
        let response = queuedResponses.removeFirst()
        let httpResponse = HTTPURLResponse(
            url: request.url!,
            statusCode: response.status,
            httpVersion: "HTTP/1.1",
            headerFields: ["Content-Type": "application/json"]
        )!
        return (response.data, httpResponse)
    }
}
