"""Shared local HTTP server harness for the SDK client tests."""

import threading
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer


class _Server:
    def __init__(self, handler):
        class _Handler(BaseHTTPRequestHandler):
            def _handle(self):
                handler(self)

            def log_message(self, *_args):
                pass

        for method in ("GET", "POST", "PUT"):
            setattr(_Handler, f"do_{method}", _Handler._handle)

        class _ThreadingHTTPServer(ThreadingHTTPServer):
            request_queue_size = 64

        self.httpd = _ThreadingHTTPServer(("127.0.0.1", 0), _Handler)
        self.thread = threading.Thread(target=self.httpd.serve_forever, daemon=True)
        self.thread.start()

    @property
    def url(self):
        return f"http://127.0.0.1:{self.httpd.server_port}"

    def close(self):
        self.httpd.shutdown()
        self.httpd.server_close()
        self.thread.join(timeout=5)
