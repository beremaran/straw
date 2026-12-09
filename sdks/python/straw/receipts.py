"""Receipt wire types for Straw's REST API."""

from __future__ import annotations

from dataclasses import dataclass
from enum import Enum
from typing import Any, Dict

from .types import _expect_object, _field, _parse_enum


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
