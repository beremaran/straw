# Install a release

The checked-in Compose files build Control and Egress from source. Use this page when installing a published release
from the Forgejo package registry at `git.kwilabs.net`.

## Choose an artifact

The release workflow publishes:

| Artifact | Platforms or contents |
| --- | --- |
| `straw-control_<os>_<arch>` | Control binary for `linux` or `darwin`, `amd64` or `arm64` |
| `straw-egress_<os>_<arch>` | Official Egress worker for the same four target combinations |
| `straw-straw_<os>_<arch>` | Public CLI for the same four target combinations |
| `SHA256SUMS` | SHA-256 checksums for the release files |
| `straw.cdx.json` | Go dependency SBOM; the release also includes module and license inventories |
| `git.kwilabs.net/straw/straw-control:<version>` | Multi-architecture Control image for `linux/amd64` and `linux/arm64` |
| `git.kwilabs.net/straw/straw-egress:<version>` | Multi-architecture Egress image for `linux/amd64` and `linux/arm64` |

The release tag is `server/vX.Y.Z`; the image tag uses the semantic version produced by the release workflow. Production
rollbacks should use a verified image digest or an exact binary checksum, not a moving tag.

## Download and verify a binary

Set the release version and target before downloading. Binaries live in the generic package `straw` under the release version:

```sh
version=0.1.0
os=linux
arch=amd64
asset="straw-control_${os}_${arch}"
base="https://git.kwilabs.net/api/packages/straw/generic/straw/${version}"

curl -fLO "${base}/${asset}"
curl -fLO "${base}/SHA256SUMS"

if command -v sha256sum >/dev/null 2>&1; then
  sha256sum --ignore-missing -c SHA256SUMS
else
  shasum -a 256 -c SHA256SUMS
fi

chmod +x "${asset}"
./"${asset}" -help
```

Download `straw-egress_${os}_${arch}` and `straw-straw_${os}_${arch}` in the same way when the deployment needs the
official worker or CLI. Keep the checksum file with the deployment record.

Releases carry checksums and an SBOM, but no build-provenance attestation or image signature.

## Pull and verify an image

Use the semver tag to inspect a release, then record and deploy the immutable digest:

```sh
version=0.1.0
image="git.kwilabs.net/straw/straw-control:${version}"

docker pull "$image"
digest=$(docker image inspect --format '{{index .RepoDigests 0}}' "$image")
printf 'record this digest: %s\n' "$digest"
docker pull "$digest"
```

Repeat the pull for `straw-egress`. Adapt `deploy/production/compose.yml` to use the verified
`image:` references instead of its source `build:` blocks; keep the configuration, NATS, and optional profile guidance
from [Deployment](operations.md).

## First run and upgrades

The default deployment needs NATS, one Control, and one or more Egress workers. Set a request token, send it as
`Authorization: Bearer <token>`, and keep the Control API behind a trusted reverse proxy or network policy. Use
[Configuration](configuration.md) for static JSON and [Deployment](operations.md) for optional profiles.

For upgrades, verify the artifacts and back up JetStream or receipt state when those profiles are enabled. Follow the
[compatibility matrix](../../../COMPATIBILITY.md) for supported combinations. Follow the upgrade, rollback, backup, and
recovery steps in [Operations](operations.md).

## Release a project

Push a `<project-path>/v<version>` tag on `main`. Follow the root
[release instructions](../../../README.md#releases). Operators installing a published build use the steps above.

## Release checklist

Before promoting a release, verify each advertised claim against its normative reference and executable evidence:

- run the project checks and `make clean-room-check`;
- verify the quickstart request and expected response;
- run smoke tests and failure drills for every advertised optional profile on owned infrastructure;
- check the request, admin, receipt, CLI, configuration, metrics, error, and compatibility references;
- review the threat model and run `make license-check`;
- verify binaries, checksums, SBOM, license notices, and multi-architecture images;
- review upgrade, rollback, backup, recovery, diagnostics, and support instructions;
- download published binaries, verify checksums, pull images by digest, and run request and enabled-profile smoke tests.

Record an exception with its owner, affected claim, compensating warning, expiry, and issue. Do not waive a missing
dependency declaration, credential exposure, unverified artifact, or broken default quickstart.
