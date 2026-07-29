#!/usr/bin/env bash
set -euo pipefail

[[ $# -eq 1 ]] || {
    printf 'Usage: %s <watchdog-binary>\n' "$0" >&2
    exit 2
}

readonly watchdog="$1"
readonly temporary_dir="$(mktemp -d "${TMPDIR:-/tmp}/straw-egress-watchdog-test.XXXXXX")"
watchdog_pid=""
liveness_writer_pid=""

cleanup() {
    set +e
    if [[ -n "$watchdog_pid" ]]; then
        kill -TERM "$watchdog_pid" 2>/dev/null
        wait "$watchdog_pid" 2>/dev/null
    fi
    if [[ -f "$temporary_dir/helper.pid" ]]; then
        read -r helper_pid < "$temporary_dir/helper.pid" || true
        kill -TERM "$helper_pid" 2>/dev/null
        sleep 1
        kill -KILL "$helper_pid" 2>/dev/null
    fi
    if [[ -n "$liveness_writer_pid" ]]; then
        kill "$liveness_writer_pid" 2>/dev/null
        wait "$liveness_writer_pid" 2>/dev/null
    fi
    rm -rf "$temporary_dir"
}
trap cleanup EXIT INT TERM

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

sleep 1 | WATCHDOG_TEST_MARKER="$temporary_dir/terminated" \
    WATCHDOG_TEST_PID="$temporary_dir/helper.pid" \
    "$watchdog" \
        "$temporary_dir/worker.lock" \
        "$temporary_dir/fake-helper" \
        "$temporary_dir/unused-config"

test -f "$temporary_dir/terminated"
test ! -f "$temporary_dir/unused-config"
printf 'Watchdog drained its helper after parent-liveness EOF\n'

rm -f "$temporary_dir/terminated" "$temporary_dir/helper.pid"
mkfifo "$temporary_dir/liveness"
sleep 10 2>/dev/null > "$temporary_dir/liveness" &
liveness_writer_pid=$!
WATCHDOG_TEST_MARKER="$temporary_dir/terminated" \
    WATCHDOG_TEST_PID="$temporary_dir/helper.pid" \
    "$watchdog" \
        "$temporary_dir/worker.lock" \
        "$temporary_dir/fake-helper" \
        "$temporary_dir/immediate-stop-config" \
        < "$temporary_dir/liveness" &
watchdog_pid=$!
kill -TERM "$watchdog_pid" 2>/dev/null || true
wait "$watchdog_pid" 2>/dev/null || true
watchdog_pid=""
kill "$liveness_writer_pid" 2>/dev/null || true
wait "$liveness_writer_pid" 2>/dev/null || true
liveness_writer_pid=""

if [[ -f "$temporary_dir/helper.pid" ]]; then
    read -r helper_pid < "$temporary_dir/helper.pid" || true
    if kill -0 "$helper_pid" 2>/dev/null; then
        printf 'Helper %s survived immediate watchdog termination\n' "$helper_pid" >&2
        exit 1
    fi
fi
rm -f "$temporary_dir/helper.pid"
printf 'Watchdog immediate termination left no helper behind\n'
