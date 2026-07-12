# Private compatibility policy

During stealth development, CI supports only the currently approved matching tags. Older private `v0.x` tags are
best-effort and may be incompatible.

Before public support, Straw will explicitly define the first supported wire contract, backward/forward rules,
unknown-field and unknown-enum behavior, compatible additions, reservations for removals, namespace-versioning rules,
and the supported SDK/runtime matrix. `straw.v1` is therefore not described as literally immutable: after public
support it will be compatibility-governed, with compatible additions allowed and breaking wire changes requiring a
new explicitly versioned contract.
