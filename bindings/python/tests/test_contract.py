"""Pins the reserved numbers and names in the straw.v1 proto files against the generated Python bindings.

The expectations are parsed out of the proto sources, so adding or removing a ``reserved`` statement is
covered without updating this module. The comparison is bidirectional: every reservation declared in the
proto sources must appear in the generated descriptors, and every reservation carried by the generated
descriptors must be declared in the proto sources.
"""

import unittest
from pathlib import Path

from google.protobuf import descriptor_pb2

from straw_protos.straw.v1 import control_pb2, enums_pb2, straw_pb2

from contract_proto_parser import parse_proto_reservations

REPO_ROOT = Path(__file__).parents[3]
PROTO_DIR = REPO_ROOT / "proto" / "straw" / "v1"
GO_WORK = REPO_ROOT / "go.work"


def proto_sources():
    return sorted(path.read_text() for path in PROTO_DIR.glob("*.proto"))


def descriptor_reservations():
    """Extract every reserved number and name from the generated file descriptors."""
    got = {}

    def add(path, numbers, names):
        if numbers or names:
            got[path] = {"numbers": set(numbers), "names": set(names)}

    def walk_messages(prefix, messages):
        for m in messages:
            path = prefix + m.name
            numbers = set()
            for r in m.reserved_range:
                numbers.update(range(r.start, r.end))
            add(path, numbers, set(m.reserved_name))
            walk_messages(path + ".", m.nested_type)

    def walk_file(fdp):
        for e in fdp.enum_type:
            numbers = set()
            for r in e.reserved_range:
                numbers.update(range(r.start, r.end + 1))
            add(e.name, numbers, set(e.reserved_name))
        walk_messages("", fdp.message_type)

    for module in (control_pb2, enums_pb2, straw_pb2):
        fdp = descriptor_pb2.FileDescriptorProto()
        module.DESCRIPTOR.CopyToProto(fdp)
        walk_file(fdp)

    return got


class ReservationContractTests(unittest.TestCase):
    def test_every_reservation_matches_generated_descriptor(self):
        if not PROTO_DIR.is_dir():
            if not GO_WORK.is_file():
                self.skipTest("canonical proto sources are available only in the monorepo checkout")
            self.fail("the proto directory is missing from the monorepo checkout")

        wanted = {}
        for source in proto_sources():
            for path, entry in parse_proto_reservations(source).items():
                merged = wanted.setdefault(path, {"numbers": set(), "names": set()})
                merged["numbers"].update(entry["numbers"])
                merged["names"].update(entry["names"])
        got = descriptor_reservations()
        self.assertTrue(wanted, "parsed no reserved statements from the proto sources")

        for path in sorted(wanted):
            want_set = wanted[path]
            got_set = got.get(path)
            if got_set is None:
                self.fail(
                    f"{path} declares reservations in the proto sources that the generated descriptor does not carry"
                )
                continue
            self.assertEqual(
                want_set["numbers"],
                got_set["numbers"],
                f"{path}: reserved numbers differ between the proto sources and the generated descriptor",
            )
            self.assertEqual(
                want_set["names"],
                got_set["names"],
                f"{path}: reserved names differ between the proto sources and the generated descriptor",
            )

        for path in sorted(set(got) - set(wanted)):
            self.fail(f"{path} carries reservations in the generated descriptor that the proto sources do not declare")

    def test_consumed_field_numbers_are_pinned(self):
        assign_request = control_pb2.AssignRequest.DESCRIPTOR.fields_by_name
        for name, number in (("initial_upload_credit_bytes", 11), ("initial_download_credit_bytes", 12)):
            field = assign_request[name] if name in assign_request else None
            self.assertIsNotNone(field, f"AssignRequest is missing consumed credit field {name!r}")
            self.assertEqual(field.number, number)
            self.assertEqual(field.type, descriptor_pb2.FieldDescriptorProto.TYPE_UINT64)

        attempt = control_pb2.Envelope.DESCRIPTOR.fields_by_name["attempt"]
        self.assertEqual(attempt.number, 7)


if __name__ == "__main__":
    unittest.main()
