#!/usr/bin/env bash
# Report the Forgejo Actions runner state for this repository from the
# anonymous read API (no token needed). The instance does not expose a
# runners endpoint anonymously, so the state is inferred from the ten
# newest runs: a run in "running", "success", or "failure" whose updated
# timestamp is within the last 24 hours is evidence of an active runner.
# Stale runs (including ones left "running" by a dead runner) do not count.
# The API ignores its limit parameter, so the newest ten are taken client-side.
set -euo pipefail

BASE_URL="${FORGEJO_URL:-https://git.kwilabs.net}/api/v1"
REPO="${FORGEJO_REPO:-straw/straw-monorepo}"

curl -sf --max-time 15 "$BASE_URL/repos/$REPO/actions/runs?limit=10" | python3 -c '
import json, sys
from datetime import datetime, timedelta, timezone

runs = json.load(sys.stdin).get("workflow_runs", [])[:10]
if not runs:
    print("no workflow runs found")
    sys.exit(0)

for r in runs:
    rid = r["id"]
    status = r["status"]
    created = (r.get("created") or "")[:10]
    title = (r.get("title") or "")[:58]
    print(f"{rid:>7}  {status:<10} {created}  {title}")

now = datetime.now(timezone.utc)
fresh = timedelta(hours=24)
active = [
    r for r in runs
    if r["status"] in {"running", "success", "failure"}
    and r.get("updated")
    and now - datetime.fromisoformat(r["updated"].replace("Z", "+00:00")) < fresh
]
print()
if active:
    newest = max(r["updated"] for r in active)
    print("runner state: active (newest progress at " + newest + ")")
else:
    print("runner state: no active runner (no run progressed in the last 24 hours)")
'
