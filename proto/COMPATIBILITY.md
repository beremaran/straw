# Compatibility policy

During pre-1.0 development, CI supports only the currently approved matching tags. Older `v0.x` tags are best-effort
and may be incompatible.

The supported wire contract defines backward/forward rules, unknown-field and unknown-enum behavior, compatible
additions, reservations for removals, namespace-versioning rules, and the supported SDK/runtime matrix. `straw.v1` is
not literally immutable: compatible additions are allowed, while breaking wire changes require a new explicitly
versioned contract.

Proto3 enum fields are open on the wire. Decoders preserve unknown numeric enum values when they round-trip a
message. An executable boundary that must act on an enum value must reject values it does not define; wire decoding
alone does not imply that the executable can honor the value. Validation helpers enforce this boundary by accepting
only values present in the generated enum definitions.
