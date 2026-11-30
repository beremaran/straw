"""Standard-library Python client for Straw's REST request endpoint."""

from __future__ import annotations

import json
from dataclasses import dataclass, field
from enum import Enum
from typing import Any, Dict, List, Optional, Union
from urllib.error import HTTPError
from urllib.parse import quote
from urllib.request import Request as _URLRequest
from urllib.request import urlopen

_REQUESTS_PATH = "/api/v1/requests"
_RECEIPTS_PATH = "/api/v1/receipts"
_REPLAYABLE_METHODS = {"GET", "HEAD", "OPTIONS"}


class BodyMode(str, Enum):
    INLINE_BASE64 = "inline_base64"
    RECEIPT = "receipt"


class ReceiptDirection(str, Enum):
    REQUEST = "request"
    RESPONSE = "response"


class ReceiptState(str, Enum):
    UPLOADING = "uploading"
    VERIFYING = "verifying"
    VERIFIED = "verified"
    ASSIGNED = "assigned"
    CONSUMED = "consumed"
    REJECTED = "rejected"
    CANCELLED = "cancelled"
    EXPIRED = "expired"


def _parse_enum(enum_type: type, value: Any, name: str, *, allow_empty: bool = True) -> Any:
    if allow_empty and value == "":
        return value
    try:
        return enum_type(value)
    except ValueError as error:
        raise ValueError(f"invalid {name}: {value!r}") from error


def _expect_object(value: Any, shape: str) -> Dict[str, Any]:
    if not isinstance(value, dict):
        raise ValueError(f"{shape} must be a JSON object")
    return value


def _field(
    data: Dict[str, Any],
    name: str,
    expected: type,
    shape: str,
    *,
    required: bool = True,
    default: Any = None,
) -> Any:
    if name not in data:
        if required:
            raise ValueError(f"{shape}.{name} is required")
        return default
    value = data[name]
    if not isinstance(value, expected) or (expected is int and isinstance(value, bool)):
        raise ValueError(f"{shape}.{name} must be {expected.__name__}")
    return value


@dataclass
class Header:
    name: str
    value_base64: str = ""

    def to_json(self) -> Dict[str, str]:
        return {"name": self.name, "value_base64": self.value_base64}

    @staticmethod
    def from_json(data: Dict[str, Any]) -> "Header":
        data = _expect_object(data, "header")
        return Header(
            name=_field(data, "name", str, "header"),
            value_base64=_field(data, "value_base64", str, "header"),
        )


@dataclass
class RequestBody:
    """Request body selection.

    ``mode`` accepts a ``BodyMode`` member, its string value (``"inline_base64"`` or
    ``"receipt"``), or the empty string, and rejects any other value with ``ValueError``
    at construction or serialization time.
    """

    mode: Union[BodyMode, str] = BodyMode.INLINE_BASE64
    data_base64: str = ""
    receipt_id: str = ""

    def __post_init__(self) -> None:
        self.mode = _parse_enum(BodyMode, self.mode, "body mode")

    def to_json(self) -> Dict[str, str]:
        mode = _parse_enum(BodyMode, self.mode, "body mode")
        data = {"mode": mode.value if isinstance(mode, BodyMode) else mode}
        if self.data_base64:
            data["data_base64"] = self.data_base64
        if self.receipt_id:
            data["receipt_id"] = self.receipt_id
        return data


@dataclass
class RoutingHints:
    """Optional per-request routing constraints understood by Control.

    Control validates routing values and remains authoritative for routing behavior.
    """

    tags: List[str] = field(default_factory=list)
    country: str = ""
    region: str = ""
    ip_type: str = ""
    sticky_session_id: str = ""

    def to_json(self) -> Dict[str, Any]:
        # Tags serialize only as a non-empty list; an empty or non-list value
        # is omitted so Python cannot emit what Go's omitempty []string cannot
        # represent. Control validates the remaining scalar routing values.
        data: Dict[str, Any] = {}
        if isinstance(self.tags, list) and self.tags:
            data["tags"] = list(self.tags)
        for name in ("country", "region", "ip_type", "sticky_session_id"):
            value = getattr(self, name)
            if value:
                data[name] = value
        return data


@dataclass
class Request:
    """A request submitted through Control's REST API.

    ``response_body_mode`` accepts a ``BodyMode`` member, its string value
    (``"inline_base64"`` or ``"receipt"``), or the empty string for "unspecified",
    and rejects any other value with ``ValueError`` at construction or
    serialization time.
    """

    method: str
    url: str
    headers: List[Header] = field(default_factory=list)
    body: Optional[RequestBody] = None
    routing: Optional[RoutingHints] = None
    fingerprint_profile: str = ""
    timeout_ms: int = 0
    replayable: Optional[bool] = None
    response_body_mode: Union[BodyMode, str] = ""

    def __post_init__(self) -> None:
        if self.replayable is not None and not isinstance(self.replayable, bool):
            raise TypeError("replayable must be a bool or None")
        self.response_body_mode = _parse_enum(BodyMode, self.response_body_mode, "response body mode")

    def to_json(self) -> Dict[str, Any]:
        # The safe-method default is applied at serialization, matching the Go
        # SDK's MarshalJSON, so any serialization of a GET/HEAD/OPTIONS request
        # carries replayable=true unless the caller set it explicitly.
        replayable = self.replayable
        if replayable is None and self.method.upper() in _REPLAYABLE_METHODS:
            replayable = True

        data: Dict[str, Any] = {"method": self.method, "url": self.url}
        if replayable is not None:
            data["replayable"] = replayable
        if self.headers:
            data["headers"] = [header.to_json() for header in self.headers]
        if self.body is not None:
            data["body"] = self.body.to_json()
        if self.routing is not None:
            data["routing"] = self.routing.to_json()
        if self.fingerprint_profile:
            data["fingerprint_profile"] = self.fingerprint_profile
        if self.timeout_ms:
            data["timeout_ms"] = self.timeout_ms
        response_body_mode = _parse_enum(BodyMode, self.response_body_mode, "response body mode")
        if response_body_mode:
            data["response_body_mode"] = (
                response_body_mode.value if isinstance(response_body_mode, BodyMode) else response_body_mode
            )
        return data


@dataclass
class ResponseBody:
    """Response body carried by a Straw response.

    ``mode`` accepts a ``BodyMode`` member, its string value (``"inline_base64"``
    or ``"receipt"``), or the empty string, and rejects any other value with
    ``ValueError``.
    """

    mode: Union[BodyMode, str] = ""
    data_base64: str = ""
    truncated: bool = False
    receipt_id: str = ""
    size_bytes: int = 0
    sha256_hex: str = ""

    def __post_init__(self) -> None:
        self.mode = _parse_enum(BodyMode, self.mode, "response body mode")

    @staticmethod
    def from_json(data: Dict[str, Any]) -> "ResponseBody":
        data = _expect_object(data, "response.body")
        return ResponseBody(
            mode=_field(data, "mode", str, "response.body"),
            data_base64=_field(data, "data_base64", str, "response.body", required=False, default=""),
            truncated=_field(data, "truncated", bool, "response.body"),
            receipt_id=_field(data, "receipt_id", str, "response.body", required=False, default=""),
            size_bytes=_field(data, "size_bytes", int, "response.body", required=False, default=0),
            sha256_hex=_field(data, "sha256_hex", str, "response.body", required=False, default=""),
        )


@dataclass
class Receipt:
    receipt_id: str
    direction: ReceiptDirection
    state: ReceiptState
    size_bytes: int
    sha256_hex: str
    status_url: str = ""
    part_upload_template: str = ""
    complete_url: str = ""
    download_url: str = ""

    def __post_init__(self) -> None:
        self.direction = _parse_enum(ReceiptDirection, self.direction, "receipt direction", allow_empty=False)
        self.state = _parse_enum(ReceiptState, self.state, "receipt state", allow_empty=False)

    @staticmethod
    def from_json(data: Dict[str, Any]) -> "Receipt":
        data = _expect_object(data, "receipt")
        return Receipt(
            receipt_id=_field(data, "receipt_id", str, "receipt"),
            direction=_field(data, "direction", str, "receipt"),
            state=_field(data, "state", str, "receipt"),
            size_bytes=_field(data, "size_bytes", int, "receipt"),
            sha256_hex=_field(data, "sha256_hex", str, "receipt"),
            status_url=_field(data, "status_url", str, "receipt"),
            part_upload_template=_field(data, "part_upload_template", str, "receipt", required=False, default=""),
            complete_url=_field(data, "complete_url", str, "receipt", required=False, default=""),
            download_url=_field(data, "download_url", str, "receipt", required=False, default=""),
        )


@dataclass
class Timing:
    routing_ms: int = 0
    assignment_ms: int = 0
    egress_ms: int = 0
    total_ms: int = 0

    @staticmethod
    def from_json(data: Dict[str, Any]) -> "Timing":
        data = _expect_object(data, "response.timing")
        return Timing(
            routing_ms=_field(data, "routing_ms", int, "response.timing"),
            assignment_ms=_field(data, "assignment_ms", int, "response.timing"),
            egress_ms=_field(data, "egress_ms", int, "response.timing"),
            total_ms=_field(data, "total_ms", int, "response.timing"),
        )


@dataclass
class Response:
    request_id: str
    status: int
    headers: List[Header]
    body: ResponseBody
    timing: Timing

    @staticmethod
    def from_json(data: Dict[str, Any]) -> "Response":
        data = _expect_object(data, "response")
        headers = _field(data, "headers", list, "response", required=False, default=[])
        return Response(
            request_id=_field(data, "request_id", str, "response"),
            status=_field(data, "status", int, "response"),
            headers=[Header.from_json(header) for header in headers],
            body=ResponseBody.from_json(_field(data, "body", dict, "response")),
            timing=Timing.from_json(_field(data, "timing", dict, "response")),
        )


@dataclass
class ErrorResponse:
    category: str = ""
    code: str = ""
    message: str = ""
    retryable: bool = False
    request_id: str = ""
    timeout_type: str = ""
    retry_after_ms: int = 0
    upstream_status: Optional[int] = None
    details: Dict[str, str] = field(default_factory=dict)

    @staticmethod
    def from_json(data: Dict[str, Any]) -> "ErrorResponse":
        data = _expect_object(data, "error")
        details = _field(data, "details", dict, "error", required=False, default={})
        if any(not isinstance(key, str) or not isinstance(value, str) for key, value in details.items()):
            raise ValueError("error.details must map strings to strings")
        upstream_status = data.get("upstream_status")
        if upstream_status is not None and (not isinstance(upstream_status, int) or isinstance(upstream_status, bool)):
            raise ValueError("error.upstream_status must be an integer or null")
        return ErrorResponse(
            category=_field(data, "category", str, "error"),
            code=_field(data, "code", str, "error"),
            message=_field(data, "message", str, "error"),
            retryable=_field(data, "retryable", bool, "error"),
            request_id=_field(data, "request_id", str, "error"),
            timeout_type=_field(data, "timeout_type", str, "error", required=False, default=""),
            retry_after_ms=_field(data, "retry_after_ms", int, "error", required=False, default=0),
            upstream_status=upstream_status,
            details=details,
        )


class APIError(Exception):
    def __init__(self, http_status: int, response: ErrorResponse):
        self.http_status = http_status
        self.response = response
        super().__init__(response.message or response.code)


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
            # Older supported Pythons' http.client reject a negative size
            # instead of reading the remainder, so do it explicitly.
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
