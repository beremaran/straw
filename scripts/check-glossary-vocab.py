#!/usr/bin/env python3
"""Fail when GLOSSARY.md's avoid-list vocabulary appears in Go identifier form under server/ or sdks/go.

Only multi-word avoid terms are checked: a term like "deny rule" maps to the
unambiguous identifier form DenyRule/denyRule*, while single-word avoids (config,
policy, target) have legitimate identifier forms throughout the codebase. The
concatenated lowercase form is matched case-insensitively as an identifier
substring, so spaced prose ("deny rule") never matches.
"""

import re
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
GLOSSARY = ROOT / "GLOSSARY.md"
SCAN_ROOTS = [ROOT / "server", ROOT / "sdks" / "go"]

# Multi-word avoid terms whose identifier form is legitimate: the term is avoided
# only as a name for one concept, but it is itself canonical vocabulary elsewhere.
CANONICAL_ELSEWHERE = {
    "ingressmode": "canonical **Ingress mode** term; avoided only as a name for request mode",
    "stickysession": "canonical **Sticky session** term; avoided only as a name for registration session",
}

# Known vocabulary debt: checked terms kept green until the rename lands.
DEBT = {
    # The worker-lifecycle (runtime config) distribution is named "runtime snapshot" in Go
    # identifiers while the proto message is already RuntimeConfigSnapshot; wire subject
    # strings stay untouched. See #286.
    "runtimesnapshot": "known debt, tracked in #286",
    # The glossary both uses "routing rules" as the canonical collection name (Snapshot entry)
    # and avoids "routing rule" under Route; RoutingRule/RoutingRules sites are pending that
    # decision. See #287.
    "routingrule": "known debt, tracked in #287",
}


def parse_avoid_terms(glossary_text):
    """Return the multi-word avoid terms from every _Avoid_ line, deduped and sorted."""
    terms = set()
    for line in glossary_text.splitlines():
        match = re.match(r"_Avoid_:\s*(.+)$", line.strip())
        if not match:
            continue

        for part in match.group(1).split(","):
            # Strip parenthetical annotations and em-dash asides, then keep multi-word terms only.
            term = re.split(r" — ", part, maxsplit=1)[0]
            term = re.sub(r"\([^)]*\)", "", term).strip()
            if len(term.split()) >= 2:
                terms.add(term.lower())

    return sorted(terms)


def checked_forms(glossary_text):
    """Map each avoid term worth scanning to its concatenated lowercase identifier form."""
    forms = {}
    for term in parse_avoid_terms(glossary_text):
        form = term.replace(" ", "")
        if form not in CANONICAL_ELSEWHERE and form not in DEBT:
            forms[term] = form

    return forms


def scan_text(text, forms):
    """Yield (line number, line) for every line containing a checked identifier form."""
    for lineno, line in enumerate(text.splitlines(), start=1):
        lowered = line.lower()
        if any(form in lowered for form in forms.values()):
            yield lineno, line


def go_files():
    for root in SCAN_ROOTS:
        for path in sorted(root.rglob("*.go")):
            if not path.name.endswith(".pb.go"):
                yield path


def main():
    forms = checked_forms(GLOSSARY.read_text())

    findings = []
    for path in go_files():
        text = path.read_text()
        for lineno, line in scan_text(text, forms):
            findings.append(f"{path.relative_to(ROOT)}:{lineno}: {line.strip()}")

    if findings:
        raise SystemExit(
            "glossary avoid-list vocabulary found in Go identifiers (see GLOSSARY.md):\n" + "\n".join(findings)
        )


if __name__ == "__main__":
    main()
