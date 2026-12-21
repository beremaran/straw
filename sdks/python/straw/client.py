"""Standard-library Python client for Straw's REST request endpoint."""

from __future__ import annotations

import json
from typing import Any, Dict, Optional

from .download import ReceiptDownload
from .receipt_client import ReceiptMethods
from .responses import Response
from .transport import Cancel, Transport, _default_transport, open_request
from .types import Request

_REQUESTS_PATH = "/api/v1/requests"


class Client(ReceiptMethods):
    def __init__(
        self,
        base_url: str,
        token: str = "",
        timeout: Optional[float] = None,
        transport: Optional[Transport] = None,
    ):
        if transport is not None and not callable(transport):
            raise TypeError("transport must be callable")
        self._base_url = base_url.rstrip("/")
        self._token = token
        self._timeout = timeout
        self._transport = transport if transport is not None else _default_transport

    def do(self, request: Request, *, timeout: Optional[float] = None, cancel: Optional[Cancel] = None) -> Response:
        return Response.from_json(
            self._json_request(
                "POST",
                _REQUESTS_PATH,
                json.dumps(request.to_json()).encode("utf-8"),
                "application/json",
                timeout=timeout,
                cancel=cancel,
            )
        )

    def _request(
        self,
        method: str,
        path: str,
        data: Optional[Any] = None,
        content_type: str = "",
        headers: Optional[Dict[str, str]] = None,
        *,
        timeout: Optional[float] = None,
        cancel: Optional[Cancel] = None,
    ) -> bytes:
        with self._open(method, path, data, content_type, headers, timeout=timeout, cancel=cancel) as response:
            return response.read()

    def _open(
        self,
        method: str,
        path: str,
        data: Optional[Any] = None,
        content_type: str = "",
        headers: Optional[Dict[str, str]] = None,
        *,
        timeout: Optional[float] = None,
        cancel: Optional[Cancel] = None,
    ) -> Any:
        return open_request(
            self._transport,
            self._base_url,
            self._token,
            method,
            path,
            data,
            content_type,
            headers,
            timeout=timeout if timeout is not None else self._timeout,
            cancel=cancel,
        )

    def _json_request(
        self,
        method: str,
        path: str,
        data: Optional[Any] = None,
        content_type: str = "",
        headers: Optional[Dict[str, str]] = None,
        *,
        timeout: Optional[float] = None,
        cancel: Optional[Cancel] = None,
    ) -> Dict[str, Any]:
        return json.loads(self._request(method, path, data, content_type, headers, timeout=timeout, cancel=cancel))


__all__ = ["Client", "ReceiptDownload"]
