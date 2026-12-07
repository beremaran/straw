# Quickstart

## Requirements

- Git
- Docker with Compose v2
- `make`
- Bash
- `curl`

`jq` and `base64` are also required for the optional response-decoding command below. No language toolchain or
database is required to run the local stack.

## Start Straw

```sh
git clone https://git.kwilabs.net/straw/straw-monorepo.git
cd straw-monorepo/server
make dev
```

The command builds and starts NATS, Control, and one Egress worker. It waits for Control to become ready. Local
development does not require credentials or provisioning.

Expected final line: `local stack: ready`.

## Send a request

```sh
curl -sS \
  -H 'Content-Type: application/json' \
  -d '{"method":"GET","url":"https://example.com"}' \
  http://localhost:8080/api/v1/requests
```

A successful result has outer HTTP status `200`. Its `status` field is the upstream response status. Decode the
upstream body with:

```sh
curl -sS \
  -H 'Content-Type: application/json' \
  -d '{"method":"GET","url":"https://example.com"}' \
  http://localhost:8080/api/v1/requests \
  | jq -r '.body.data_base64' | base64 --decode
```

## Use the proxy ingress

You can also use the same Control listener as a forward proxy. HTTPS uses an opaque CONNECT tunnel:

```sh
curl --proxy http://localhost:8080 https://example.com
```

See [HTTP and HTTPS proxy ingress](proxy-ingress.md) for authentication and tunnel behavior.

## Check the stack

```sh
docker compose -f deploy/local/docker-compose.yml ps
curl -fsS http://localhost:9090/healthz
curl -fsS http://localhost:9090/readyz
curl -fsS http://localhost:9090/metrics | grep '^straw_'
```

Use `docker compose -f deploy/local/docker-compose.yml logs -f` to follow logs. Run `make down` to stop the stack.
Compose keeps named volumes unless you pass `-v`. If the default host ports are occupied, see
[local port overrides](../operators/operations.md#local-development).

Next, read the [request API](request-api.md), [proxy ingress](proxy-ingress.md), or try the
[CLI](cli.md), [Go SDK](sdk-go.md), or [Python SDK](sdk-python.md).
