# Operators

Your first success is a deployed, monitored, secured stack: Control and Egress behind a required token, health and
readiness checks answering, Prometheus metrics scraped, and the shipped alert rules loaded.

## The path

1. **Install.** [Installation](installation.md) covers released binaries and images from the package registry, with
   checksum and digest verification. For local work you can skip it and start the Compose stack directly.
2. **Deploy.** [Choose a profile](operations.md#deploy) — default, runtime administration, or highly available
   Control — then follow the [local development](operations.md#local-development) or [production
   pattern](operations.md#production-pattern). The shipped Compose files are documented in the
   [local stack README](../../server/deploy/local/README.md) and the [production example
   README](../../server/deploy/production/README.md); the production one is an adaptable example, not a turnkey
   platform.
3. **Configure.** [Configuration](configuration.md) is the field reference for the versioned Control and Egress
   JSON files and the environment names that carry secrets.
4. **Secure.** [Security](security.md) states the required production controls — token, NATS authentication,
   network placement — and the threat model to check against.
5. **Monitor.** [Scrape and alert examples](operations.md#scrape-and-alert-examples) cover the metrics port, the
   alert rules shipped in [`deploy/monitoring/prometheus-alerts.yml`](../../server/deploy/monitoring/prometheus-alerts.yml),
   and log conventions; [health and readiness](operations.md#health-and-readiness) covers the endpoints to wire
   into your checks.
6. **Administer at runtime.** When policy must change without restarts, use [runtime
   administration](runtime-administration.md) and the [Admin API reference](admin-api.md).
7. **Upgrade.** Follow the [upgrade procedure](operations.md#upgrades) against the [supported matrix and rollout
   rules](../../COMPATIBILITY.md); the tag mechanics for cutting a release are in the [root README,
   Releases](../../README.md#releases).
