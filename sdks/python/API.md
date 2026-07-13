# API boundary

`straw.Client` owns Control REST requests, retries, receipts, and response/error types. `straw.egress` owns worker
identity, registration, heartbeats, NATS subjects, assignments, streams, credit/backpressure, cancellation, and the
decoded-request runtime. Generated messages and signing helpers come only from `straw-protos`.

`Request.routing` accepts optional `tags`, `country`, `region`, `ip_type`, and `sticky_session_id` fields. The Python
client emits the same JSON object as `POST /api/v1/requests`: empty members are omitted, and an explicitly supplied
empty `RoutingHints` object is emitted as `{}`. The client checks only Python value types; Control validates limits,
characters, country codes, and routing behavior, and uses valid hints as hard constraints for routing-rule and
worker-capability selection.

`Request.replayable` is tri-state. `None` omits the field, `True` and `False` serialize explicitly, and `Client.do`
defaults an omitted value to `true` only for `GET`, `HEAD`, and `OPTIONS`. This preserves an explicit `false` and
keeps request serialization safe when a client is shared across concurrent calls.
