import io
import json
import unittest

from straw import APIError, CancelToken, Client

from test_server import _Server

_RECEIPT = json.dumps(
    {
        "receipt_id": "rcpt_1",
        "direction": "request",
        "state": "uploading",
        "size_bytes": 4,
        "sha256_hex": "sum",
        "status_url": "/api/v1/receipts/rcpt_1",
    }
).encode()


class _TrackingStream:
    def __init__(self, data, on_read=None):
        self._inner = io.BytesIO(data)
        self.read_sizes = []
        self._on_read = on_read

    def read(self, size=-1):
        self.read_sizes.append(size)
        if self._on_read is not None:
            self._on_read()
        return self._inner.read(size)

    def seek(self, *args, **kwargs):
        return self._inner.seek(*args, **kwargs)

    def tell(self):
        return self._inner.tell()


class _NonSeekableStream:
    def __init__(self, data):
        self._inner = io.BytesIO(data)

    def read(self, size=-1):
        return self._inner.read(size)


class UploadStreamTests(unittest.TestCase):
    def _upload_server(self, captured):
        def handler(request):
            length = int(request.headers.get("Content-Length", 0))
            captured["content_length"] = request.headers.get("Content-Length")
            captured["checksum"] = request.headers.get("X-Straw-Part-SHA256")
            captured["body"] = request.rfile.read(length)
            try:
                request.send_response(200)
                request.send_header("Content-Length", str(len(_RECEIPT)))
                request.end_headers()
                request.wfile.write(_RECEIPT)
            except (BrokenPipeError, ConnectionResetError):
                pass

        return _Server(handler)

    def test_upload_streams_file_like_in_bounded_chunks(self):
        payload = bytes(range(256)) * 700
        captured = {}
        server = self._upload_server(captured)
        self.addCleanup(server.close)
        stream = _TrackingStream(payload)
        Client(server.url).upload_receipt_part("rcpt_1", 1, stream, "sum")
        self.assertEqual(captured["body"], payload)
        self.assertEqual(captured["content_length"], str(len(payload)))
        self.assertEqual(captured["checksum"], "sum")
        self.assertTrue(stream.read_sizes)
        self.assertLessEqual(max(stream.read_sizes), 65536)

    def test_upload_accepts_non_seekable_stream_with_explicit_size(self):
        captured = {}
        server = self._upload_server(captured)
        self.addCleanup(server.close)
        Client(server.url).upload_receipt_part("rcpt_1", 2, _NonSeekableStream(b"streamed"), "sum", size=8)
        self.assertEqual(captured["body"], b"streamed")
        self.assertEqual(captured["content_length"], "8")

    def test_upload_requires_size_for_non_seekable_stream(self):
        with self.assertRaisesRegex(ValueError, "size is required for non-seekable streams"):
            Client("http://example.test").upload_receipt_part("rcpt_1", 1, _NonSeekableStream(b"data"))

    def test_upload_rejects_size_mismatch_for_bytes(self):
        with self.assertRaisesRegex(ValueError, "does not match data length"):
            Client("http://example.test").upload_receipt_part("rcpt_1", 1, b"data", size=99)

    def test_upload_cancels_between_stream_chunks(self):
        captured = {}
        server = self._upload_server(captured)
        self.addCleanup(server.close)
        token = CancelToken()
        stream = _TrackingStream(b"x" * 70000, on_read=token.cancel)
        with self.assertRaises(APIError) as error:
            Client(server.url).upload_receipt_part("rcpt_1", 1, stream, cancel=token)
        self.assertEqual(error.exception.response.category, "transport")
        self.assertEqual(error.exception.response.code, "cancelled")


if __name__ == "__main__":
    unittest.main()
