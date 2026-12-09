"""Request-side wire types for Straw's REST API."""

from __future__ import annotations

from dataclasses import dataclass, field
from enum import Enum
from typing import Any, Dict, List, Optional, Union

_REPLAYABLE_METHODS = {"GET", "HEAD", "OPTIONS"}


class BodyMode(str, Enum):
    INLINE_BASE64 = "inline_base64"
    RECEIPT = "receipt"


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
