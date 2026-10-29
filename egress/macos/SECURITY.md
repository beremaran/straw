# Security

## Deployment boundary

NATS access is the effective worker authentication boundary. Do not expose NATS publicly. Give desktop workers only the
publish/subscribe permissions required by the Straw worker protocol, and use separate Straw deployments for separate
trust boundaries.

Use `tls://` NATS endpoints outside an owned local network. The app accepts the same NATS authentication methods as the
official worker: a `.creds` file or username/password. Username/password values are stored in Keychain and passed to the
child worker only through named environment variables.

## Outbound traffic

The bundled official helper retains Straw's destination-policy enforcement, DNS rebinding defenses, target TLS
verification, reserved-header filtering, request deadlines, bounded framing, and canonical error sanitization. The app
does not replace those boundaries with `URLSession` execution.

The helper does not consult `HTTP_PROXY`, `HTTPS_PROXY`, or `NO_PROXY` for target execution. Provider proxy support is
not configurable in this desktop UI.

## Local exposure

The canonical helper exposes `/healthz`, `/readyz`, and `/metrics` on the configured health port and currently binds all
interfaces. These endpoints contain operational metadata but no request bodies or credentials. Restrict remote access
with the macOS firewall or host network policy. Avoid reusing a port occupied by another local service.

The app is not sandboxed because it must launch the bundled helper and may read an operator-selected NATS credentials
file. Generated files use directory mode `0700` and file mode `0600`.

The app launches the helper only through its bundled watchdog; there is no environment-variable helper override in the
packaged or development app. A parent-liveness pipe makes the watchdog drain the helper when the GUI exits unexpectedly,
and an exclusive lock prevents a replacement app instance from starting a second worker while that drain is underway.

## Logs and reports

The app keeps at most 250 helper log entries in memory and does not persist them. It additionally redacts the configured
NATS username and password from displayed lines. Do not add request headers, bodies, full URLs, signed receipt URLs, or
provider session values to desktop logs or crash reports.

## Helper supply chain

Packaging pins `straw-egress v0.3.0` and hard-codes the published SHA-256 digest for each Darwin architecture. Updating
the helper requires reviewing the Straw compatibility notes, changing both checksums in
`scripts/fetch-egress-helper.sh`, running `make check app`, and testing against the corresponding Control release.

Local bundles are ad-hoc signed. Public distribution must use Developer ID signing, hardened runtime as appropriate,
Apple notarization, and a release-channel integrity mechanism.

## Reporting

Do not open a public issue containing credentials, request data, or deployment details. Report a suspected vulnerability
privately to the repository owner with the affected version and a minimal redacted reproduction.
