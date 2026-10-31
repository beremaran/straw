# Release procedure

Operators installing a published build should start with [Install a release](installation.md). This page is the
maintainer procedure for producing and promoting a release.

A maintainer pushes the release tag, and the release workflow does the rest. Package settings and post-publish
observation are owner actions.

1. Confirm that `make check` passes on `main`. Confirm the release checklist and compatibility matrix.
2. Release Go and Python bindings before publishing SDK versions that pin them. Tag each changed project as
   `<project-path>/v<version>` on `main`. The server builds from the repository workspace and does not pin released
   versions of the in-repo Go modules.
3. Move `Unreleased` notes to the chosen semantic version and document migrations and profile-specific upgrade order.
   Then tag `server/vX.Y.Z` on `main`.
4. The release workflow runs the checks and builds Linux and macOS amd64/arm64 binaries. It publishes them with
   checksums, an SBOM, and license notices to the package registry, then pushes multi-architecture images.
5. Verify the checksums, pull the images by digest, and run the default request smoke test and the enabled profile
   smoke tests.

## Protocol minor-2 decoder evidence

`make conformance` and the repository JSON fixture checks prove fixture formatting, declaration, and current parsing;
they do not execute a previous tagged decoder and are insufficient evidence for additive field compatibility. The
release record must prove all four cells below against the canonical `v0.4.0` `streaming.json` fixture:

| Decoder | Input | Required assertion |
| --- | --- | --- |
| Go binding `v0.3.0` | new proxy `RequestStart` containing field 16 | decode succeeds, all fields 1-15 retain their values, and field 16 remains unknown to the old generated type |
| Python binding `v0.3.0` | new proxy `RequestStart` containing field 16 | decode succeeds, all fields 1-15 retain their values, and field 16 remains unknown to the old generated type |
| Go binding `v0.4.0` | old wire form without field 16 | decode succeeds and known fields retain their values |
| Python binding `v0.4.0` | old wire form without field 16 | decode succeeds and known fields retain their values |

Run the maintained cross-tag gate. It creates disposable Go modules and a Python environment pinned to the actual
`v0.3.0` bindings, feeds them the unmodified proxy fixture, and also runs `v0.4.0` decoders against the old direct wire:

```sh
make protocol-compatibility
```

The tagged compatibility workflow runs this target in addition to `make conformance`. Retain its command log as release
evidence; do not mark compatibility complete from JSON checks alone.

## Minor-2 runtime rollout

After protocol, binding, and SDK publication, deploy the new Control first while all pools remain direct. Remove every
old Control, then expire/delete shared worker rows after the final old writer stops. Deploy minor-2 workers against
direct pools and force fresh registration. Only then create fresh disabled proxy pool IDs, roll the intended workers
with exact profile claims, and enable a canary route. See [Operations](operations.md#roll-out-upstream-proxy-pools) for
the full validation sequence.

Rollback by disabling proxy routes/pools and selecting an existing or fresh direct pool. Never mutate a proxy pool into
direct execution under the same ID. Upgrade CLI/clients after the runtime. Back up JetStream runtime configuration and
receipt records/objects before stateful upgrades. Use immutable binary/image digests and restore state only when release
notes require a data-format rollback. A failed post-publish smoke test triggers rollback.
