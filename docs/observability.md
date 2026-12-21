# Observability

## Tracing: logs-only, correlated by `trace_id`

Control generates a `request_id` (`req_...`) and a `trace_id` (`trc_...`)
at ingress for every REST, HTTP-proxy, and CONNECT request. The `trace_id`
is carried in `Envelope.TraceId` on the assignment and every stream frame
(Control sets it in `assignmentEnvelope` and `streamFrameEnvelope`; the
egress SDK copies it into assignment acks and response frames), and both
IDs are bound to structured JSON log lines on the dispatch, routing,
assignment, destination-policy, and egress-execution paths. Grep the logs
for one `trace_id` to follow a request from ingress to the egress attempt.

No OpenTelemetry dependency, span exporter, or collector configuration
exists, and none is added. Logs-only is sufficient for this proxy because
`trace_id` is only ever used as a correlation key: there is no sampled
span tree, parent/child relationship, or downstream service to link into,
and every hop is between the same two processes over NATS. A trace export
path would need a collector, sampling policy, and per-hop span creation
for a single linear path that log correlation already covers. Revisit
only if Straw gains a multi-hop execution path (for example, chained
workers) where a span tree would carry information logs cannot.

Log lines are JSON via `server/internal/logging`. Egress SDK code uses
`log/slog` directly with the same `request_id` / `trace_id` / `worker_id`
attributes, because `sdks/go` is a separate module and cannot import
`server/internal/logging`.

## Metrics and alerts

Control exposes Prometheus metrics on its metrics port and Egress on its
health port. `server/deploy/monitoring/prometheus-alerts.yml` contains
the alert rules for both, covering no available workers, stale heartbeats,
worker-session churn, assignment timeouts, destination denials, request
and upstream error rates, NATS errors, receipt rejections, Egress
concurrency saturation, and Egress readiness. Every metric named there
is registered by `server/internal/control/metrics.go` or
`server/internal/egress/metrics*.go`; `prometheus_alerts_test.go` in the
same directory fails if a rule references a metric that is not registered.

## Admin dashboard

`GET /admin/` serves a small embedded debug page
(`server/internal/control/dashboard.html`). It is a debug aid, not a
maintained UI. The page itself is not authenticated; authentication is
client-side only, through the admin bearer token typed into the page.
The token is kept in the page's input field (never persisted to storage)
and sent as an `Authorization: Bearer` header with each API call. Do not
expose the admin port publicly, and do not use the page on a shared
terminal or browser profile where another user could read the field.
Treat the token like any admin credential.
