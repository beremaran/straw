"""Standard-library Python client for Straw's REST request endpoint."""

from __future__ import annotations

import json
from typing import Any, Dict, Optional, Union
from urllib.error import HTTPError
from urllib.parse import quote
from urllib.request import Request as _URLRequest
from urllib.request import urlopen

from .receipts import Receipt, ReceiptDirection
from .responses import APIError, ErrorResponse, Response
from .types import _parse_enum, Request

_REQUESTS_PATH = "/api/v1/requests"
_RECEIPTS_PATH = "/api/v1/receipts"


class ReceiptDownload:
    """A streamed receipt body returned by ``Client.download_receipt``.

    Wraps the open HTTP response so the body is read incrementally instead of
    being buffered in memory. Read it with ``read(size=-1)`` (a negative size
    reads the remainder) and close it with ``close()`` or by using it as a
    context manager. The connection stays open until the download is closed.
    """

    def __init__(self, response: Any) -> None:
        self._response = response

    def read(self, size: int = -1) -> bytes:
        if size < 0:
            return self._response.read()
        return self._response.read(size)

    def close(self) -> None:
        self._response.close()

    def __enter__(self) -> "ReceiptDownload":
        return self

    def __exit__(self, exc_type: Optional[type], exc: Optional[BaseException], traceback: Optional[Any]) -> None:
        self.close()


class Client:
    def __init__(self, base_url: str, token: str = "", timeout: Optional[float] = None):
        self._base_url = base_url.rstrip("/")
        self._token = token
        self._timeout = timeout

    def do(self, request: Request) -> Response:
        return Response.from_json(
            self._json_request(
                "POST",
                _REQUESTS_PATH,
                json.dumps(request.to_json()).encode("utf-8"),
                "application/json",
            )
        )

    def create_receipt(
        self, direction: Union[ReceiptDirection, str], size_bytes: int, sha256_hex: str, idempotency_key: str = ""
    ) -> Receipt:
        parsed_direction = _parse_enum(ReceiptDirection, direction, "receipt direction", allow_empty=False)
        payload = {"direction": parsed_direction.value, "size_bytes": size_bytes, "sha256_hex": sha256_hex}
        if idempotency_key:
            payload["idempotency_key"] = idempotency_key
        return Receipt.from_json(
            self._json_request("POST", _RECEIPTS_PATH, json.dumps(payload).encode(), "application/json")
        )

    def upload_receipt_part(self, receipt_id: str, part: int, data: bytes, sha256_hex: str = "") -> Receipt:
        headers = {"Content-Type": "application/octet-stream"}
        if sha256_hex:
            headers["X-Straw-Part-SHA256"] = sha256_hex
        return Receipt.from_json(
            self._json_request(
                "PUT", f"{_RECEIPTS_PATH}/{quote(receipt_id, safe='')}/parts/{part}", data, headers=headers
            )
        )

    def complete_receipt(self, receipt_id: str) -> Receipt:
        return Receipt.from_json(
            self._json_request(
                "POST", f"{_RECEIPTS_PATH}/{quote(receipt_id, safe='')}/complete", b"", "application/json"
            )
        )

    def get_receipt(self, receipt_id: str) -> Receipt:
        return Receipt.from_json(self._json_request("GET", f"{_RECEIPTS_PATH}/{quote(receipt_id, safe='')}"))

    def download_receipt(self, receipt_id: str) -> ReceiptDownload:
        """Download the stored body for a receipt, streaming it to the caller.

        Returns a :class:`ReceiptDownload` file-like object wrapping the open
        HTTP response; read it incrementally with ``read(size=-1)`` and close
        it (or use it as a context manager). This is a breaking change from
        0.2.x, which buffered the whole body and returned it as ``bytes``.
        """
        return ReceiptDownload(self._open("GET", f"{_RECEIPTS_PATH}/{quote(receipt_id, safe='')}/content"))

    def _request(
        self,
        method: str,
        path: str,
        data: Optional[bytes] = None,
        content_type: str = "",
        headers: Optional[Dict[str, str]] = None,
    ) -> bytes:
        with self._open(method, path, data, content_type, headers) as response:
            return response.read()

    def _open(
        self,
        method: str,
        path: str,
        data: Optional[bytes] = None,
        content_type: str = "",
        headers: Optional[Dict[str, str]] = None,
    ) -> Any:
        request_headers = dict(headers or {})
        if content_type:
            request_headers["Content-Type"] = content_type
        if self._token:
            request_headers["Authorization"] = f"Bearer {self._token}"
        request = _URLRequest(self._base_url + path, data=data, headers=request_headers, method=method)
        try:
            return urlopen(request, timeout=self._timeout)
        except HTTPError as exc:
            raw = exc.read()
            try:
                payload = json.loads(raw)
            except (json.JSONDecodeError, UnicodeDecodeError):
                payload = {
                    "category": "transport",
                    "code": "http_error",
                    "message": raw.decode("utf-8", "replace"),
                    "retryable": False,
                    "request_id": "",
                }
            raise APIError(exc.code, ErrorResponse.from_json(payload)) from exc

    def _json_request(
        self,
        method: str,
        path: str,
        data: Optional[bytes] = None,
        content_type: str = "",
        headers: Optional[Dict[str, str]] = None,
    ) -> Dict[str, Any]:
        return json.loads(self._request(method, path, data, content_type, headers))
