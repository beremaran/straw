# API boundary

The root package owns request/response types, receipt operations, and the Control REST client. `ErrorResponse`
exposes `Retryable` and `RetryAfterMs` fields, but the SDK provides no retry helper. `egress` owns worker
identity, registration, sessions, heartbeats, assignment admission, streams, credit/backpressure, cancellation,
body-reference resolution, and public executor seams. It exposes `IngressModeREST`, `IngressModeFromREST`,
`ExecutorTypeREST`, and `ExecutorTypeFromREST`: the single source for mapping between the protocol's
`IngressMode`/`ExecutorType` enums and their REST string form. Runtime configuration, the official HTTP executor,
TLS profiles, logging, metrics, and operations remain in `server/`.

`NewClient` accepts functional options. `WithTimeout(d)` sets the overall request deadline on the client's internal
`*http.Client`. `WithHTTPClient(c)` takes precedence over `WithTimeout` regardless of option order: when a caller
supplies a client, it is used unchanged and `WithTimeout` has no effect.

`egress.Heartbeat` and `egress.BuildHeartbeat` take one `HeartbeatArgs` value. It groups the worker identity and
session with health, active request count, available capacity, maximum concurrency, and drain state.

`Request.Routing` accepts optional `Tags`, `Country`, `Region`, `IPType`, and `StickySessionID` hints. These serialize
to the exact `routing.tags`, `routing.country`, `routing.region`, `routing.ip_type`, and
`routing.sticky_session_id` members used by Straw Control. Control validates the values and uses them as hard constraints
for routing-rule and worker-capability selection.

The REST client defaults `replayable` to true for GET, HEAD, and OPTIONS. Set `Request.Replayable` to `BoolPtr(false)`
to explicitly disable that default, or to `BoolPtr(true)` to opt another method in. A nil pointer uses the method
default. This changes the Go field from `bool` to `*bool`, so existing struct literals and field reads must migrate.
Do not mutate a request or its nested slices while it is being submitted concurrently.
