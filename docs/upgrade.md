# Upgrading and rolling back Straw

## Config version

Every process reads one JSON config file (`-config`). The loader accepts
only `"config_version": "v1"` and fails startup on a missing, different, or
malformed value (`server/internal/config/load.go`). There is no v2 and no
automatic migration. Upgrading a release does not change the config
version: keep `config_version: "v1"` and validate the file against the
schemas in `server/deploy/schemas/` before restarting. A config that fails
to load names the offending field in the error.

## Before you upgrade

1. Record the current tag and the current config files. Keep a copy of
   `control.json` and `egress.json` outside the install directory.
2. Note whether your deployment uses the `memory` or `jetstream`
   `runtime_state` backend. The shipped local and production configs now
   use JetStream; if you switch to them, start JetStream in NATS first.
3. Check [CHANGELOG.md](../CHANGELOG.md) for breaking changes since the
   previous tag. Since `server/v0.4.0` (2026-12-03):
   - Control requires scoped deployment and admin tokens and fails
     startup on an empty or blank required token. Set
     `STRAW_AUTH_TOKEN` (and `STRAW_ADMIN_TOKEN` when runtime
     administration is enabled) and restart.
   - Invalid tuning and payload limits are rejected at load time.
   - Python packages require Python 3.10 or newer, and the Python
     bindings are no longer published; use `sdks/python`.
4. Verify the downloaded release against its `SHA256SUMS` before
   installing:

   ```sh
   sha256sum -c SHA256SUMS
   ```

## Upgrading the binaries

1. Stop the egress workers, then stop control.
2. Install the new release binaries, renaming the assets
   `straw-<command>_<os>_<arch>` to `straw-control`, `straw-egress`, and
   `straw`, keeping the previous set in a backup directory.
3. Start control, then the egress workers. Check `/healthz` and
   `/readyz` on the control metrics port.

For container deployments, deploy the previous or new image by its
immutable tag (`straw-control:<version>`, `straw-egress:<version>`) and
keep the previous tag available until the upgrade is verified.

## Rolling back the binaries

Rolling back restores the previous binaries and, if you changed them, the
previous config files. It does not delete NATS or JetStream data.

1. Stop the egress workers, then stop control.
2. Copy the backup binaries back into place (or redeploy the previous
   image tag) and restore the backup config files if needed.
3. Verify the restored set against the previous release's
   `SHA256SUMS`, then start control, then the egress workers, and check
   `/healthz` and `/readyz`.

`scripts/ci/rollback-smoke.sh` exercises this path locally: it builds the
binaries from `HEAD` and from a previous tag (default
`server/v0.4.0`, override with `PREVIOUS_TAG`), writes `SHA256SUMS` in
each per-run build directory, installs the new set, swaps in the previous
set, and verifies the swap by checksum and by running the restored
binaries. It needs only `git`, `tar`, `go`, and `sha256sum`.

## Rolling back runtime config (in-app)

Distinct from a binary rollback, the admin API rolls back a previously
applied runtime configuration snapshot without restarting the process:

```sh
curl -sS -X POST -H "Authorization: Bearer $STRAW_ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -H "If-Match: \"<current-revision>\"" \
  -d '{"config_version": <previous-config-version-number>}' \
  http://localhost:8080/api/v1/admin/config/rollback
```

`config_version` here is the numeric runtime snapshot version, not the
`"v1"` file version. The current revision is returned by
`GET /api/v1/admin/config`. This requires runtime administration to be
enabled in the control config.
