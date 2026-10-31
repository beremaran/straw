"""Standard-library Python client for Straw's REST request endpoint."""

from __future__ import annotations

import json
from dataclasses import dataclass, field
from enum import Enum
from typing import Any, Dict, List, Optional, Union
from urllib.error import HTTPError
from urllib.request import Request as _URLRequest
from urllib.request import urlopen

REQUESTS_PATH = "/api/v1/requests"
RECEIPTS_PATH = "/api/v1/receipts"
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


def _parse_enum(enum_type, value, name, *, allow_empty=True):
    if allow_empty and value == "":
        return value
    try:
        return enum_type(value)
    except ValueError as error:
        raise ValueError(f"invalid {name}: {value!r}") from error


@dataclass
class Header:
    name: str
    value_base64: str = ""

    def to_json(self) -> Dict[str, str]:
        return {"name": self.name, "value_base64": self.value_base64}

    @staticmethod
    def from_json(data: Dict[str, Any]) -> "Header":
        return Header(name=data["name"], value_base64=data.get("value_base64", ""))


@dataclass
class RequestBody:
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

    The SDK checks only the Python value types. Control remains authoritative
    for limits, character rules, country-code validity, and routing behavior.
    """

    tags: List[str] = field(default_factory=list)
    country: str = ""
    region: str = ""
    ip_type: str = ""
    sticky_session_id: str = ""

    def __post_init__(self) -> None:
        if not isinstance(self.tags, list) or any(not isinstance(tag, str) for tag in self.tags):
            raise TypeError("routing.tags must be a list of strings")
        for name in ("country", "region", "ip_type", "sticky_session_id"):
            if not isinstance(getattr(self, name), str):
                raise TypeError(f"routing.{name} must be a string")

    def to_json(self) -> Dict[str, Any]:
        data: Dict[str, Any] = {}
        if self.tags:
            data["tags"] = list(self.tags)
        for name in ("country", "region", "ip_type", "sticky_session_id"):
            value = getattr(self, name)
            if value:
                data[name] = value
        return data


@dataclass
class Request:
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

    def apply_replayable_default(self) -> None:
        if self.replayable is None and self.method.upper() in _REPLAYABLE_METHODS:
            self.replayable = True

    def to_json(self, *, default_replayable: bool = False) -> Dict[str, Any]:
        replayable = self.replayable
        if replayable is None and default_replayable and self.method.upper() in _REPLAYABLE_METHODS:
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
        return ResponseBody(
            **{
                key: data.get(key, default)
                for key, default in {
                    "mode": "",
                    "data_base64": "",
                    "truncated": False,
                    "receipt_id": "",
                    "size_bytes": 0,
                    "sha256_hex": "",
                }.items()
            }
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
        return Receipt(
            **{
                name: data.get(name, default)
                for name, default in {
                    "receipt_id": "",
                    "direction": "",
                    "state": "",
                    "size_bytes": 0,
                    "sha256_hex": "",
                    "status_url": "",
                    "part_upload_template": "",
                    "complete_url": "",
                    "download_url": "",
                }.items()
            }
        )


@dataclass
class Timing:
    routing_ms: int = 0
    assignment_ms: int = 0
    egress_ms: int = 0
    total_ms: int = 0

    @staticmethod
    def from_json(data: Dict[str, Any]) -> "Timing":
        return Timing(**{name: data.get(name, 0) for name in ("routing_ms", "assignment_ms", "egress_ms", "total_ms")})


@dataclass
class Response:
    request_id: str
    status: int
    headers: List[Header]
    body: ResponseBody
    timing: Timing

    @staticmethod
    def from_json(data: Dict[str, Any]) -> "Response":
        return Response(
            request_id=data.get("request_id", ""),
            status=data.get("status", 0),
            headers=[Header.from_json(header) for header in data.get("headers", [])],
            body=ResponseBody.from_json(data.get("body", {})),
            timing=Timing.from_json(data.get("timing", {})),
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
        return ErrorResponse(
            category=data.get("category", ""),
            code=data.get("code", ""),
            message=data.get("message", ""),
            retryable=data.get("retryable", False),
            request_id=data.get("request_id", ""),
            timeout_type=data.get("timeout_type", ""),
            retry_after_ms=data.get("retry_after_ms", 0),
            upstream_status=data.get("upstream_status"),
            details=data.get("details", {}),
        )


class APIError(Exception):
    def __init__(self, http_status: int, response: ErrorResponse):
        self.http_status = http_status
        self.response = response
        super().__init__(response.message or response.code)


class Client:
    def __init__(self, base_url: str, token: str = "", timeout: Optional[float] = None):
        self._base_url = base_url.rstrip("/")
        self._token = token
        self._timeout = timeout

    def do(self, request: Request) -> Response:
        headers = {"Content-Type": "application/json"}
        if self._token:
            headers["Authorization"] = f"Bearer {self._token}"
        url_request = _URLRequest(
            self._base_url + REQUESTS_PATH,
            data=json.dumps(request.to_json(default_replayable=True)).encode("utf-8"),
            headers=headers,
            method="POST",
        )
        try:
            with urlopen(url_request, timeout=self._timeout) as response:
                raw = response.read()
        except HTTPError as exc:
            raise APIError(exc.code, ErrorResponse.from_json(json.loads(exc.read()))) from exc

        return Response.from_json(json.loads(raw))

    def create_receipt(
        self, direction: Union[ReceiptDirection, str], size_bytes: int, sha256_hex: str, idempotency_key: str = ""
    ) -> Receipt:
        parsed_direction = _parse_enum(ReceiptDirection, direction, "receipt direction", allow_empty=False)
        payload = {"direction": parsed_direction.value, "size_bytes": size_bytes, "sha256_hex": sha256_hex}
        if idempotency_key:
            payload["idempotency_key"] = idempotency_key
        return Receipt.from_json(
            self._json_request("POST", RECEIPTS_PATH, json.dumps(payload).encode(), "application/json")
        )

    def upload_receipt_part(self, receipt_id: str, part: int, data: bytes, sha256_hex: str = "") -> Receipt:
        headers = {"Content-Type": "application/octet-stream"}
        if sha256_hex:
            headers["X-Straw-Part-SHA256"] = sha256_hex
        return Receipt.from_json(
            self._json_request("PUT", f"{RECEIPTS_PATH}/{receipt_id}/parts/{part}", data, headers=headers)
        )

    def complete_receipt(self, receipt_id: str) -> Receipt:
        return Receipt.from_json(
            self._json_request("POST", f"{RECEIPTS_PATH}/{receipt_id}/complete", b"", "application/json")
        )

    def get_receipt(self, receipt_id: str) -> Receipt:
        return Receipt.from_json(self._json_request("GET", f"{RECEIPTS_PATH}/{receipt_id}"))

    def download_receipt(self, receipt_id: str) -> bytes:
        return self._request("GET", f"{RECEIPTS_PATH}/{receipt_id}/content")

    def _request(
        self,
        method: str,
        path: str,
        data: Optional[bytes] = None,
        content_type: str = "",
        headers: Optional[Dict[str, str]] = None,
    ) -> bytes:
        request_headers = dict(headers or {})
        if content_type:
            request_headers["Content-Type"] = content_type
        if self._token:
            request_headers["Authorization"] = f"Bearer {self._token}"
        request = _URLRequest(self._base_url + path, data=data, headers=request_headers, method=method)
        try:
            with urlopen(request, timeout=self._timeout) as response:
                return response.read()
        except HTTPError as exc:
            raw = exc.read()
            try:
                payload = json.loads(raw)
            except (json.JSONDecodeError, UnicodeDecodeError):
                payload = {"code": "http_error", "message": raw.decode("utf-8", "replace")}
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
