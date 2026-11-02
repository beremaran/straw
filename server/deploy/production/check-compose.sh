#!/bin/sh
set -eu

tmp_env="$(mktemp)"
trap 'rm -f "$tmp_env"' EXIT

cat >"$tmp_env" <<'ENV'
STRAW_AUTH_TOKEN=example-token
STRAW_ADMIN_TOKEN=example-admin-token
NATS_USER=straw
NATS_PASSWORD=example-password
STRAW_RECEIPT_SIGNING_KEY=example-receipt-signing-key-32-bytes
STRAW_S3_ACCESS_KEY=example-access-key
STRAW_S3_SECRET_KEY=example-secret-key
ENV

docker compose --env-file "$tmp_env" -f deploy/production/compose.yml config -q
docker compose --env-file "$tmp_env" -f deploy/production/compose.yml -f deploy/production/compose.runtime-admin.yml config -q
docker compose --env-file "$tmp_env" -f deploy/production/compose.ha.yml config -q
docker compose --env-file "$tmp_env" -f deploy/production/compose.yml -f deploy/production/compose.object-storage.yml config -q
docker compose --env-file "$tmp_env" -f deploy/production/compose.yml -f deploy/production/compose.tls.yml config -q

go test ./internal/config ./internal/natsx
