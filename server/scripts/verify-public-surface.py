#!/usr/bin/env python3
"""Fail when source-declared public surfaces are absent from the docs, or when the docs claim public surfaces that no longer exist in source."""

import re
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
DOCS_ROOT = ROOT.parent / "docs"

# Kind order keeps failure output stable and matches the historical report order.
KIND_ORDER = ["JSON field", "route", "metric", "flag", "error code"]

# Flag tokens the docs legitimately reference that are not declared Straw flags:
# help and h are implicit standard-library flag package flags, no-verify is a git
# flag, proxy-header and data-binary are curl flags in examples, and v is a docker
# compose flag.
FLAG_ALLOWLIST = {"help", "h", "no-verify", "proxy-header", "data-binary", "v"}

TOKEN = r"[a-z][a-z0-9]*(?:_[a-z0-9]+)*"  # snake_case convention for metric and error-code names


def doc_paths():
    # docs/agents documents external tooling (the fj CLI, the Forgejo REST API) for agents,
    # not Straw's public surface; its backticked flags and routes must not be checked.
    return [path for path in DOCS_ROOT.rglob("*.md") if "agents" not in path.relative_to(DOCS_ROOT).parts]


def read_docs():
    return "\n".join(path.read_text() for path in doc_paths())


def read_sources():
    return {
        "config": (ROOT / "internal/config/config.go").read_text() + (ROOT / "internal/config/snapshot.go").read_text(),
        "route": "\n".join(path.read_text() for path in (ROOT / "internal/control").glob("*handler.go"))
        + (ROOT / "cmd/control/runtime.go").read_text(),
        "flag": (ROOT / "internal/cli/cli.go").read_text()
        + (ROOT / "cmd/control/main.go").read_text()
        + (ROOT / "cmd/egress/main.go").read_text(),
        "metric": (ROOT / "internal/control/metrics.go").read_text()
        + (ROOT / "internal/egress/metrics.go").read_text(),
        # Canonical error-code strings live in the errorcode package; handlers add a few
        # endpoint-specific codes as writeAPIError literals.
        "error code registry": "\n".join(
            path.read_text()
            for path in (ROOT / "internal/errorcode").glob("*.go")
            if not path.name.endswith("_test.go")
        ),
        "error code handlers": "\n".join(
            path.read_text() for path in (ROOT / "internal/control").glob("*.go") if not path.name.endswith("_test.go")
        ),
    }


def source_entries(sources):
    return [
        ("JSON field", sources["config"], r'json:"([^",]+)'),
        ("route", sources["route"], r'(?:GET|POST|PUT|DELETE) (/[^\s"`]+)'),
        ("metric", sources["metric"], r'(?:Name:\s*|name:\s*)"([a-z][a-z0-9_]+)"'),
        ("metric", sources["metric"], r'\{\s*"([a-z][a-z0-9_]+)"\s*,\s*"[A-Z]'),
        ("flag", sources["flag"], r'\.(?:String|Bool|Int|Int64|Uint|Uint64|Duration|Float64)\("([a-z0-9-]+)"'),
        ("flag", sources["flag"], r'\.Var\([^,]+,\s*"([a-z0-9-]+)"'),
        ("error code", sources["error code registry"], r'[A-Z][A-Za-z0-9]* = "([a-z][a-z0-9_]+)"'),
        ("error code", sources["error code handlers"], r'writeAPIError\(\s*w\s*,\s*[^,]+,\s*"([a-z][a-z0-9_]+)"'),
    ]


def source_values(sources):
    values = {}
    for kind, source, pattern in source_entries(sources):
        values.setdefault(kind, set()).update(
            value.rstrip(".,;:") for value in re.findall(pattern, source) if value.rstrip(".,;:")
        )
    return values


def forward_problems(docs, values):
    missing = []
    for kind in KIND_ORDER:
        for value in sorted(values.get(kind, set())):
            if value not in docs:
                missing.append(f"{kind} {value}")
    return missing


def normalize_path(path):
    # Path variables are placeholders; docs may name them differently ({id} vs {receipt_id}).
    return re.sub(r"\{[^{}]*\}", "{*}", path)


def source_route_pairs(route_source):
    return {
        f"{method} {normalize_path(path)}"
        for method, path in re.findall(r"(GET|POST|PUT|DELETE) (/[^\s`\" ]+)", route_source)
    }


def doc_route_claims(docs):
    # Backticked "METHOD /path" pairs are route claims; prose and bare methods are not.
    return {
        f"{m.group(1)} {normalize_path(m.group(2))}" for m in re.finditer(r"`(GET|POST|PUT|DELETE) (/[^`\s]+)`", docs)
    }


def doc_flag_claims(docs):
    claims = set()
    in_fence = False
    for line in docs.splitlines():
        if line.lstrip().startswith("```"):
            in_fence = not in_fence
            continue
        # A backticked span that is exactly a flag name, plus option-list lines that
        # start with a double-dash flag (the CLI options block).
        claims.update(m.group(1).lstrip("-") for m in re.finditer(r"`(--?[a-z][a-z0-9-]*)`", line))
        if in_fence:
            match = re.match(r"\s*(--[a-z][a-z0-9-]*)\b", line)
            if match:
                claims.add(match.group(1).lstrip("-"))
    return claims


def doc_metric_claims(docs):
    # A backticked span that is exactly a straw_-prefixed metric name; label expressions
    # such as `straw_x_total{code="y"}` and prefix mentions such as `straw_egress_` are not.
    return {m.group(1) for m in re.finditer(r"`(straw_[a-z0-9]+(?:_[a-z0-9]+)*)`", docs)}


def doc_error_code_claims(docs):
    # Error-code claims are the backticked snake_case tokens in the column of a table row
    # whose header cell names an error or code (e.g. "Stable code", "Error or result").
    # Prose mentions, detail keys, and details.fact values are separate surfaces with their
    # own source of truth, so they are not checked here.
    lines = docs.splitlines()

    def is_separator(line):
        return re.fullmatch(r"\|[\s:|-]+\|", line.strip()) is not None

    claims = set()
    i = 0
    while i < len(lines):
        line = lines[i]
        # A table starts at a pipe row followed by a separator row.
        if not (line.lstrip().startswith("|") and i + 1 < len(lines) and is_separator(lines[i + 1])):
            i += 1
            continue
        header = [cell.strip() for cell in line.strip().strip("|").split("|")]
        code_cols = [idx for idx, cell in enumerate(header) if re.search(r"\b(error|code)\b", cell, re.IGNORECASE)]
        i += 2
        while i < len(lines):
            row = lines[i]
            # A non-pipe row, or a new table header, ends this table.
            if not row.lstrip().startswith("|") or (i + 1 < len(lines) and is_separator(lines[i + 1])):
                break
            cells = [cell.strip() for cell in row.strip().strip("|").split("|")]
            for idx in code_cols:
                if idx < len(cells):
                    claims.update(m.group(1) for m in re.finditer(rf"`({TOKEN})`", cells[idx]))
            i += 1
    return claims


# JSON fields have no reverse direction: the docs enumerate two different JSON surfaces
# (request-schema fields and configuration keys, the latter also as dotted paths) against
# sources of truth outside internal/config, and their tables mix field names with enum
# values (`v1`, `memory`, `rest`) and object labels that are not json tags, so a strict
# token pattern would flag legitimate documentation.


def reverse_problems(docs, values, route_pairs):
    claims = {
        "route": doc_route_claims(docs),
        "metric": doc_metric_claims(docs),
        "flag": doc_flag_claims(docs),
        "error code": doc_error_code_claims(docs),
    }
    known = {
        "route": route_pairs,
        "metric": values.get("metric", set()),
        "flag": values.get("flag", set()) | FLAG_ALLOWLIST,
        "error code": values.get("error code", set()),
    }
    stale = []
    for kind in sorted(claims):
        for value in sorted(claims[kind] - known[kind]):
            stale.append(f"{kind} {value}")
    return stale


def main():
    sources = read_sources()
    docs = read_docs()
    values = source_values(sources)
    missing = forward_problems(docs, values)
    stale = reverse_problems(docs, values, source_route_pairs(sources["route"]))
    if missing or stale:
        messages = []
        if missing:
            messages.append("public source is absent from docs:\n" + "\n".join(missing))
        if stale:
            messages.append("docs claim a public surface that no longer exists in source:\n" + "\n".join(stale))
        raise SystemExit("\n\n".join(messages))


if __name__ == "__main__":
    main()
