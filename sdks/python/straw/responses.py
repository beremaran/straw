"""Response-side wire types for Straw's REST API."""

from __future__ import annotations

from dataclasses import dataclass, field
from typing import Any, Dict, List, Optional, Union

from .types import BodyMode, Header, _expect_object, _field, _parse_enum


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
