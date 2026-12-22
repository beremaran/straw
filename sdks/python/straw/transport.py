"""Transport, cancellation, and error mapping for the Straw client."""

from __future__ import annotations

import http.client
import json
import threading
from typing import Any, Callable, Dict, Optional, Union
from urllib.error import HTTPError, URLError
from urllib.request import Request as _URLRequest
from urllib.request import urlopen

from .responses import APIError, ErrorResponse

_CHUNK_SIZE = 65536
Transport = Callable[[_URLRequest, Optional[float]], Any]
Cancel = Union["CancelToken", threading.Event]


class CancelToken:
    """Cooperative cancellation handle passed to any client method.

    Call :meth:`cancel` from another thread to stop a request. The client
    checks the token before opening a request and, for streamed uploads,
    before each chunk read. A cancelled request raises :class:`APIError`
    with ``category="transport"`` and ``code="cancelled"``.
    """

    def __init__(self) -> None:
        self._event = threading.Event()

    def cancel(self) -> None:
        self._event.set()

    @property
    def is_cancelled(self) -> bool:
        return self._event.is_set()

    def wait(self, timeout: Optional[float] = None) -> bool:
        return self._event.wait(timeout)


class _Cancelled(Exception):
    pass


def _cancelled(cancel: Optional[Cancel]) -> bool:
    if cancel is None:
        return False
    if isinstance(cancel, CancelToken):
        return cancel.is_cancelled
    if isinstance(cancel, threading.Event):
        return cancel.is_set()
    raise TypeError("cancel must be a CancelToken or threading.Event")


def _make_error(status: int, code: str, message: str, retryable: bool) -> APIError:
    return APIError(status, ErrorResponse(category="transport", code=code, message=message, retryable=retryable))


def _raise_cancelled() -> None:
    raise _make_error(0, "cancelled", "request cancelled", False)


def _transport_error(exc: BaseException) -> APIError:
    return _make_error(0, "transport_error", str(exc) or type(exc).__name__, True)


def _error_from_status(status: int, raw: bytes) -> APIError:
    try:
        payload = json.loads(raw)
    except (json.JSONDecodeError, UnicodeDecodeError):
        payload = None
    if isinstance(payload, dict):
        try:
            return APIError(status, ErrorResponse.from_json(payload))
        except ValueError:
            pass
    return _make_error(status, "http_error", raw.decode("utf-8", "replace"), False)


def _response_status(response: Any) -> Optional[int]:
    getcode = getattr(response, "getcode", None)
    if callable(getcode):
        try:
            return getcode()
        except Exception:
            return None
    for attr in ("status", "code"):
        value = getattr(response, attr, None)
        if isinstance(value, int) and not isinstance(value, bool):
            return value
    return None


class _ResponseAdapter:
    """Normalizes transport responses to read/close/context-manager shape."""

    def __init__(self, response: Any) -> None:
        self._response = response

    def read(self, size: int = -1) -> bytes:
        if size is None or size < 0:
            return self._response.read()
        return self._response.read(size)

    def close(self) -> None:
        self._response.close()

    def __enter__(self) -> "_ResponseAdapter":
        return self

    def __exit__(self, exc_type: Optional[type], exc: Optional[BaseException], traceback: Optional[Any]) -> None:
        self.close()


class _StreamingReader:
    """Reads a file-like upload in bounded chunks, checking cancellation."""

    def __init__(self, stream: Any, cancel: Optional[Cancel]) -> None:
        self._stream = stream
        self._cancel = cancel

    def read(self, size: int = -1) -> bytes:
        if _cancelled(self._cancel):
            raise _Cancelled()
        if size is None or size < 0 or size > _CHUNK_SIZE:
            size = _CHUNK_SIZE
        return self._stream.read(size)

    def close(self) -> None:
        close = getattr(self._stream, "close", None)
        if callable(close):
            close()


def _default_transport(request: _URLRequest, timeout: Optional[float]) -> Any:
    return urlopen(request, timeout=timeout)


def open_request(
    transport: Transport,
    base_url: str,
    token: str,
    method: str,
    path: str,
    data: Optional[Any] = None,
    content_type: str = "",
    headers: Optional[Dict[str, str]] = None,
    *,
    timeout: Optional[float] = None,
    cancel: Optional[Cancel] = None,
) -> Any:
    if _cancelled(cancel):
        _raise_cancelled()
    request_headers = dict(headers or {})
    if content_type:
        request_headers["Content-Type"] = content_type
    if token:
        request_headers["Authorization"] = f"Bearer {token}"
    request = _URLRequest(base_url + path, data=data, headers=request_headers, method=method)
    try:
        response = transport(request, timeout)
    except _Cancelled:
        _raise_cancelled()
    except HTTPError as exc:
        try:
            raw = exc.read()
        except OSError as read_error:
            raise _transport_error(read_error) from read_error
        finally:
            try:
                exc.close()
            except Exception:
                pass
        raise _error_from_status(exc.code, raw) from exc
    except (URLError, OSError, http.client.HTTPException) as exc:
        raise _transport_error(exc) from exc
    status = _response_status(response)
    if status is not None and status >= 400:
        try:
            raw = response.read()
        except OSError as read_error:
            raise _transport_error(read_error) from read_error
        finally:
            try:
                response.close()
            except Exception:
                pass
        raise _error_from_status(status, raw)
    return _ResponseAdapter(response)
