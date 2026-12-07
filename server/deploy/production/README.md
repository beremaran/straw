# Production deployment pattern

This directory is an adaptable example, not a turnkey production platform. Its single Compose stack demonstrates authenticated NATS, Control and Egress on an internal backend network, Control ports bound to loopback, read-only containers, health checks, and independently scalable workers. Build contexts remain rooted at the monorepo so the Dockerfiles can access shared source.

Copy the environment template, replace every placeholder, and review the rendered configuration before any deployment:

```sh
cp deploy/production/.env.example deploy/production/.env
$EDITOR deploy/production/.env
docker compose --env-file deploy/production/.env -f deploy/production/compose.yml config
```

The example uses the single `control.json` and `egress.json` files in this directory. Keep the Control request token and NATS credentials in a secret manager in real deployments. See [Deployment and operations](../../../docs/operators/operations.md#deploy) for manual JetStream, receipts, HA, and TLS composition snippets.

Before production use, adapt NATS availability, TLS termination, image pins, resource limits, metrics access, persistent state, backup and recovery, and secret delivery. No production deployment is performed by validation.

Validate the retained local and production stacks with `make production-deploy-check`.
