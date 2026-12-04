"""Unit tests for check-glossary-vocab.py's avoid-term extraction and identifier-form scan."""

import importlib.util
import unittest
from pathlib import Path

SPEC = importlib.util.spec_from_file_location(
    "check_glossary_vocab", Path(__file__).with_name("check-glossary-vocab.py")
)
CHECK = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(CHECK)


class ParseAvoidTermsTest(unittest.TestCase):
    def test_multiword_terms_only_with_annotations_stripped(self):
        glossary = (
            "**Snapshot**:\n_Avoid_: config, runtime snapshot\n\n"
            "**Runtime config**:\n_Avoid_: runtime snapshot (that is the **snapshot**), policy\n\n"
            "**Sticky session**:\n_Avoid_: session bare — that word belongs to **registration session**\n\n"
            "**Destination rule**:\n_Avoid_: deny rule, block rule\n"
        )
        self.assertEqual(
            CHECK.parse_avoid_terms(glossary),
            ["block rule", "deny rule", "runtime snapshot", "session bare"],
        )


class CheckedFormsTest(unittest.TestCase):
    def test_allowlisted_forms_are_excluded(self):
        glossary = "_Avoid_: deny rule, ingress mode, sticky session, runtime snapshot, routing rule\n"
        self.assertEqual(
            CHECK.checked_forms(glossary),
            {"deny rule": "denyrule"},
        )


class ScanTextTest(unittest.TestCase):
    def test_identifier_forms_match_case_insensitively(self):
        text = (
            "type DenyRule struct{}\n"  # exported form
            'var denyRuleTypeHost = "host"\n'  # unexported compound
            "x := compiledDenyRule{}\n"  # embedded form
        )
        hits = [lineno for lineno, _ in CHECK.scan_text(text, {"deny rule": "denyrule"})]
        self.assertEqual(hits, [1, 2, 3])

    def test_spaced_prose_does_not_match(self):
        text = "// a deny rule blocks traffic\n"
        self.assertEqual(list(CHECK.scan_text(text, {"deny rule": "denyrule"})), [])


class ConsistencyTest(unittest.TestCase):
    def test_current_tree_is_consistent(self):
        CHECK.main()


if __name__ == "__main__":
    unittest.main()
