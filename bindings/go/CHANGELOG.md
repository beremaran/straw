# Changelog

- Remove handwritten validation so the bindings contain generated protocol code only.
- Regenerate bindings for success-or-error acknowledgements, terminal `EndFrame` presence, and optional `ErrorFrame.retry`.
- Regenerate bindings for typed executor, ingress, injection, payload-capture, fingerprint, and error fields.
- Regenerate bindings after removing unused protocol fields, messages, and enum values.
- Remove the unused worker registration signing helpers.

## v0.5.1

- No code change. Release again with the fixed release workflow, because the v0.5.0 run failed at its last step.

## v0.5.0

- Move the module to `git.kwilabs.net/straw/straw-monorepo/bindings/go`. Update imports from
  `github.com/beremaran/straw-protos-go`.
