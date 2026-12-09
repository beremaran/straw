#!/usr/bin/env python3
import os
import subprocess
import sys

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
BASELINE = os.path.join(ROOT, "scripts", "file-length-baseline.tsv")
MAX_LINES = 200
EXTENSIONS = (".go", ".py", ".sh", ".proto")
GEN_MARKERS = ("Code generated", "DO NOT EDIT", "@protoc_insertion_point")


def is_generated(path):
    if path.endswith("_pb2.py") or path.endswith("_pb2.pyi"):
        return True
    with open(os.path.join(ROOT, path), "rb") as f:
        head = f.read(2048).decode("utf-8", "replace").splitlines()[:10]
    for line in head:
        stripped = line.lstrip()
        if stripped.startswith(("//", "#", "/*", "*")) and any(marker in line for marker in GEN_MARKERS):
            return True
    return False


def count_lines(path):
    with open(os.path.join(ROOT, path), "rb") as f:
        data = f.read()
    if not data:
        return 0
    return data.count(b"\n") + (0 if data.endswith(b"\n") else 1)


def read_baseline():
    if not os.path.exists(BASELINE):
        return None
    recorded = {}
    with open(BASELINE, encoding="utf-8") as f:
        for line in f:
            line = line.rstrip("\n")
            if not line:
                continue
            path, _, count = line.rpartition("\t")
            recorded[path] = int(count)
    return recorded


def write_baseline(counts):
    with open(BASELINE, "w", encoding="utf-8") as f:
        for path in sorted(counts):
            f.write(f"{path}\t{counts[path]}\n")


def main():
    listed = subprocess.run(
        ["git", "ls-files", "-z", "--cached", "--others", "--exclude-standard"],
        cwd=ROOT,
        capture_output=True,
        check=True,
    ).stdout
    recorded = read_baseline()
    violations = []
    over_limit = {}
    seen = set()
    for raw in listed.split(b"\0"):
        if not raw:
            continue
        path = os.fsdecode(raw)
        if not os.path.exists(os.path.join(ROOT, path)):
            continue
        if not path.endswith(EXTENSIONS) or is_generated(path):
            continue
        seen.add(path)
        lines = count_lines(path)
        if lines <= MAX_LINES:
            continue
        over_limit[path] = lines
        if recorded is None:
            continue
        if path not in recorded:
            violations.append(f"{path}: {lines} lines; new file exceeds the {MAX_LINES}-line limit")
        elif lines > recorded[path]:
            violations.append(
                f"{path}: {lines} lines; baseline allows at most {recorded[path]} (grandfathered files may only shrink)"
            )

    if recorded is None:
        write_baseline(over_limit)
        print(
            f"file-length: no baseline found; wrote {BASELINE} with {len(over_limit)} entry/entries; commit it",
            file=sys.stderr,
        )
        return 1

    for path in sorted(recorded):
        if path not in seen:
            violations.append(f"{BASELINE}: stale entry {path} (file missing or renamed); remove it")

    for violation in violations:
        print(violation)
    if violations:
        print(f"file-length: {len(violations)} violation(s); max {MAX_LINES} lines per file", file=sys.stderr)
        return 1
    print(f"file-length: clean ({len(over_limit)} file(s) grandfathered)")
    return 0


if __name__ == "__main__":
    sys.exit(main())
