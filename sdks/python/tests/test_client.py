import json
import os
import sys
import threading
import unittest
from concurrent.futures import ThreadPoolExecutor
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

sys.path.insert(0, os.path.join(os.path.dirname(__file__), ".."))

from straw import APIError, Client, ErrorResponse, Header, Request, RequestBody, ResponseBody, RoutingHints  # noqa: E402


class _Server:
    def __init__(self, handler):
        class _Handler(BaseHTTPRequestHandler):
            def do_POST(self):  # noqa: N802
                handler(self)

            def do_put(self):
                handler(self)

            def do_get(self):
                handler(self)

            def log_message(self, *_args):
                pass

        _Handler.do_PUT = _Handler.do_put
        _Handler.do_GET = _Handler.do_get

        self.httpd = ThreadingHTTPServer(("127.0.0.1", 0), _Handler)
        self.thread = threading.Thread(target=self.httpd.serve_forever, daemon=True)
        self.thread.start()

    @property
    def url(self):
        return f"http://127.0.0.1:{self.httpd.server_port}"

    def close(self):
        self.httpd.shutdown()
        self.httpd.server_close()
        self.thread.join(timeout=5)


class ClientTests(unittest.TestCase):
    def test_request_routing_hints(self):
        request = Request(
            method="GET",
            url="https://example.com",
            routing=RoutingHints(
                tags=["premium"],
                country="AU",
                region="ap-southeast-2",
                ip_type="residential",
                sticky_session_id="cart-123",
            ),
        )
        self.assertEqual(
            request.to_json()["routing"],
            {
                "tags": ["premium"],
                "country": "AU",
                "region": "ap-southeast-2",
                "ip_type": "residential",
                "sticky_session_id": "cart-123",
            },
        )

    def test_request_routing_omits_empty_members_but_preserves_object(self):
        request = Request(method="GET", url="https://example.com", routing=RoutingHints(country="AU"))
        self.assertEqual(request.to_json()["routing"], {"country": "AU"})
        self.assertEqual(
            Request(method="GET", url="https://example.com", routing=RoutingHints()).to_json()["routing"],
            {},
        )

    def test_request_replayable_is_omitted_by_default(self):
        self.assertNotIn("replayable", Request(method="GET", url="https://example.com").to_json())
        self.assertNotIn(
            "replayable",
            Request(method="POST", url="https://example.com").to_json(default_replayable=True),
        )

    def test_request_replayable_explicit_false_is_preserved(self):
        request = Request(method="GET", url="https://example.com", replayable=False)
        self.assertIs(request.to_json()["replayable"], False)
        request.apply_replayable_default()
        self.assertIs(request.replayable, False)

    def test_routing_type_errors_are_client_side_only(self):
        with self.assertRaises(TypeError):
            RoutingHints(tags="premium")
        with self.assertRaises(TypeError):
            RoutingHints(region=123)
        with self.assertRaises(TypeError):
            Request(method="GET", url="https://example.com", replayable=0)

    def test_receipt_request_and_response_types(self):
        request = Request(
            method="POST",
            url="https://example.com",
            body=RequestBody(mode="receipt", receipt_id="rcpt_1"),
            response_body_mode="receipt",
        )
        self.assertEqual(request.to_json()["body"], {"mode": "receipt", "receipt_id": "rcpt_1"})
        self.assertEqual(request.to_json()["response_body_mode"], "receipt")
        body = ResponseBody.from_json(
            {"mode": "receipt", "receipt_id": "rcpt_2", "size_bytes": 42, "sha256_hex": "sum"}
        )
        self.assertEqual(body.receipt_id, "rcpt_2")
        self.assertEqual(body.size_bytes, 42)

    def test_receipt_methods_escape_receipt_id(self):
        receipt_id = "rcpt/a?b#c%2F"
        escaped_id = "rcpt%2Fa%3Fb%23c%252F"
        paths = []

        def handler(request):
            paths.append(request.path)
            if len(paths) == 4:
                payload = b"body"
            else:
                payload = b'{"receipt_id":"rcpt_1","direction":"request","state":"uploading","size_bytes":4,"sha256_hex":"sum"}'
            request.send_response(200)
            request.send_header("Content-Length", str(len(payload)))
            request.end_headers()
            request.wfile.write(payload)

        server = _Server(handler)
        self.addCleanup(server.close)
        client = Client(server.url)

        client.upload_receipt_part(receipt_id, 1, b"body")
        client.complete_receipt(receipt_id)
        client.get_receipt(receipt_id)
        self.assertEqual(client.download_receipt(receipt_id), b"body")

        self.assertEqual(
            paths,
            [
                f"/api/v1/receipts/{escaped_id}/parts/1",
                f"/api/v1/receipts/{escaped_id}/complete",
                f"/api/v1/receipts/{escaped_id}",
                f"/api/v1/receipts/{escaped_id}/content",
            ],
        )

    def test_request_and_response(self):
        captured = {}

        def handler(request):
            captured["auth"] = request.headers.get("Authorization")
            length = int(request.headers.get("Content-Length", 0))
            captured["body"] = json.loads(request.rfile.read(length))
            payload = json.dumps(
                {
                    "request_id": "req_1",
                    "status": 200,
                    "body": {"mode": "inline_base64", "truncated": False},
                    "timing": {},
                }
            ).encode()
            request.send_response(200)
            request.send_header("Content-Type", "application/json")
            request.send_header("Content-Length", str(len(payload)))
            request.end_headers()
            request.wfile.write(payload)

        server = _Server(handler)
        self.addCleanup(server.close)
        response = Client(server.url, "secret").do(
            Request(method="GET", url="https://example.com", headers=[Header("X-Test", "dmFsdWU=")])
        )
        self.assertEqual(captured["auth"], "Bearer secret")
        self.assertTrue(captured["body"]["replayable"])
        self.assertEqual(response.status, 200)

    def test_safe_method_default_does_not_mutate_shared_request_concurrently(self):
        captured = []
        lock = threading.Lock()

        def handler(request):
            length = int(request.headers.get("Content-Length", 0))
            body = json.loads(request.rfile.read(length))
            with lock:
                captured.append(body)
            payload = b'{"request_id":"req_1","status":200,"body":{},"timing":{}}'
            request.send_response(200)
            request.send_header("Content-Type", "application/json")
            request.send_header("Content-Length", str(len(payload)))
            request.end_headers()
            request.wfile.write(payload)

        server = _Server(handler)
        self.addCleanup(server.close)
        client = Client(server.url)
        request = Request(method="GET", url="https://example.com", replayable=False)

        with ThreadPoolExecutor(max_workers=8) as executor:
            responses = list(executor.map(lambda _: client.do(request), range(16)))

        self.assertEqual(len(responses), 16)
        self.assertEqual(len(captured), 16)
        self.assertTrue(all(body["replayable"] is False for body in captured))
        self.assertIs(request.replayable, False)

    def test_control_routing_error_is_returned_as_api_error(self):
        def handler(request):
            length = int(request.headers.get("Content-Length", 0))
            payload = json.loads(request.rfile.read(length))
            self.assertEqual(payload["routing"], {"country": "AUS"})
            body = json.dumps(
                {
                    "category": "client",
                    "code": "invalid_request",
                    "message": "routing.country must be a two-letter ISO country code",
                    "retryable": False,
                }
            ).encode()
            request.send_response(400)
            request.send_header("Content-Type", "application/json")
            request.send_header("Content-Length", str(len(body)))
            request.end_headers()
            request.wfile.write(body)

        server = _Server(handler)
        self.addCleanup(server.close)
        with self.assertRaises(APIError) as error:
            Client(server.url).do(Request(method="GET", url="https://example.com", routing=RoutingHints(country="AUS")))
        self.assertEqual(error.exception.http_status, 400)
        self.assertEqual(error.exception.response.code, "invalid_request")

    def test_api_error(self):
        def handler(request):
            length = int(request.headers.get("Content-Length", 0))
            request.rfile.read(length)
            payload = json.dumps({"code": "auth_failure", "message": "Authentication failed"}).encode()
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

    def test_api_error_with_non_json_body(self):
        body = b"<html><body>Bad Gateway</body></html>"

        def handler(request):
            length = int(request.headers.get("Content-Length", 0))
            request.rfile.read(length)
            request.send_response(502)
            request.send_header("Content-Type", "text/html")
            request.send_header("Content-Length", str(len(body)))
            request.end_headers()
            request.wfile.write(body)

        server = _Server(handler)
        self.addCleanup(server.close)
        with self.assertRaises(APIError) as error:
            Client(server.url).do(Request(method="GET", url="https://example.com"))
        self.assertEqual(error.exception.http_status, 502)
        self.assertEqual(error.exception.response.message, body.decode())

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

        absent = ErrorResponse.from_json({"code": "upstream_proxy_failure"})
        self.assertIsNone(absent.upstream_status)


if __name__ == "__main__":
    unittest.main()
