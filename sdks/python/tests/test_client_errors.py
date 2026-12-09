import json
import unittest

from straw import APIError, Client, ErrorResponse, Request

from test_server import _Server


class ClientErrorTests(unittest.TestCase):
    def test_api_error(self):
        def handler(request):
            length = int(request.headers.get("Content-Length", 0))
            request.rfile.read(length)
            payload = json.dumps(
                {
                    "category": "client",
                    "code": "auth_failure",
                    "message": "Authentication failed",
                    "retryable": False,
                    "request_id": "req_1",
                }
            ).encode()
            request.send_response(401)
            request.send_header("Content-Type", "application/json")
            request.send_header("Content-Length", str(len(payload)))
            request.end_headers()
            request.wfile.write(payload)

        server = _Server(handler)
        self.addCleanup(server.close)
        with self.assertRaises(APIError) as error:
            Client(server.url, "wrong").do(Request(method="GET", url="https://example.com"))
        self.assertEqual(error.exception.response.code, "auth_failure")

    def test_non_json_http_errors_keep_the_api_error_contract(self):
        def handler(request):
            request.rfile.read(int(request.headers.get("Content-Length", 0)))
            payload = b"upstream unavailable"
            request.send_response(502)
            request.send_header("Content-Length", str(len(payload)))
            request.end_headers()
            request.wfile.write(payload)

        server = _Server(handler)
        self.addCleanup(server.close)
        with self.assertRaises(APIError) as error:
            Client(server.url).do(Request(method="GET", url="https://example.com"))
        self.assertEqual(error.exception.http_status, 502)
        self.assertEqual(error.exception.response.code, "http_error")
        self.assertEqual(error.exception.response.message, "upstream unavailable")

    def test_api_error_preserves_upstream_status_presence(self):
        def handler(request):
            length = int(request.headers.get("Content-Length", 0))
            request.rfile.read(length)
            payload = json.dumps(
                {
                    "category": "egress",
                    "code": "upstream_proxy_failure",
                    "message": "Upstream proxy rejected CONNECT",
                    "retryable": True,
                    "request_id": "req_1",
                    "upstream_status": 407,
                    "details": {"fact": "upstream_proxy_authentication_failed"},
                }
            ).encode()
            request.send_response(502)
            request.send_header("Content-Type", "application/json")
            request.send_header("Content-Length", str(len(payload)))
            request.end_headers()
            request.wfile.write(payload)

        server = _Server(handler)
        self.addCleanup(server.close)
        with self.assertRaises(APIError) as error:
            Client(server.url).do(Request(method="GET", url="https://example.com"))
        self.assertEqual(error.exception.response.upstream_status, 407)

        absent = ErrorResponse.from_json(
            {
                "category": "egress",
                "code": "upstream_proxy_failure",
                "message": "proxy failed",
                "retryable": True,
                "request_id": "req_1",
            }
        )
        self.assertIsNone(absent.upstream_status)


if __name__ == "__main__":
    unittest.main()
