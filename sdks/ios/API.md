# API Boundary

The `Straw` library owns request and response models, structured Control API errors, durable receipt operations, and the asynchronous REST client.

`StrawRequest.routing` accepts optional tags, country, region, IP type, and sticky-session constraints. The SDK serializes these as `routing.tags`, `routing.country`, `routing.region`, `routing.ip_type`, and `routing.sticky_session_id`; Control remains authoritative for validating values.

`StrawRequest.replayable` is presence-sensitive. When it is `nil`, GET, HEAD, and OPTIONS serialize `replayable: true`; other methods serialize false. An explicit Boolean always wins. Serialization never mutates the caller's request.

Header and body bytes are exposed as `Data` and encoded with Straw's base64 JSON fields. A successful outer 2xx status means Straw transported the operation; `StrawResponse.status` is the upstream HTTP status.

Egress worker identity, registration, NATS sessions, protobuf streams, and execution are outside this release. They must not be added until versioned Swift protocol bindings are published and pinned.
