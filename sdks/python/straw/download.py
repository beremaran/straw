"""Streamed receipt download wrapper."""

from __future__ import annotations

from typing import Any, Optional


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
