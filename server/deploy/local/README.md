# Local development stack

The supported local Compose stack runs NATS, Straw Control, and one Egress worker. From the `server/` directory:

```sh
make dev
```

No credentials or provisioning are required. Send a request with:

```sh
curl -sS \
  -H 'Content-Type: application/json' \
  -d '{"method":"GET","url":"https://example.com"}' \
  http://localhost:8080/api/v1/requests
```

Inspect the stack and logs with `docker compose -f deploy/local/docker-compose.yml ps` and `logs -f`; stop it with `make down`. Override occupied host ports through `STRAW_NATS_PORT`, `STRAW_NATS_MONITOR_PORT`, `STRAW_CONTROL_API_PORT`, and `STRAW_CONTROL_METRICS_PORT`. These variables affect host mappings only.

The stack mounts the single `control.json` and `egress.json` configuration files. For runtime administration or local receipt storage, manually adapt `control.json` and the matching service environment and volumes in `docker-compose.yml`; see the public runtime administration and receipts guides.
