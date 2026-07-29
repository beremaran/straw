#!/usr/bin/env bash
set -euo pipefail

[[ $# -eq 1 ]] || {
    printf 'Usage: %s <watchdog-binary>\n' "$0" >&2
    exit 2
}

readonly watchdog="$1"
readonly temporary_dir="$(mktemp -d "${TMPDIR:-/tmp}/straw-egress-watchdog-test.XXXXXX")"
trap 'rm -rf "$temporary_dir"' EXIT

cat > "$temporary_dir/fake-helper" <<'SCRIPT'
#!/usr/bin/env bash
trap 'touch "$WATCHDOG_TEST_MARKER"; exit 0' TERM
printf '%s' "$$" > "$WATCHDOG_TEST_PID"
while true; do
    sleep 1
done
SCRIPT
chmod 0755 "$temporary_dir/fake-helper"
touch "$temporary_dir/unused-config"

WATCHDOG_TEST_MARKER="$temporary_dir/terminated" \
    WATCHDOG_TEST_PID="$temporary_dir/helper.pid" \
    "$watchdog" \
    "$temporary_dir/worker.lock" \
    "$temporary_dir/fake-helper" \
    "$temporary_dir/unused-config" \
    < <(sleep 1)

test -f "$temporary_dir/terminated"
test ! -f "$temporary_dir/unused-config"
printf 'Watchdog drained its helper after parent-liveness EOF\n'

rm -f "$temporary_dir/terminated" "$temporary_dir/helper.pid"
WATCHDOG_TEST_MARKER="$temporary_dir/terminated" \
    WATCHDOG_TEST_PID="$temporary_dir/helper.pid" \
    "$watchdog" \
    "$temporary_dir/worker.lock" \
    "$temporary_dir/fake-helper" \
    "$temporary_dir/immediate-stop-config" \
    < <(sleep 10) &
watchdog_pid=$!
kill -TERM "$watchdog_pid" 2>/dev/null || true
wait "$watchdog_pid" 2>/dev/null || true

if [[ -f "$temporary_dir/helper.pid" ]]; then
    read -r helper_pid < "$temporary_dir/helper.pid"
    if kill -0 "$helper_pid" 2>/dev/null; then
        printf 'Helper %s survived immediate watchdog termination\n' "$helper_pid" >&2
        exit 1
    fi
fi
printf 'Watchdog immediate termination left no helper behind\n'
