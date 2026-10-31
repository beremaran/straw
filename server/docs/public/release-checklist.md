# Release checklist

A release may be promoted only when each advertised claim has both a normative reference and executable evidence.

- Source checkout: `make clean-room-check`, which resolves dependencies without credentials or custom Git configuration; licenses and compatibility matrix.
- Core request path: quickstart request and `make check`; expected status and body verified.
- Optional profiles: runtime administration, receipt, and HA smoke tests and failure drills on owned infrastructure.
- Contracts: Request, Admin, Receipt, CLI, configuration, metrics, errors, and compatibility references pass drift checks.
- Security: threat-model invariant tests and a green `make license-check`.
- Artifacts: release workflow produces binaries, checksums, an SBOM, license notices, and multi-architecture images.
- Operations: upgrade and rollback, backup and restore, hardening, diagnostics, and support routes reviewed.
- Post-publish: download binaries, verify checksums, pull images by digest, and run request and profile smoke tests.

Exceptions must name an owner, affected claim, compensating warning, expiry, and issue. No exception may hide a
dependency, credential exposure, an unverified artifact, or a broken default quickstart.
