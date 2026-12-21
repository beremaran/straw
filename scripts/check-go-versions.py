#!/usr/bin/env python3
import os
import re
import sys

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))


def pinned_version():
    with open(os.path.join(ROOT, ".tool-versions"), encoding="utf-8") as f:
        for line in f:
            parts = line.split()
            if len(parts) == 2 and parts[0] == "golang":
                return parts[1]
    return None


def find_version(path, pattern):
    with open(os.path.join(ROOT, path), encoding="utf-8") as f:
        for line in f:
            match = re.search(pattern, line)
            if match:
                return match.group(1)
    return None


def main():
    expected = pinned_version()
    if not expected:
        print(".tool-versions: no golang pin found", file=sys.stderr)
        return 1
    sources = [
        ("go.work", r"^go\s+(\S+)"),
        ("bindings/go/go.mod", r"^go\s+(\S+)"),
        ("sdks/go/go.mod", r"^go\s+(\S+)"),
        ("server/go.mod", r"^go\s+(\S+)"),
        ("server/deploy/docker/Dockerfile.control", r"golang:([^\s@]+)@"),
        ("server/deploy/docker/Dockerfile.egress", r"golang:([^\s@]+)@"),
    ]
    violations = []
    for path, pattern in sources:
        found = find_version(path, pattern)
        if found != expected:
            violations.append(f"{path}: Go version {found!r}, expected {expected!r} from .tool-versions")
    for violation in violations:
        print(violation)
    if violations:
        print(
            f"go-versions: {len(violations)} mismatch(es); bump .tool-versions, go.work, every go.mod, and both Dockerfiles together",
            file=sys.stderr,
        )
        return 1
    print(f"go-versions: clean ({expected} everywhere)")
    return 0


if __name__ == "__main__":
    sys.exit(main())
