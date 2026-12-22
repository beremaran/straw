#!/usr/bin/env bash
set -euo pipefail

root=$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)
cd "$root"

export STRAW_NATS_PORT="${STRAW_NATS_PORT:-14222}"
export STRAW_NATS_MONITOR_PORT="${STRAW_NATS_MONITOR_PORT:-18222}"
export STRAW_CONTROL_API_PORT="${STRAW_CONTROL_API_PORT:-18080}"
export STRAW_CONTROL_METRICS_PORT="${STRAW_CONTROL_METRICS_PORT:-19090}"

host_candidates=(127.0.0.1)
if [[ -r /proc/net/route ]]; then
  gw=$(awk '$2 == "00000000" { print $3; exit }' /proc/net/route)
  if [[ ${gw:-} =~ ^[0-9a-fA-F]{8}$ && ${gw} != 00000000 ]]; then
    host_candidates+=("$(printf '%d.%d.%d.%d' 0x"${gw:6:2}" 0x"${gw:4:2}" 0x"${gw:2:2}" 0x"${gw:0:2}")")
  fi
fi
compose=(docker compose -f server/deploy/local/docker-compose.ci.yml -p straw-smoke)

teardown() {
  "${compose[@]}" down -v --remove-orphans
}
trap teardown EXIT

fail() {
  echo "stack smoke failed: $*" >&2
  "${compose[@]}" ps || true
  "${compose[@]}" logs || true
  exit 1
}

if ! docker compose version >/dev/null 2>&1; then
  compose_version=v2.40.3
  mkdir -p ~/.docker/cli-plugins
  curl -fsSL -o ~/.docker/cli-plugins/docker-compose \
    "https://github.com/docker/compose/releases/download/$compose_version/docker-compose-linux-x86_64"
  chmod 0755 ~/.docker/cli-plugins/docker-compose
fi
docker compose version

echo "building base images for the CI config layers"
docker build -q -f server/deploy/docker/Dockerfile.control -t straw-smoke-control-base .
docker build -q -f server/deploy/docker/Dockerfile.egress -t straw-smoke-egress-base .

echo "starting the smoke stack: api=${STRAW_CONTROL_API_PORT} metrics=${STRAW_CONTROL_METRICS_PORT} nats=${STRAW_NATS_PORT}"
"${compose[@]}" up -d --build

wait_for() {
  local timeout=$1 label=$2 deadline
  shift 2
  deadline=$((SECONDS + timeout))
  until "$@"; do
    if ((SECONDS >= deadline)); then
      fail "$label did not become ready within ${timeout}s"
    fi
    sleep 2
  done
  echo "$label: ready"
}

resolve_host() {
  local timeout=$1 deadline candidate
  deadline=$((SECONDS + timeout))
  while true; do
    for candidate in "${host_candidates[@]}"; do
      if curl -fsS --max-time 3 -o /dev/null "http://${candidate}:${STRAW_CONTROL_METRICS_PORT}/healthz"; then
        host_ip=$candidate
        return 0
      fi
    done
    if ((SECONDS >= deadline)); then
      return 1
    fi
    sleep 2
  done
}

worker_available() {
  local workers
  workers=$(curl -fsS --max-time 5 "$metrics_url/metrics" | awk '/^straw_workers_available / { print $2; exit }') || return 1
  [[ ${workers:-0} =~ ^[0-9]+$ ]] && ((workers >= 1))
}

resolve_host 120 || fail "control health endpoint did not become ready within 120s"
echo "control health endpoint: ready via ${host_ip}"
api_url="http://${host_ip}:${STRAW_CONTROL_API_PORT}"
metrics_url="http://${host_ip}:${STRAW_CONTROL_METRICS_PORT}"

wait_for 60 "an egress worker to register with control" worker_available

export STRAW_AUTH_TOKEN=local-dev-token

rest=$(curl -sS --max-time 60 -w $'\n%{http_code}' \
  -X POST "$api_url/api/v1/requests" \
  -H 'Content-Type: application/json' \
  -H "Authorization: Bearer ${STRAW_AUTH_TOKEN}" \
  -d '{"method":"GET","url":"https://example.com"}') ||
  fail "REST request: curl failed against $api_url/api/v1/requests"
code=${rest##*$'\n'}
body=${rest%$'\n'*}
[[ $code == 200 ]] || fail "REST request: HTTP $code, want 200 (body: $body)"
status=$(python3 -c 'import json,sys; print(json.load(sys.stdin)["status"])' <<<"$body") ||
  fail "REST request: response is not the expected JSON envelope (body: $body)"
[[ $status == 200 ]] || fail "REST request: destination status $status, want 200"
echo "REST request: 200 (destination status $status)"

curl -sS --fail --max-time 60 \
  --proxy "http://user:${STRAW_AUTH_TOKEN}@${host_ip}:${STRAW_CONTROL_API_PORT}" \
  https://example.com/ >/dev/null ||
  fail "forward proxy (Basic): curl with userinfo through $api_url failed"
echo "forward proxy (Basic): 200"

python3 - "$host_ip" "$STRAW_CONTROL_API_PORT" "$STRAW_AUTH_TOKEN" <<'PY' || fail "forward proxy: CONNECT through $api_url failed"
import socket, ssl, sys
host, port, token = sys.argv[1], int(sys.argv[2]), sys.argv[3]
sock = socket.create_connection((host, port), timeout=60)
sock.sendall(f"CONNECT example.com:443 HTTP/1.1\r\nHost: example.com:443\r\nProxy-Authorization: Bearer {token}\r\n\r\n".encode())
status = sock.recv(4096).split(b"\r\n", 1)[0].decode(errors="replace")
if " 200 " not in status:
    raise SystemExit(f"CONNECT rejected: {status}")
tls = ssl.create_default_context().wrap_socket(sock, server_hostname="example.com")
tls.sendall(b"GET / HTTP/1.1\r\nHost: example.com\r\nConnection: close\r\n\r\n")
status = tls.recv(4096).split(b"\r\n", 1)[0].decode(errors="replace")
if " 200 " not in status:
    raise SystemExit(f"tunnelled request failed: {status}")
PY
echo "forward proxy: 200"

export STRAW_BASE_URL="http://${host_ip}:${STRAW_CONTROL_API_PORT}"
server/examples/curl/request.sh || fail "curl example: server/examples/curl/request.sh"
server/examples/cli/request.sh || fail "cli example: server/examples/cli/request.sh"
echo "shipped examples: curl and cli passed"

echo "stack smoke passed"
