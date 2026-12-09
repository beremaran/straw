import unittest

from straw import (
    BodyMode,
    Client,
    ErrorResponse,
    Receipt,
    ReceiptDirection,
    ReceiptState,
    Request,
    RequestBody,
    Response,
    ResponseBody,
    RoutingHints,
)


class ClientSerializationTests(unittest.TestCase):
    def test_request_routing_hints(self):
        request = Request(
            method="GET",
            url="https://example.com",
            routing=RoutingHints(
                tags=["premium"],
                country="AU",
                region="ap-southeast-2",
                ip_type="residential",
                sticky_session_id="cart-123",
            ),
        )
        self.assertEqual(
            request.to_json()["routing"],
            {
                "tags": ["premium"],
                "country": "AU",
                "region": "ap-southeast-2",
                "ip_type": "residential",
                "sticky_session_id": "cart-123",
            },
        )

    def test_request_routing_omits_empty_members_but_preserves_object(self):
        request = Request(method="GET", url="https://example.com", routing=RoutingHints(country="AU"))
        self.assertEqual(request.to_json()["routing"], {"country": "AU"})
        self.assertEqual(
            Request(method="GET", url="https://example.com", routing=RoutingHints()).to_json()["routing"],
            {},
        )

    def test_request_replayable_is_omitted_by_default(self):
        self.assertNotIn("replayable", Request(method="POST", url="https://example.com").to_json())
        self.assertNotIn("replayable", Request(method="DELETE", url="https://example.com").to_json())

    def test_safe_method_serialization_applies_replayable_default(self):
        for method in ("GET", "HEAD", "OPTIONS"):
            self.assertIs(Request(method=method, url="https://example.com").to_json()["replayable"], True)

    def test_request_replayable_explicit_false_is_preserved(self):
        request = Request(method="GET", url="https://example.com", replayable=False)
        self.assertIs(request.to_json()["replayable"], False)

    def test_routing_values_are_serialized_for_control_validation(self):
        self.assertEqual(RoutingHints(tags="premium", region=123).to_json(), {"region": 123})
        self.assertEqual(RoutingHints(tags=None).to_json(), {})
        with self.assertRaises(TypeError):
            Request(method="GET", url="https://example.com", replayable=0)

    def test_receipt_request_and_response_types(self):
        request = Request(
            method="POST",
            url="https://example.com",
            body=RequestBody(mode="receipt", receipt_id="rcpt_1"),
            response_body_mode="receipt",
        )
        self.assertEqual(request.to_json()["body"], {"mode": "receipt", "receipt_id": "rcpt_1"})
        self.assertEqual(request.to_json()["response_body_mode"], "receipt")
        self.assertIs(request.body.mode, BodyMode.RECEIPT)
        self.assertIs(request.response_body_mode, BodyMode.RECEIPT)
        body = ResponseBody.from_json(
            {"mode": "receipt", "receipt_id": "rcpt_2", "size_bytes": 42, "sha256_hex": "sum", "truncated": False}
        )
        self.assertIs(body.mode, BodyMode.RECEIPT)
        self.assertEqual(body.receipt_id, "rcpt_2")
        self.assertEqual(body.size_bytes, 42)

    def test_receipt_enums_parse_from_json(self):
        receipt = Receipt.from_json(
            {
                "receipt_id": "rcpt_1",
                "direction": "request",
                "state": "verified",
                "size_bytes": 4,
                "sha256_hex": "sum",
                "status_url": "/api/v1/receipts/rcpt_1",
            }
        )
        self.assertIs(receipt.direction, ReceiptDirection.REQUEST)
        self.assertIs(receipt.state, ReceiptState.VERIFIED)

    def test_create_receipt_rejects_unknown_direction_before_request(self):
        client = Client("http://127.0.0.1:1")
        with self.assertRaises(ValueError):
            client.create_receipt("stream", 4, "sum")

    def test_unknown_modes_and_receipt_values_are_rejected(self):
        with self.assertRaises(ValueError):
            RequestBody(mode="archive")
        with self.assertRaises(ValueError):
            ResponseBody.from_json({"mode": "archive"})
        with self.assertRaises(ValueError):
            Receipt.from_json({"direction": "stream", "state": "verified"})

    def test_request_serialization_revalidates_mutated_modes(self):
        body = RequestBody()
        body.mode = "archive"
        with self.assertRaises(ValueError):
            body.to_json()

        request = Request(method="GET", url="https://example.com")
        request.response_body_mode = "archive"
        with self.assertRaises(ValueError):
            request.to_json()

    def test_response_parsers_reject_wrong_field_types(self):
        with self.assertRaisesRegex(ValueError, "response.body.truncated must be bool"):
            ResponseBody.from_json({"mode": "inline_base64", "truncated": 0})
        with self.assertRaisesRegex(ValueError, "response.timing.routing_ms must be int"):
            Response.from_json(
                {
                    "request_id": "req_1",
                    "status": 200,
                    "body": {"mode": "inline_base64", "truncated": False},
                    "timing": {"routing_ms": True, "assignment_ms": 0, "egress_ms": 0, "total_ms": 0},
                }
            )
        with self.assertRaisesRegex(ValueError, "receipt.size_bytes must be int"):
            Receipt.from_json(
                {
                    "receipt_id": "rcpt_1",
                    "direction": "request",
                    "state": "uploading",
                    "size_bytes": True,
                    "sha256_hex": "sum",
                    "status_url": "/api/v1/receipts/rcpt_1",
                }
            )
        with self.assertRaisesRegex(ValueError, "error.retryable is required"):
            ErrorResponse.from_json({"category": "client", "code": "invalid_request", "message": "bad request"})
        with self.assertRaisesRegex(ValueError, "error.details must map strings to strings"):
            ErrorResponse.from_json(
                {
                    "category": "client",
                    "code": "invalid_request",
                    "message": "bad request",
                    "retryable": False,
                    "request_id": "req_1",
                    "details": {"reason": 1},
                }
            )


if __name__ == "__main__":
    unittest.main()
