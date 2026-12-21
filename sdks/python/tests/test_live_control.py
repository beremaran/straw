import base64
import hashlib
import json
import threading
import unittest

from straw import APIError, Client, Request, RequestBody, ReceiptState

from test_server import _Server


class LiveControlServerTests(unittest.TestCase):
    def test_request_and_receipt_round_trip_against_live_control(self):
        lock = threading.Lock()
        receipts = {}
        requests = []
        counter = {"receipt": 0, "request": 0}

        def error(request, status, code, message):
            payload = json.dumps(
                {
                    "category": "control",
                    "code": code,
                    "message": message,
                    "retryable": False,
                    "request_id": "",
                }
            ).encode()
            request.send_response(status)
            request.send_header("Content-Type", "application/json")
            request.send_header("Content-Length", str(len(payload)))
            request.end_headers()
            request.wfile.write(payload)

        def send_json(request, status, payload):
            body = json.dumps(payload).encode()
            request.send_response(status)
            request.send_header("Content-Type", "application/json")
            request.send_header("Content-Length", str(len(body)))
            request.end_headers()
            request.wfile.write(body)

        def receipt_json(record):
            return {
                "receipt_id": record["id"],
                "direction": record["direction"],
                "state": record["state"],
                "size_bytes": record["size_bytes"],
                "sha256_hex": record["sha256_hex"],
                "status_url": f"/api/v1/receipts/{record['id']}",
                "part_upload_template": f"/api/v1/receipts/{record['id']}/parts/{{part}}",
                "complete_url": f"/api/v1/receipts/{record['id']}/complete",
                "download_url": f"/api/v1/receipts/{record['id']}/content",
            }

        def handler(request):
            if request.headers.get("Authorization") != "Bearer live-token":
                error(request, 401, "auth_failure", "missing or invalid token")
                return
            length = int(request.headers.get("Content-Length", 0))
            raw = request.rfile.read(length) if length else b""
            parts = request.path.split("/")
            if request.command == "POST" and request.path == "/api/v1/requests":
                payload = json.loads(raw)
                with lock:
                    counter["request"] += 1
                    request_id = f"req_{counter['request']}"
                    requests.append(payload)
                    body = payload.get("body") or {}
                    if body.get("mode") == "receipt":
                        record = receipts.get(body.get("receipt_id", ""))
                        if record is None or record["state"] != "verified":
                            error(request, 422, "body_ref_unavailable", "receipt is not verified")
                            return
                        record["state"] = "consumed"
                send_json(
                    request,
                    200,
                    {
                        "request_id": request_id,
                        "status": 200,
                        "body": {
                            "mode": "inline_base64",
                            "data_base64": base64.b64encode(b"live-ok").decode(),
                            "truncated": False,
                        },
                        "timing": {"routing_ms": 1, "assignment_ms": 2, "egress_ms": 3, "total_ms": 6},
                    },
                )
                return
            if request.command == "POST" and request.path == "/api/v1/receipts":
                payload = json.loads(raw)
                with lock:
                    counter["receipt"] += 1
                    record = {
                        "id": f"rcpt_{counter['receipt']}",
                        "direction": payload["direction"],
                        "state": "uploading",
                        "size_bytes": payload["size_bytes"],
                        "sha256_hex": payload["sha256_hex"],
                        "parts": {},
                    }
                    receipts[record["id"]] = record
                send_json(request, 201, receipt_json(record))
                return
            if request.command == "PUT" and len(parts) == 7 and parts[3] == "receipts" and parts[5] == "parts":
                record = receipts.get(parts[4])
                if record is None or record["state"] != "uploading":
                    error(request, 409, "receipt_error", "receipt is not uploading")
                    return
                record["parts"][int(parts[6])] = raw
                send_json(request, 200, receipt_json(record))
                return
            if request.command == "POST" and len(parts) == 6 and parts[3] == "receipts" and parts[5] == "complete":
                record = receipts.get(parts[4])
                if record is None or record["state"] != "uploading":
                    error(request, 409, "receipt_error", "receipt is not uploading")
                    return
                assembled = b"".join(record["parts"][key] for key in sorted(record["parts"]))
                if (
                    len(assembled) != record["size_bytes"]
                    or hashlib.sha256(assembled).hexdigest() != record["sha256_hex"]
                ):
                    error(request, 422, "receipt_error", "receipt body does not match declared size or hash")
                    return
                record["state"] = "verified"
                record["body"] = assembled
                send_json(request, 200, receipt_json(record))
                return
            if request.command == "GET" and len(parts) == 5 and parts[3] == "receipts":
                record = receipts.get(parts[4])
                if record is None:
                    error(request, 404, "receipt_error", "receipt not found")
                    return
                send_json(request, 200, receipt_json(record))
                return
            if request.command == "GET" and len(parts) == 6 and parts[3] == "receipts" and parts[5] == "content":
                record = receipts.get(parts[4])
                if record is None or record["state"] not in ("verified", "consumed"):
                    error(request, 409, "receipt_error", "receipt body is not available")
                    return
                body = record["body"]
                request.send_response(200)
                request.send_header("Content-Type", "application/octet-stream")
                request.send_header("Content-Length", str(len(body)))
                request.end_headers()
                request.wfile.write(body)
                return
            error(request, 404, "not_found", "unknown route")

        server = _Server(handler)
        self.addCleanup(server.close)
        client = Client(server.url, "live-token")

        response = client.do(Request(method="GET", url="https://example.com"))
        self.assertEqual(response.status, 200)
        self.assertEqual(base64.b64decode(response.body.data_base64), b"live-ok")

        body = b"receipt-body-bytes"
        digest = hashlib.sha256(body).hexdigest()
        created = client.create_receipt("request", len(body), digest, "live-upload-1")
        self.assertEqual(created.state, ReceiptState.UPLOADING)
        client.upload_receipt_part(created.receipt_id, 1, body, digest)
        completed = client.complete_receipt(created.receipt_id)
        self.assertEqual(completed.state, ReceiptState.VERIFIED)
        with client.download_receipt(created.receipt_id) as download:
            self.assertEqual(download.read(), body)

        consumed_response = client.do(
            Request(
                method="POST",
                url="https://example.com/submit",
                body=RequestBody(mode="receipt", receipt_id=created.receipt_id),
            )
        )
        self.assertEqual(consumed_response.status, 200)
        self.assertEqual(client.get_receipt(created.receipt_id).state, ReceiptState.CONSUMED)
        self.assertEqual(len(requests), 2)
        self.assertEqual(requests[1]["body"]["mode"], "receipt")

    def test_live_control_rejects_wrong_token(self):
        def handler(request):
            payload = (
                b'{"category":"control","code":"auth_failure","message":"bad token","retryable":false,"request_id":""}'
            )
            request.send_response(401)
            request.send_header("Content-Length", str(len(payload)))
            request.end_headers()
            request.wfile.write(payload)

        server = _Server(handler)
        self.addCleanup(server.close)
        with self.assertRaises(APIError) as raised:
            Client(server.url, "wrong").do(Request(method="GET", url="https://example.com"))
        self.assertEqual(raised.exception.http_status, 401)


if __name__ == "__main__":
    unittest.main()
