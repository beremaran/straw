import json
from pathlib import Path
import unittest

from straw_protos.straw.v1 import straw_pb2 as pb


REPO_ROOT = Path(__file__).parents[3]
FIXTURES = REPO_ROOT / "proto" / "conformance" / "fixtures" / "v1"


class ConformanceFixtureTests(unittest.TestCase):
    def load(self, name):
        if not FIXTURES.is_dir() and not (REPO_ROOT / "go.work").is_file():
            self.skipTest("canonical conformance fixtures are available only in the monorepo checkout")
        return json.loads((FIXTURES / name).read_text())

    def test_envelope_unknown_field_and_enum(self):
        fixture = self.load("envelope.json")
        ack_code = pb.AssignAckCode.DESCRIPTOR.values_by_name[fixture["assign_ack"]].number
        env = pb.Envelope(
            request_id=fixture["request_id"],
            deployment_id=fixture["deployment_id"],
            protocol_major=fixture["protocol_major"],
            protocol_minor=fixture["protocol_minor"],
            attempt=fixture["attempt"],
            assign_ack=pb.AssignAck(code=ack_code),
        )
        self.assertEqual(env.SerializeToString(deterministic=True), bytes.fromhex(fixture["deterministic_wire_hex"]))
        decoded = pb.Envelope.FromString(bytes.fromhex(fixture["unknown_field_wire_hex"]))
        self.assertEqual(
            decoded.SerializeToString(deterministic=True), bytes.fromhex(fixture["unknown_field_wire_hex"])
        )
        unknown_ack = pb.AssignAck(code=fixture["unknown_enum_number"])
        self.assertEqual(unknown_ack.code, fixture["unknown_enum_number"])

    def test_attempt_is_owned_by_the_envelope(self):
        # Every envelope in both conformance fixtures is the first attempt.
        self.assertEqual(self.load("envelope.json")["attempt"], 1)
        self.assertEqual(self.load("streaming.json")["envelope_attempt"], 1)
        self.assertIn("attempt", pb.Envelope.DESCRIPTOR.fields_by_name)
        self.assertNotIn("attempt", pb.StreamFrame.DESCRIPTOR.fields_by_name)
        self.assertNotIn("attempt", pb.OutboundStartFrame.DESCRIPTOR.fields_by_name)

    def test_request_start_direct_and_upstream_proxy(self):
        fixture = self.load("streaming.json")["request_start"]

        direct = pb.RequestStart.FromString(bytes.fromhex(fixture["direct"]["wire_hex"]))
        self.assertFalse(direct.HasField("upstream_proxy"))
        self.assertEqual(direct.destination_policy.resolution_mode, pb.DESTINATION_RESOLUTION_MODE_DIRECT_LOCAL)

        proxied = pb.RequestStart.FromString(bytes.fromhex(fixture["upstream_proxy"]["wire_hex"]))
        self.assertEqual(
            proxied.SerializeToString(deterministic=True), bytes.fromhex(fixture["upstream_proxy"]["wire_hex"])
        )
        self.assertEqual(
            proxied.destination_policy.resolution_mode, pb.DESTINATION_RESOLUTION_MODE_UPSTREAM_PROXY_REMOTE
        )
        want = fixture["upstream_proxy"]["upstream_proxy_instruction"]
        inst = proxied.upstream_proxy
        self.assertEqual(inst.upstream_proxy_id, want["upstream_proxy_id"])
        self.assertEqual(inst.provider_session_id, want["provider_session_id"])
        self.assertEqual(inst.country, want["country"])
        self.assertEqual(inst.region, want["region"])
        self.assertEqual(inst.ip_type, want["ip_type"])

    def test_old_decoder_ignores_upstream_proxy_instruction(self):
        # Emulate the previous tagged decoder by stripping field 16 (tag
        # 0x82 0x01, the trailing field in the deterministic encoding) from
        # the wire form: every known field must be retained and the new
        # decoder must accept the old wire form.
        fixture = self.load("streaming.json")["request_start"]
        wire = bytes.fromhex(fixture["upstream_proxy"]["wire_hex"])
        idx = wire.rfind(b"\x82\x01")
        self.assertGreaterEqual(idx, 0)
        old_form = wire[:idx]

        decoded = pb.RequestStart.FromString(old_form)
        self.assertFalse(decoded.HasField("upstream_proxy"))
        self.assertEqual(decoded.url, "https://www.coles.com.au/api/products")
        self.assertEqual(
            decoded.destination_policy.resolution_mode, pb.DESTINATION_RESOLUTION_MODE_UPSTREAM_PROXY_REMOTE
        )


if __name__ == "__main__":
    unittest.main()
