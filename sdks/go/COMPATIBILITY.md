# Compatibility

During pre-1.0 development, only the currently approved SDK, protocol-binding, and runtime tags are covered by the
compatibility matrix. Older tags are best-effort; use the coordinated versions listed in the release documentation.

## REST request compatibility

The restored routing contract is additive to `Request`: `RoutingHints` is public and its JSON members are exactly
`tags`, `country`, `region`, `ip_type`, and `sticky_session_id`. It does not change the worker protocol or generated
protobuf bindings.

`Request.Replayable` is a `*bool` so nil can use the method default and a pointer to false remains explicit. GET, HEAD,
and OPTIONS serialize true when the pointer is nil. Other methods omit the field when nil and rely on Control's false
default. Use `BoolPtr(false)` to disable a safe-method default and `BoolPtr(true)` to opt another method in. This is a
source breaking change for struct literals and field reads that used the former bool field; migrate those callers to
`BoolPtr(value)` and dereference only after checking for nil.
