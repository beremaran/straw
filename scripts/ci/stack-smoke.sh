#!/usr/bin/env bash
# Smoke-tests the local Compose stack end to end: it builds and starts
# server/deploy/local/docker-compose.ci.yml, a mount-free variant of
# docker-compose.yml with the same services and behavior, waits for the
# Control health endpoint and for a registered egress worker, then sends one
# request through the REST API, one through the forward-proxy ingress, and
# runs the shipped curl and CLI examples (server/examples/README.md) against
# the stack. It always tears the stack down again, including on failure.
#
# The mount-free variant exists because the Forgejo runner's job workdir is a
# named Docker volume that does not exist on the host, so relative bind
# mounts cannot resolve there. Instead, all three services get their config
# files baked in by thin CI images (server/deploy/ci/Dockerfile.*) built on
# top of the regular ones.
#
# The ports default to a block that stays clear of the developer stack's
# 4222/8222/8080/9090; each can be overridden with the same environment
# variable the compose file honors. The local stack runs with
# STRAW_AUTH_TOKEN unset, so the request API is unauthenticated, which is
# fine for a smoke test.
#
# On the CI docker runner this script executes inside a job container while
# the stack runs on the host daemon behind a mounted socket, so the stack's
# published ports live on the host, not on this container's loopback. The
# host is reached through the container's default gateway; /proc/net/route
# exists only on Linux, so running locally (e.g. macOS) keeps 127.0.0.1.
set -euo pipefail

root=$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)
cd "$root"

export STRAW_NATS_PORT="${STRAW_NATS_PORT:-14222}"
export STRAW_NATS_MONITOR_PORT="${STRAW_NATS_MONITOR_PORT:-18222}"
export STRAW_CONTROL_API_PORT="${STRAW_CONTROL_API_PORT:-18080}"
export STRAW_CONTROL_METRICS_PORT="${STRAW_CONTROL_METRICS_PORT:-19090}"

host_ip=127.0.0.1
if [[ -r /proc/net/route ]]; then
  gw=$(awk '$2 == "00000000" { print $3; exit }' /proc/net/route)
  if [[ ${gw:-} =~ ^[0-9a-fA-F]{8}$ && ${gw} != 00000000 ]]; then
    # the gateway is a little-endian hex octet string
    host_ip=$(printf '%d.%d.%d.%d' 0x"${gw:6:2}" 0x"${gw:4:2}" 0x"${gw:2:2}" 0x"${gw:0:2}")
  fi
fi

api_url="http://${host_ip}:${STRAW_CONTROL_API_PORT}"
metrics_url="http://${host_ip}:${STRAW_CONTROL_METRICS_PORT}"
# The CI variant of the local stack: same services, no bind mounts (see the
# file header). docker-compose.yml itself is left for `make dev`.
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

# The CI docker runner mounts the host Docker socket but ships neither the
# Docker CLI nor the compose plugin; scripts/ci/install-docker.sh installs
# the CLI and buildx. Provide the compose plugin as well so this script
# also works on the runner.
if ! docker compose version >/dev/null 2>&1; then
  compose_version=v2.40.3
  mkdir -p ~/.docker/cli-plugins
  curl -fsSL -o ~/.docker/cli-plugins/docker-compose \
    "https://github.com/docker/compose/releases/download/$compose_version/docker-compose-linux-x86_64"
  chmod 0755 ~/.docker/cli-plugins/docker-compose
fi
docker compose version

# The CI Dockerfiles for control and egress layer onto the regular images,
# so build those first under the tags the layering Dockerfiles expect. The
# nats image layers directly onto the pinned registry image, so compose
# builds it as part of up.
echo "building base images for the CI config layers"
docker build -q -f server/deploy/docker/Dockerfile.control -t straw-smoke-control-base .
docker build -q -f server/deploy/docker/Dockerfile.egress -t straw-smoke-egress-base .

echo "starting the smoke stack: api=${STRAW_CONTROL_API_PORT} metrics=${STRAW_CONTROL_METRICS_PORT} nats=${STRAW_NATS_PORT}"
"${compose[@]}" up -d --build

wait_for() { # wait_for <timeout-seconds> <label> <command...>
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

# /healthz is the Control liveness endpoint. It is served on the metrics
# port, not the API port (server/cmd/control/health.go).
control_healthy() {
  curl -fsS --max-time 5 -o /dev/null "$metrics_url/healthz"
}

# The egress worker registers with Control after its own startup; wait for
# an available worker so the traffic assertions cannot race registration.
worker_available() {
  local workers
  workers=$(curl -fsS --max-time 5 "$metrics_url/metrics" | awk '/^straw_workers_available / { print $2; exit }') || return 1
  [[ ${workers:-0} =~ ^[0-9]+$ ]] && ((workers >= 1))
}

wait_for 120 "control health endpoint $metrics_url/healthz" control_healthy
wait_for 60 "an egress worker to register with control" worker_available

# 1. REST API: POST /api/v1/requests. Control answers HTTP 200 when Straw
# transported the request; the destination's status is the "status" field of
# the JSON envelope (docs/end-users/request-api.md).
rest=$(curl -sS --max-time 60 -w $'\n%{http_code}' \
  -X POST "$api_url/api/v1/requests" \
  -H 'Content-Type: application/json' \
  -d '{"method":"GET","url":"https://example.com"}') ||
  fail "REST request: curl failed against $api_url/api/v1/requests"
code=${rest##*$'\n'}
body=${rest%$'\n'*}
[[ $code == 200 ]] || fail "REST request: HTTP $code, want 200 (body: $body)"
status=$(python3 -c 'import json,sys; print(json.load(sys.stdin)["status"])' <<<"$body") ||
  fail "REST request: response is not the expected JSON envelope (body: $body)"
[[ $status == 200 ]] || fail "REST request: destination status $status, want 200"
echo "REST request: 200 (destination status $status)"

# 2. Forward-proxy ingress: CONNECT through Control's API listener.
code=$(curl -sS --max-time 60 --proxy "http://${host_ip}:${STRAW_CONTROL_API_PORT}" \
  -o /dev/null -w '%{http_code}' https://example.com) ||
  fail "forward proxy: curl failed through $api_url"
[[ $code == 200 ]] || fail "forward proxy (CONNECT): HTTP $code, want 200"
echo "forward proxy: 200"

# 3. Shipped examples: run the maintained curl and CLI examples
# (server/examples/README.md) against the booted stack. Both honor
# STRAW_BASE_URL, which points them at the stack's API port. The stack runs
# with STRAW_AUTH_TOKEN unset, so no token is needed. The CLI example builds
# server/cmd/straw, which is why the stack job installs Go in
# .forgejo/workflows/ci.yml.
export STRAW_BASE_URL="http://${host_ip}:${STRAW_CONTROL_API_PORT}"
unset STRAW_AUTH_TOKEN
server/examples/curl/request.sh || fail "curl example: server/examples/curl/request.sh"
server/examples/cli/request.sh || fail "cli example: server/examples/cli/request.sh"
echo "shipped examples: curl and cli passed"

echo "stack smoke passed"
