import io
import json
import threading
import unittest
from urllib.error import HTTPError, URLError

from straw import APIError, CancelToken, Client, Header, Request

_RESPONSE = json.dumps(
    {
        "request_id": "req_1",
        "status": 200,
        "body": {"mode": "inline_base64", "truncated": False},
        "timing": {"routing_ms": 1, "assignment_ms": 2, "egress_ms": 3, "total_ms": 6},
    }
).encode()


class _FakeResponse:
    def __init__(self, payload, status=200):
        self._payload = payload
        self.status = status

    def getcode(self):
        return self.status

    def read(self, size=-1):
        if size is None or size < 0:
            data, self._payload = self._payload, b""
            return data
        data, self._payload = self._payload[:size], self._payload[size:]
        return data

    def close(self):
        pass


class ClientTransportTests(unittest.TestCase):
    def test_custom_transport_receives_request_and_per_request_timeout(self):
        seen = []

        def transport(request, timeout):
            seen.append((request.full_url, request.get_method(), request.headers.get("Authorization"), timeout))
            return _FakeResponse(_RESPONSE)

        client = Client("http://example.test", "secret", timeout=30, transport=transport)
        response = client.do(
            Request(method="GET", url="https://example.com", headers=[Header("X-Test", "dmFsdWU=")]),
            timeout=2.5,
        )
        self.assertEqual(response.status, 200)
        self.assertEqual(seen, [("http://example.test/api/v1/requests", "POST", "Bearer secret", 2.5)])

        client.do(Request(method="GET", url="https://example.com"))
        self.assertEqual(seen[-1][3], 30, "constructor timeout should apply when no per-request timeout is given")

    def test_transport_url_error_surfaces_as_api_error(self):
        def transport(request, timeout):
            raise URLError("connection refused")

        with self.assertRaises(APIError) as error:
            Client("http://example.test", transport=transport).do(Request(method="GET", url="https://example.com"))
        self.assertEqual(error.exception.http_status, 0)
        self.assertEqual(error.exception.response.category, "transport")
        self.assertEqual(error.exception.response.code, "transport_error")

    def test_transport_timeout_surfaces_as_api_error(self):
        def transport(request, timeout):
            raise TimeoutError("timed out")

        with self.assertRaises(APIError) as error:
            Client("http://example.test", transport=transport).do(Request(method="GET", url="https://example.com"))
        self.assertEqual(error.exception.response.category, "transport")

    def test_transport_returned_error_status_surfaces_as_api_error(self):
        def transport(request, timeout):
            return _FakeResponse(b"upstream unavailable", status=502)

        with self.assertRaises(APIError) as error:
            Client("http://example.test", transport=transport).do(Request(method="GET", url="https://example.com"))
        self.assertEqual(error.exception.http_status, 502)
        self.assertEqual(error.exception.response.code, "http_error")
        self.assertEqual(error.exception.response.message, "upstream unavailable")

    def test_transport_http_error_surfaces_as_api_error(self):
        def transport(request, timeout):
            payload = json.dumps(
                {
                    "category": "client",
                    "code": "auth_failure",
                    "message": "Authentication failed",
                    "retryable": False,
                    "request_id": "req_1",
                }
            ).encode()
            raise HTTPError(request.full_url, 401, "Unauthorized", {}, io.BytesIO(payload))

        with self.assertRaises(APIError) as error:
            Client("http://example.test", transport=transport).do(Request(method="GET", url="https://example.com"))
        self.assertEqual(error.exception.http_status, 401)
        self.assertEqual(error.exception.response.code, "auth_failure")

    def test_cancelled_token_stops_request_before_transport_runs(self):
        called = []

        def transport(request, timeout):
            called.append(request)
            return _FakeResponse(_RESPONSE)

        token = CancelToken()
        token.cancel()
        with self.assertRaises(APIError) as error:
            Client("http://example.test", transport=transport).do(
                Request(method="GET", url="https://example.com"), cancel=token
            )
        self.assertEqual(called, [])
        self.assertEqual(error.exception.response.category, "transport")
        self.assertEqual(error.exception.response.code, "cancelled")

    def test_threading_event_is_accepted_as_cancel_handle(self):
        event = threading.Event()
        event.set()
        with self.assertRaises(APIError) as error:
            Client("http://example.test", transport=lambda r, t: _FakeResponse(_RESPONSE)).do(
                Request(method="GET", url="https://example.com"), cancel=event
            )
        self.assertEqual(error.exception.response.code, "cancelled")

    def test_non_callable_transport_is_rejected(self):
        with self.assertRaises(TypeError):
            Client("http://example.test", transport="nope")


if __name__ == "__main__":
    unittest.main()
