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

## Protocol compatibility

`make check` from the repository root validates fixture JSON and confirms that each consumer has the same fixtures. It
does not run decoders from earlier binding releases. See the
[compatibility matrix](../../../COMPATIBILITY.md#supported-matrix) for supported versions.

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
