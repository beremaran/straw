#!/usr/bin/env python3
import os
import subprocess
import sys

from gate_exemptions import is_comment_exempt
from no_comment_checks import (
    check_go,
    check_makefile,
    check_proto,
    check_python,
    check_quoted_format,
    check_shell,
)

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))


def classify(path):
    base = os.path.basename(path)
    if path.endswith(".go"):
        return "go"
    if path.endswith(".py"):
        return "python"
    if path.endswith(".sh"):
        return "shell"
    if path.endswith(".proto"):
        return "proto"
    if base == "Makefile" or base.endswith(".mk"):
        return "makefile"
    if path.endswith(".yml") or path.endswith(".yaml"):
        return "yaml"
    if path.endswith(".toml"):
        return "toml"
    return None


def main():
    listed = subprocess.run(
        ["git", "ls-files", "-z"],
        cwd=ROOT,
        capture_output=True,
        check=True,
    ).stdout
    groups = {}
    for raw in listed.split(b"\0"):
        if not raw:
            continue
        path = os.fsdecode(raw)
        if not os.path.exists(os.path.join(ROOT, path)):
            continue
        if is_comment_exempt(path):
            continue
        kind = classify(path)
        if kind is None:
            continue
        groups.setdefault(kind, []).append(path)

    violations = []
    for kind, paths in groups.items():
        if kind == "go":
            violations.extend(check_go(paths))
        elif kind == "python":
            violations.extend(v for path in paths for v in check_python(path))
        elif kind == "shell":
            violations.extend(v for path in paths for v in check_shell(path))
        elif kind == "proto":
            violations.extend(v for path in paths for v in check_proto(path))
        elif kind == "makefile":
            violations.extend(v for path in paths for v in check_makefile(path))
        elif kind in ("yaml", "toml"):
            violations.extend(v for path in paths for v in check_quoted_format(path))

    for violation in violations:
        print(violation)
    if violations:
        print(
            f"no-comments: {len(violations)} comment(s) found; comments are not allowed in this repository",
            file=sys.stderr,
        )
        return 1
    print("no-comments: clean")
    return 0


if __name__ == "__main__":
    sys.exit(main())
