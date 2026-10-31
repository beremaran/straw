# Verification strategy

Coverage is diagnostic; release confidence comes from matching each risk to the layer capable of proving it.

| Claim/risk | Evidence | Local command | Remote gate |
| --- | --- | --- | --- |
| Validation, state, errors | Go/Python unit and table tests | `make test test-python` | CI |
| Concurrency/cancellation | Race-enabled package suite | `make race` | scheduled/release |
| Bounded parser/state robustness | config/snapshot, request, DNS/URL/prefix, envelope/frame, S3 XML, and receipt-record fuzz targets | `make fuzz-smoke` | scheduled fuzz workflow |
| Protocol compatibility | Versioned manifest and cross-repository consumers | `make conformance` | compatibility |
| Public dependency graph | Empty private-module settings and exact tags | `make clean-room-check` | CI |
| Package direction | `go list` direct-import allowlist and pin assertions | `make dependency-check` | CI |
| Secret residue | Tracked-tree credential pattern scan | `make security-check` | CI |
| Production Compose configurations | Docker Compose validates each supported configuration | `make production-deploy-check` | CI |
| Maintained examples | Go and Python examples compile | `make examples-check` | CI |
| Documentation contracts | Markdown structure, links, and source-surface coverage | `make docs-check` | CI |
| Supply chain | Go license inventory and intended image-content assertions | `make license-check image-content-check` | manual |
| Published artifacts | checksum plus pull-by-digest request smoke | release procedure | release workflow |

Preserve logs, Compose state summaries, and sanitized failure artifacts. Never preserve request URLs, headers, bodies,
tokens, or signed receipt URLs. Fuzz targets must be bounded and seeded by conformance fixtures or prior failures;
parsers, URLs/headers, DNS, envelopes, object metadata, receipt records, and frame sequences are priority surfaces.
