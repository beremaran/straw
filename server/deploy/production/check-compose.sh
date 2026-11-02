#!/bin/sh
set -eu

tmp_env="$(mktemp)"
trap 'rm -f "$tmp_env"' EXIT

cat >"$tmp_env" <<'ENV'
STRAW_AUTH_TOKEN=example-token
STRAW_ADMIN_TOKEN=example-admin-token
NATS_USER=straw
NATS_PASSWORD=example-password
ENV

docker compose -f deploy/local/docker-compose.yml config -q
docker compose --env-file "$tmp_env" -f deploy/production/compose.yml config -q

go test ./internal/config ./internal/natsx
