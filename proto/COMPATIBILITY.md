# Compatibility policy

During pre-1.0 development, CI supports only the currently approved matching tags. Older `v0.x` tags are best-effort
and may be incompatible.

The supported wire contract defines backward/forward rules, unknown-field and unknown-enum behavior, compatible
additions, reservations for removals, namespace-versioning rules, and the supported SDK/runtime matrix. `straw.v1` is
not literally immutable: compatible additions are allowed, while breaking wire changes require a new explicitly
versioned contract.
