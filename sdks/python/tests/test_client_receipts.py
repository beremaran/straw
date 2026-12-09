import json
import threading
import time
import unittest

from straw import APIError, Client, ReceiptDownload

from test_server import _Server


class ClientReceiptTests(unittest.TestCase):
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


if __name__ == "__main__":
    unittest.main()
