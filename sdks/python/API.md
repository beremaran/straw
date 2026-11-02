# API boundary

`straw.Client` sends request and receipt operations to Control's REST API. `Request`, `Response`, `Receipt`, and
`ErrorResponse` are the Python data shapes for that boundary. The SDK does not implement the worker protocol.

`Request.routing` accepts optional `tags`, `country`, `region`, `ip_type`, and `sticky_session_id` fields. The client
serializes the supplied values and Control validates their types, limits, characters, country codes, and routing
behavior. Empty routing members are omitted, and an explicitly supplied empty `RoutingHints` object is emitted as
`{}`.

`Request.replayable` is tri-state. `None` omits the field, `True` and `False` serialize explicitly, and `Client.do`
defaults an omitted value to `true` only for `GET`, `HEAD`, and `OPTIONS`. This preserves an explicit `false` and keeps
request serialization safe when a client is shared across concurrent calls.

Response parsers reject missing required fields and values with the wrong JSON type. Optional fields retain their
documented defaults. HTTP error responses raise `APIError` with the parsed `ErrorResponse`.
