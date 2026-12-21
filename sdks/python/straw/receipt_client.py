"""Receipt operations for :class:`straw.client.Client`."""

from __future__ import annotations

import json
from typing import Any, Optional, Union
from urllib.parse import quote

from .download import ReceiptDownload
from .receipts import Receipt, ReceiptDirection
from .transport import Cancel, _StreamingReader
from .types import _parse_enum

_RECEIPTS_PATH = "/api/v1/receipts"


class ReceiptMethods:
    def create_receipt(
        self,
        direction: Union[ReceiptDirection, str],
        size_bytes: int,
        sha256_hex: str,
        idempotency_key: str = "",
        *,
        timeout: Optional[float] = None,
        cancel: Optional[Cancel] = None,
    ) -> Receipt:
        parsed_direction = _parse_enum(ReceiptDirection, direction, "receipt direction", allow_empty=False)
        payload = {"direction": parsed_direction.value, "size_bytes": size_bytes, "sha256_hex": sha256_hex}
        if idempotency_key:
            payload["idempotency_key"] = idempotency_key
        return Receipt.from_json(
            self._json_request(
                "POST",
                _RECEIPTS_PATH,
                json.dumps(payload).encode(),
                "application/json",
                timeout=timeout,
                cancel=cancel,
            )
        )

    def upload_receipt_part(
        self,
        receipt_id: str,
        part: int,
        data: Union[bytes, bytearray, memoryview, Any],
        sha256_hex: str = "",
        *,
        size: Optional[int] = None,
        timeout: Optional[float] = None,
        cancel: Optional[Cancel] = None,
    ) -> Receipt:
        """Upload one receipt part.

        ``data`` may be ``bytes`` or a file-like object read in bounded
        chunks, so large parts need not be buffered whole. ``size`` is the
        part length in bytes and is sent as ``Content-Length``; it defaults
        to ``len(data)`` for bytes-like input and to the seekable stream's
        remaining length for file-like input. ``sha256_hex`` is sent as the
        ``X-Straw-Part-SHA256`` header when non-empty.
        """
        headers = {"Content-Type": "application/octet-stream"}
        if sha256_hex:
            headers["X-Straw-Part-SHA256"] = sha256_hex
        if isinstance(data, (bytes, bytearray, memoryview)):
            raw = bytes(data)
            if size is not None and size != len(raw):
                raise ValueError(f"size {size} does not match data length {len(raw)}")
            body: Any = raw
            headers["Content-Length"] = str(size if size is not None else len(raw))
        elif hasattr(data, "read"):
            body = _StreamingReader(data, cancel)
            headers["Content-Length"] = str(self._stream_size(data, size))
        else:
            raise TypeError("data must be bytes or a file-like object with read()")
        return Receipt.from_json(
            self._json_request(
                "PUT",
                f"{_RECEIPTS_PATH}/{quote(receipt_id, safe='')}/parts/{part}",
                body,
                headers=headers,
                timeout=timeout,
                cancel=cancel,
            )
        )

    @staticmethod
    def _stream_size(stream: Any, size: Optional[int]) -> int:
        if size is not None:
            if size < 0:
                raise ValueError("size must be non-negative")
            return size
        seek = getattr(stream, "seek", None)
        tell = getattr(stream, "tell", None)
        if callable(seek) and callable(tell):
            try:
                position = tell()
                stream.seek(0, 2)
                end = tell()
                stream.seek(position)
            except OSError:
                pass
            else:
                return end - position
        raise ValueError("size is required for non-seekable streams")

    def complete_receipt(
        self, receipt_id: str, *, timeout: Optional[float] = None, cancel: Optional[Cancel] = None
    ) -> Receipt:
        return Receipt.from_json(
            self._json_request(
                "POST",
                f"{_RECEIPTS_PATH}/{quote(receipt_id, safe='')}/complete",
                b"",
                "application/json",
                timeout=timeout,
                cancel=cancel,
            )
        )

    def get_receipt(
        self, receipt_id: str, *, timeout: Optional[float] = None, cancel: Optional[Cancel] = None
    ) -> Receipt:
        return Receipt.from_json(
            self._json_request("GET", f"{_RECEIPTS_PATH}/{quote(receipt_id, safe='')}", timeout=timeout, cancel=cancel)
        )

    def download_receipt(
        self, receipt_id: str, *, timeout: Optional[float] = None, cancel: Optional[Cancel] = None
    ) -> ReceiptDownload:
        """Download the stored body for a receipt, streaming it to the caller.

        Returns a :class:`ReceiptDownload` file-like object wrapping the open
        HTTP response; read it incrementally with ``read(size=-1)`` and close
        it (or use it as a context manager). This is a breaking change from
        0.2.x, which buffered the whole body and returned it as ``bytes``.
        """
        return ReceiptDownload(
            self._open("GET", f"{_RECEIPTS_PATH}/{quote(receipt_id, safe='')}/content", timeout=timeout, cancel=cancel)
        )
