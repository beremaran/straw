# API Boundary

The `Straw` library owns request and response models, structured Control API errors, durable receipt operations, and the asynchronous REST client. It remains independent of the Egress target and does not link SwiftProtobuf.

`StrawRequest.routing` accepts optional tags, country, region, IP type, and sticky-session constraints. The SDK serializes these as `routing.tags`, `routing.country`, `routing.region`, `routing.ip_type`, and `routing.sticky_session_id`; Control remains authoritative for validating values.

`StrawRequest.replayable` is presence-sensitive. When it is `nil`, GET, HEAD, and OPTIONS serialize `replayable: true`; other methods serialize false. An explicit Boolean always wins. Serialization never mutates the caller's request.

Header and body bytes are exposed as `Data` and encoded with Straw's base64 JSON fields. A successful outer 2xx status means Straw transported the operation; `StrawResponse.status` is the upstream HTTP status.

## Egress

The separate `StrawEgress` product exactly pins `straw-protos-swift v0.4.1` and implements worker protocol 1.2.

`EgressTransport` is the async Core NATS boundary. The SDK owns protobuf envelopes, subject construction, registration signing, registration retry, heartbeats, session replacement, assignment admission, stream ordering and offsets, upload/download credit, response framing, cancellation, draining, and object body-reference checks. The caller owns the connected NATS client, authentication, TLS, reconnect policy, and server discovery.

`EgressExecutor` receives a fully buffered `EgressRequest` and an `EgressExecutionContext`, then returns an `EgressResponse`. The executor must call `reportOutbound(_:)` immediately before outbound work begins so protocol 1.2 emits `OutboundStartFrame` before `ResponseStart`. Response bodies are `AsyncThrowingStream<Data, Error>` and are split into credit-aware frames by the SDK. Throw `EgressExecutionError` to return a structured protocol failure; other errors map to executor-internal error.

Public worker support is decoded HTTP only. `REQUEST_MODE_RAW_TUNNEL` is rejected during assignment admission. Direct-stream body references, destination-policy enforcement, DNS/TLS execution, fingerprint execution, and upstream-proxy credentials are not implemented by the common SDK.
