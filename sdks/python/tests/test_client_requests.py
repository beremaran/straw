import json
import threading
import time
import unittest
from concurrent.futures import ThreadPoolExecutor

from straw import APIError, Client, Header, Request, RoutingHints

from test_server import _Server


class ClientRequestTests(unittest.TestCase):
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
                    "timing": {"routing_ms": 1, "assignment_ms": 2, "egress_ms": 3, "total_ms": 6},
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
            payload = (
                b'{"request_id":"req_1","status":200,"body":{"mode":"inline_base64","truncated":false},'
                b'"timing":{"routing_ms":1,"assignment_ms":2,"egress_ms":3,"total_ms":6}}'
            )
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
                    "request_id": "req_1",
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

    def test_malformed_success_responses_are_rejected(self):
        def handler(request):
            request.rfile.read(int(request.headers.get("Content-Length", 0)))
            payload = b'{"request_id":"req_1","body":{"mode":"inline_base64","truncated":false}}'
            request.send_response(200)
            request.send_header("Content-Length", str(len(payload)))
            request.end_headers()
            request.wfile.write(payload)

        server = _Server(handler)
        self.addCleanup(server.close)
        with self.assertRaisesRegex(ValueError, "response.status is required"):
            Client(server.url).do(Request(method="GET", url="https://example.com"))

    def test_do_wraps_html_error_body(self):
        def handler(request):
            payload = b"<html><body>gateway failure</body></html>"
            request.send_response(502)
            request.send_header("Content-Type", "text/html")
            request.send_header("Content-Length", str(len(payload)))
            request.end_headers()
            request.wfile.write(payload)

        server = _Server(handler)
        self.addCleanup(server.close)
        with self.assertRaises(APIError) as raised:
            Client(server.url).do(Request(method="GET", url="https://example.com"))

        self.assertEqual(raised.exception.http_status, 502)
        self.assertEqual(raised.exception.response.code, "http_error")
        self.assertIn("gateway failure", raised.exception.response.message)

    def test_client_timeout_fails_before_the_handler_responds(self):
        def handler(request):
            time.sleep(1)
            request.send_response(200)
            request.end_headers()

        server = _Server(handler)
        self.addCleanup(server.close)
        start = time.monotonic()
        with self.assertRaises(APIError) as error:
            Client(server.url, timeout=0.2).do(Request(method="GET", url="https://example.com"))

        self.assertEqual(error.exception.http_status, 0)
        self.assertEqual(error.exception.response.category, "transport")
        self.assertEqual(error.exception.response.code, "transport_error")
        self.assertLess(time.monotonic() - start, 0.9, "client waited out the handler instead of timing out")


if __name__ == "__main__":
    unittest.main()
