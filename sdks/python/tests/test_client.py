import json
import os
import socket
import sys
import threading
import time
import unittest
from concurrent.futures import ThreadPoolExecutor
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

sys.path.insert(0, os.path.join(os.path.dirname(__file__), ".."))

from straw import (  # noqa: E402
    APIError,
    BodyMode,
    Client,
    ErrorResponse,
    Header,
    Receipt,
    ReceiptDirection,
    ReceiptDownload,
    ReceiptState,
    Request,
    RequestBody,
    Response,
    ResponseBody,
    RoutingHints,
)


class _Server:
    def __init__(self, handler):
        class _Handler(BaseHTTPRequestHandler):
            def _handle(self):
                handler(self)

            def log_message(self, *_args):
                pass

        for method in ("GET", "POST", "PUT"):
            setattr(_Handler, f"do_{method}", _Handler._handle)

        class _ThreadingHTTPServer(ThreadingHTTPServer):
            # The default request_queue_size (5) is too small for concurrent
            # connection bursts: macOS resets connections that overflow the
            # accept queue, while Linux silently drops the SYN. A larger
            # backlog keeps the concurrency tests stable on both.
            request_queue_size = 64

        self.httpd = _ThreadingHTTPServer(("127.0.0.1", 0), _Handler)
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
        self.assertNotIn("replayable", Request(method="POST", url="https://example.com").to_json())
        self.assertNotIn("replayable", Request(method="DELETE", url="https://example.com").to_json())

    def test_safe_method_serialization_applies_replayable_default(self):
        # Direct serialization applies the safe-method default, matching Go's
        # MarshalJSON, without going through Client.do.
        for method in ("GET", "HEAD", "OPTIONS"):
            self.assertIs(Request(method=method, url="https://example.com").to_json()["replayable"], True)

    def test_request_replayable_explicit_false_is_preserved(self):
        request = Request(method="GET", url="https://example.com", replayable=False)
        self.assertIs(request.to_json()["replayable"], False)

    def test_routing_values_are_serialized_for_control_validation(self):
        # Non-list tags are omitted because Go's omitempty []string cannot
        # represent them; scalar values still pass through for Control.
        self.assertEqual(RoutingHints(tags="premium", region=123).to_json(), {"region": 123})
        self.assertEqual(RoutingHints(tags=None).to_json(), {})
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
        self.assertIs(request.body.mode, BodyMode.RECEIPT)
        self.assertIs(request.response_body_mode, BodyMode.RECEIPT)
        body = ResponseBody.from_json(
            {"mode": "receipt", "receipt_id": "rcpt_2", "size_bytes": 42, "sha256_hex": "sum", "truncated": False}
        )
        self.assertIs(body.mode, BodyMode.RECEIPT)
        self.assertEqual(body.receipt_id, "rcpt_2")
        self.assertEqual(body.size_bytes, 42)

    def test_receipt_enums_parse_from_json(self):
        receipt = Receipt.from_json(
            {
                "receipt_id": "rcpt_1",
                "direction": "request",
                "state": "verified",
                "size_bytes": 4,
                "sha256_hex": "sum",
                "status_url": "/api/v1/receipts/rcpt_1",
            }
        )
        self.assertIs(receipt.direction, ReceiptDirection.REQUEST)
        self.assertIs(receipt.state, ReceiptState.VERIFIED)

    def test_create_receipt_rejects_unknown_direction_before_request(self):
        client = Client("http://127.0.0.1:1")
        with self.assertRaises(ValueError):
            client.create_receipt("stream", 4, "sum")

    def test_unknown_modes_and_receipt_values_are_rejected(self):
        with self.assertRaises(ValueError):
            RequestBody(mode="archive")
        with self.assertRaises(ValueError):
            ResponseBody.from_json({"mode": "archive"})
        with self.assertRaises(ValueError):
            Receipt.from_json({"direction": "stream", "state": "verified"})

    def test_request_serialization_revalidates_mutated_modes(self):
        body = RequestBody()
        body.mode = "archive"
        with self.assertRaises(ValueError):
            body.to_json()

        request = Request(method="GET", url="https://example.com")
        request.response_body_mode = "archive"
        with self.assertRaises(ValueError):
            request.to_json()

    def test_receipt_methods_escape_receipt_id(self):
        receipt_id = "rcpt/a?b#c%2F"
        escaped_id = "rcpt%2Fa%3Fb%23c%252F"
        paths = []

        def handler(request):
            paths.append(request.path)
            if len(paths) == 4:
                payload = b"body"
            else:
                payload = b'{"receipt_id":"rcpt_1","direction":"request","state":"uploading","size_bytes":4,"sha256_hex":"sum","status_url":"/api/v1/receipts/rcpt_1"}'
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
        with client.download_receipt(receipt_id) as download:
            self.assertEqual(download.read(), b"body")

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

    def test_response_parsers_reject_wrong_field_types(self):
        with self.assertRaisesRegex(ValueError, "response.body.truncated must be bool"):
            ResponseBody.from_json({"mode": "inline_base64", "truncated": 0})
        with self.assertRaisesRegex(ValueError, "response.timing.routing_ms must be int"):
            Response.from_json(
                {
                    "request_id": "req_1",
                    "status": 200,
                    "body": {"mode": "inline_base64", "truncated": False},
                    "timing": {"routing_ms": True, "assignment_ms": 0, "egress_ms": 0, "total_ms": 0},
                }
            )
        with self.assertRaisesRegex(ValueError, "receipt.size_bytes must be int"):
            Receipt.from_json(
                {
                    "receipt_id": "rcpt_1",
                    "direction": "request",
                    "state": "uploading",
                    "size_bytes": True,
                    "sha256_hex": "sum",
                    "status_url": "/api/v1/receipts/rcpt_1",
                }
            )
        with self.assertRaisesRegex(ValueError, "error.retryable is required"):
            ErrorResponse.from_json({"category": "client", "code": "invalid_request", "message": "bad request"})
        with self.assertRaisesRegex(ValueError, "error.details must map strings to strings"):
            ErrorResponse.from_json(
                {
                    "category": "client",
                    "code": "invalid_request",
                    "message": "bad request",
                    "retryable": False,
                    "request_id": "req_1",
                    "details": {"reason": 1},
                }
            )

    def test_receipt_operations_keep_their_http_contract(self):
        requests = []
        receipt = {
            "receipt_id": "rcpt_1",
            "direction": "request",
            "state": "verified",
            "size_bytes": 4,
            "sha256_hex": "sum",
            "status_url": "/api/v1/receipts/rcpt_1",
        }

        def handler(request):
            body = request.rfile.read(int(request.headers.get("Content-Length", 0)))
            requests.append((request.command, request.path, body, request.headers.get("X-Straw-Part-SHA256")))
            payload = b"body" if request.path.endswith("/content") else json.dumps(receipt).encode()
            request.send_response(200)
            request.send_header("Content-Length", str(len(payload)))
            request.end_headers()
            request.wfile.write(payload)

        server = _Server(handler)
        self.addCleanup(server.close)
        client = Client(server.url, "secret")

        created = client.create_receipt("request", 4, "sum", "upload-1")
        client.upload_receipt_part(created.receipt_id, 1, b"body", "sum")
        client.complete_receipt(created.receipt_id)
        client.get_receipt(created.receipt_id)
        with client.download_receipt(created.receipt_id) as download:
            self.assertEqual(download.read(), b"body")

        self.assertEqual(
            [request[:2] for request in requests],
            [
                ("POST", "/api/v1/receipts"),
                ("PUT", "/api/v1/receipts/rcpt_1/parts/1"),
                ("POST", "/api/v1/receipts/rcpt_1/complete"),
                ("GET", "/api/v1/receipts/rcpt_1"),
                ("GET", "/api/v1/receipts/rcpt_1/content"),
            ],
        )
        self.assertEqual(
            json.loads(requests[0][2]),
            {
                "direction": "request",
                "size_bytes": 4,
                "sha256_hex": "sum",
                "idempotency_key": "upload-1",
            },
        )
        self.assertEqual(requests[1][2:], (b"body", "sum"))

    def test_download_receipt_streams_chunked_body(self):
        # A multi-chunk body sent with chunked transfer encoding. Read sizes
        # deliberately cross chunk boundaries to prove reads are served
        # incrementally rather than from a fully buffered body.
        chunks = [b"first-chunk-bytes", b"second-chunk-bytes", b"final-chunk"]
        expected = b"".join(chunks)
        server_finished = threading.Event()

        def handler(request):
            request.send_response(200)
            request.send_header("Transfer-Encoding", "chunked")
            request.end_headers()
            for chunk in chunks:
                request.wfile.write(b"%x\r\n%s\r\n" % (len(chunk), chunk))
                request.wfile.flush()
                time.sleep(0.05)
            request.wfile.write(b"0\r\n\r\n")
            request.wfile.flush()
            server_finished.set()

        server = _Server(handler)
        self.addCleanup(server.close)
        client = Client(server.url)

        download = client.download_receipt("rcpt_1")
        self.assertIsInstance(download, ReceiptDownload)

        with download:
            first = download.read(8)
            self.assertFalse(server_finished.is_set(), "first read waited for the whole body")
            second = download.read(10)
            rest = download.read()

        self.assertEqual(first, expected[:8])
        self.assertEqual(second, expected[8:18])
        self.assertEqual(rest, expected[18:])
        self.assertEqual(first + second + rest, expected)

    def test_download_receipt_reads_remainder_with_default_size(self):
        payload = b"0123456789abcdef"

        def handler(request):
            request.send_response(200)
            request.send_header("Content-Length", str(len(payload)))
            request.end_headers()
            request.wfile.write(payload)

        server = _Server(handler)
        self.addCleanup(server.close)
        client = Client(server.url)

        download = client.download_receipt("rcpt_1")
        self.assertEqual(download.read(4), b"0123")
        self.assertEqual(download.read(), b"456789abcdef")
        download.close()

    def test_download_receipt_http_errors_keep_the_api_error_contract(self):
        def handler(request):
            payload = json.dumps(
                {
                    "category": "egress",
                    "code": "upstream_proxy_failure",
                    "message": "download failed",
                    "retryable": True,
                    "request_id": "req_1",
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
            Client(server.url).download_receipt("rcpt_1")
        self.assertEqual(error.exception.http_status, 502)
        self.assertEqual(error.exception.response.code, "upstream_proxy_failure")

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
            # Sleep well past the client's 0.2s timeout so no response can
            # arrive in time, then finish so server shutdown can return.
            time.sleep(1)
            request.send_response(200)
            request.end_headers()

        server = _Server(handler)
        self.addCleanup(server.close)
        start = time.monotonic()
        with self.assertRaises(OSError) as error:
            Client(server.url, timeout=0.2).do(Request(method="GET", url="https://example.com"))
        # socket.timeout is TimeoutError itself on 3.10+; on 3.9 it is a
        # distinct class sharing only the OSError base, so check for both.
        self.assertIsInstance(error.exception, (socket.timeout, TimeoutError))
        self.assertLess(time.monotonic() - start, 0.9, "client waited out the handler instead of timing out")


if __name__ == "__main__":
    unittest.main()
