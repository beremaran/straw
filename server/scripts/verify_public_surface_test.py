"""Unit tests for verify-public-surface.py's bidirectional drift extraction."""

import importlib.util
import unittest
from pathlib import Path

SPEC = importlib.util.spec_from_file_location(
    "verify_public_surface", Path(__file__).with_name("verify-public-surface.py")
)
CHECK = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(CHECK)


class DocClaimTest(unittest.TestCase):
    def test_route_claim_normalizes_path_variables(self):
        self.assertEqual(CHECK.doc_route_claims("`GET /api/v1/receipts/{receipt_id}`"), {"GET /api/v1/receipts/{*}"})

    def test_route_claim_ignores_prose_and_bare_methods(self):
        docs = "Use GET /api/v1/requests in prose, `GET` alone, and `POST /api/v1/things`."
        self.assertEqual(CHECK.doc_route_claims(docs), {"POST /api/v1/things"})

    def test_flag_claims_come_from_spans_and_option_lists(self):
        docs = (
            "See `--base-url` below.\n\n```text\n--timeout-ms N   deadline\n```\n\n"
            "```sh\ncurl --proxy http://localhost:8080 \\\n  --proxy-header 'X: y' \\\n  https://example.com\n```"
        )
        self.assertEqual(CHECK.doc_flag_claims(docs), {"base-url", "timeout-ms", "proxy-header"})

    def test_flag_span_must_be_exactly_a_flag(self):
        self.assertEqual(CHECK.doc_flag_claims("Use `-config <path>` and `--response-body-mode receipt`."), set())

    def test_metric_claim_requires_full_token(self):
        docs = "`straw_ghosts_total`, the `straw_egress_` prefix, and straw_unbackticked."
        self.assertEqual(CHECK.doc_metric_claims(docs), {"straw_ghosts_total"})

    def test_error_code_claims_come_from_code_columns_only(self):
        code_table = "| Stable code | Meaning |\n| --- | --- |\n| `ghost_code` | gone |\n"
        status_table = (
            "| HTTP status | Error or result | Meaning |\n| --- | --- | --- |\n"
            "| `401` | `ghost_admin_code` | needs a token |\n"
        )
        detail_table = (
            "| Error | Detail | Values |\n| --- | --- | --- |\n| `real_code` | `detail_key` | `value_token` |\n"
        )
        prose = "Returns `ghost_code` when the ghost is gone.\n"
        self.assertEqual(
            CHECK.doc_error_code_claims(code_table + status_table + detail_table + prose),
            {"ghost_code", "ghost_admin_code", "real_code"},
        )
        self.assertEqual(CHECK.doc_error_code_claims(prose), set())


class ReverseProblemTest(unittest.TestCase):
    def known(self, **overrides):
        values = {
            "route": {"GET /api/v1/things"},
            "metric": {"straw_things_total"},
            "flag": {"url"},
            "error code": {"thing_failed"},
        }
        values.update(overrides)
        return values

    def test_stale_claims_are_reported_per_kind(self):
        docs = (
            "`DELETE /api/v1/ghosts`, `--stale-flag`, and `straw_ghosts_total`.\n\n"
            "| Code | Meaning |\n| --- | --- |\n| `ghost_code` | gone |\n"
        )
        self.assertEqual(
            CHECK.reverse_problems(docs, self.known(), {"GET /api/v1/things"}),
            ["error code ghost_code", "flag stale-flag", "metric straw_ghosts_total", "route DELETE /api/v1/ghosts"],
        )

    def test_matching_claims_pass(self):
        docs = "`GET /api/v1/things`, `--url`, `straw_things_total`.\n\n| Code | Meaning |\n| --- | --- |\n| `thing_failed` | gone |\n"
        self.assertEqual(CHECK.reverse_problems(docs, self.known(), {"GET /api/v1/things"}), [])

    def test_allowlisted_flags_pass(self):
        docs = "`--help`, `-h`, and `-v`."
        self.assertEqual(CHECK.reverse_problems(docs, self.known(), set()), [])


class ForwardProblemTest(unittest.TestCase):
    def test_missing_doc_value_is_reported(self):
        self.assertEqual(CHECK.forward_problems("docs mention url only", {"flag": {"url", "stale"}}), ["flag stale"])

    def test_all_documented_values_pass(self):
        self.assertEqual(CHECK.forward_problems("docs mention url", {"flag": {"url"}, "metric": set()}), [])


class AgentDocsScopeTest(unittest.TestCase):
    def test_agent_docs_are_out_of_scope(self):
        import tempfile

        original = CHECK.DOCS_ROOT
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            (root / "agents").mkdir()
            (root / "operators").mkdir()
            (root / "agents" / "tracker.md").write_text("Use `--add` and `GET /api/v1/external/x`.\n")
            (root / "operators" / "ops.md").write_text("Operate the stack day to day.\n")

            CHECK.DOCS_ROOT = root
            try:
                self.assertEqual([path.name for path in sorted(CHECK.doc_paths())], ["ops.md"])
                # The agent doc's external-tool claims must not reach the claim parsers.
                self.assertEqual(CHECK.reverse_problems(CHECK.read_docs(), {}, set()), [])
            finally:
                CHECK.DOCS_ROOT = original


class ConsistencyTest(unittest.TestCase):
    def test_current_tree_is_consistent(self):
        CHECK.main()


if __name__ == "__main__":
    unittest.main()
