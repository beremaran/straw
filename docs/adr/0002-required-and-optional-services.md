# ADR 0002: NATS is the only required service

Status: accepted. Date: 2026-07-13. Owner: maintainer.

Core NATS carries bounded assignment and stream messages. JetStream is optional for durable runtime configuration and
shared HA coordination. Object storage is optional for receipt transport. The default profile must remain operable
with only Core NATS. Optional service failure must have explicit readiness and degraded behavior.
