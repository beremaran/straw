import json
from importlib.metadata import version
from importlib.util import find_spec
from pathlib import Path
import unittest

import straw
from straw_protos.straw.v1 import straw_pb2 as pb


class PythonRestSDKIntegrationTests(unittest.TestCase):
    def test_current_workspace_distributions_are_installed(self):
        sdk_version = version("straw-sdk")
        self.assertIn(sdk_version, {"0.2.1", "0.3.0"})
        self.assertEqual(version("straw-protos"), "0.4.0")
        self.assertTrue(hasattr(straw, "Client"))
        self.assertNotIn("egress", straw.__all__)
        if sdk_version == "0.3.0":
            self.assertIsNone(find_spec("straw.egress"))

    def test_python_binding_preserves_current_wire_contract(self):
        fixture_path = Path(__file__).parents[2] / "conformance" / "fixtures" / "v1" / "envelope.json"
        fixture = json.loads(fixture_path.read_text())
        envelope = pb.Envelope.FromString(bytes.fromhex(fixture["unknown_field_wire_hex"]))
        self.assertEqual(envelope.request_id, fixture["request_id"])
        self.assertEqual(envelope.deployment_id, fixture["deployment_id"])
        self.assertEqual(
            envelope.SerializeToString(deterministic=True), bytes.fromhex(fixture["unknown_field_wire_hex"])
        )


if __name__ == "__main__":
    unittest.main()
