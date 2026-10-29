# Compatibility

During pre-1.0 development, only the currently approved SDK, protocol-binding, and runtime tags are covered by the
compatibility matrix. Older tags are best-effort; use the coordinated versions listed in the release documentation.

| SDK | Protocol bindings | Worker protocol | Scope |
|---|---|---|---|
| `v0.2.1` | `straw-protos v0.4.0` | `1.1` | Direct decoded-HTTP workers; decodes additive minor-2 fields but does not claim proxy pools |
