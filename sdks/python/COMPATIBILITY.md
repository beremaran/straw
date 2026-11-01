# Compatibility

During pre-1.0 development, only the currently approved SDK, protocol-binding, and runtime tags are covered by the
compatibility matrix. Older tags are best-effort; use the coordinated versions listed in the release documentation.

| SDK | Protocol bindings | Worker protocol | Scope |
|---|---|---|---|
| Current source, proposed `v0.3.0` | none | none | REST client only; use the Go SDK for custom workers |
| `v0.2.1` | `straw-protos v0.4.0` | `1.1` | Legacy worker package is unsupported; do not use it to run workers |
