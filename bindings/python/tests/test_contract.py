"""Pins the generated Python bindings against the straw.v1 contract.

Reservation expectations are declared as data and compared with the
reservations carried by the generated file descriptors. The proto sources
are not parsed here: keeping the generated bindings fresh is the job of
``make check-generated``, and comparing the proto sources with the
generated descriptors is the job of the Go reservation check.
"""

import unittest

from google.protobuf import descriptor_pb2

from straw_protos.straw.v1 import control_pb2, enums_pb2, straw_pb2

EXPECTED_RESERVATIONS = {
    "AssignAck": {"numbers": {2}, "names": {"error"}},
    "AssignAckCode": {"numbers": {5}, "names": {"ASSIGN_ACK_REJECTED_AUTH_SCOPE"}},
    "AssignRequest": {
        "numbers": {2, 4, 5, 6, 7, 8, 9, 10, 13, 14},
        "names": {
            "attempt",
            "deadline_unix_ms",
            "max_inflight_download_bytes",
            "max_inflight_upload_bytes",
            "policy_version",
            "replayable",
            "selected_executor_id",
            "selected_pool_id",
            "selected_route_id",
            "stable_egress_identity",
        },
    },
    "BodyRefFrame": {"numbers": {2}, "names": {"direct_stream"}},
    "DestinationPolicy": {
        "numbers": {10, 11, 12},
        "names": {"policy_version", "redirect_policy", "sni_host_mismatch_policy"},
    },
    "DestinationResolutionMode": {"numbers": set(), "names": {"DESTINATION_RESOLUTION_PROVIDER_ADAPTER"}},
    "EndFrame": {"numbers": {1}, "names": {"success"}},
    "Envelope": {"numbers": {8, 27}, "names": {"log_event", "trace_context"}},
    "ErrorCode": {
        "numbers": {2, 3, 4, 5},
        "names": {
            "ERROR_CODE_INSUFFICIENT_PERMISSIONS",
            "ERROR_CODE_QUOTA_EXHAUSTED",
            "ERROR_CODE_RATE_LIMIT_EXCEEDED",
            "ERROR_CODE_TENANT_NOT_FOUND",
        },
    },
    "ErrorFrame": {"numbers": {2, 4, 5}, "names": {"category", "retry_after_ms", "retryable"}},
    "HeartbeatAck": {"numbers": {1, 2}, "names": {"error", "ok"}},
    "HeartbeatRequest": {"numbers": {4, 8, 10}, "names": {"queue_depth", "reason", "worker_timestamp_ms"}},
    "OutboundStartFrame": {"numbers": {4, 5}, "names": {"attempt", "worker_timestamp_ms"}},
    "RegisterAck": {"numbers": {1, 2, 3}, "names": {"error", "ok", "session_id"}},
    "RegisterRequest": {
        "numbers": {3, 4, 5, 6, 7, 14, 17, 18},
        "names": {
            "credential_id",
            "issued_at_unix_ms",
            "nonce",
            "protocol_major",
            "protocol_minor",
            "signed_token",
            "software_version",
            "stable_egress_identity",
        },
    },
    "RequestStart": {
        "numbers": {1, 5, 6, 8, 10, 13, 15},
        "names": {
            "deadline_unix_ms",
            "mode",
            "payload_capture_decision",
            "policy_version",
            "redirect_policy",
            "routing_metadata",
            "selected_route_id",
        },
    },
    "RuntimeConfigAck": {"numbers": {3}, "names": {"status"}},
    "StreamFrame": {"numbers": {2}, "names": {"attempt"}},
    "WorkerHealth": {"numbers": {2, 3}, "names": {"WORKER_HEALTH_DEGRADED", "WORKER_HEALTH_UNHEALTHY"}},
}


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
    def test_reservations_match_generated_descriptors(self):
        got = descriptor_reservations()
        self.assertEqual(
            set(got),
            set(EXPECTED_RESERVATIONS),
            "reservation scopes in the generated descriptors differ from the pinned set",
        )
        for path in sorted(EXPECTED_RESERVATIONS):
            self.assertEqual(
                got[path]["numbers"],
                EXPECTED_RESERVATIONS[path]["numbers"],
                f"{path}: reserved numbers differ from the pinned set",
            )
            self.assertEqual(
                got[path]["names"],
                EXPECTED_RESERVATIONS[path]["names"],
                f"{path}: reserved names differ from the pinned set",
            )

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
