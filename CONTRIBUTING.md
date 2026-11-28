# Contributing to Straw

Straw is a self-hosted egress proxy. This monorepo holds the server, its protocol, the
generated bindings, and the Go and Python SDKs; the root [README](README.md) maps every
project.

## Which path are you on?

- **End user** (routing your application's traffic): start with the manual at
  [`server/docs/public/index.md`](server/docs/public/index.md) — clone, `make dev`, first
  request.
- **Operator** (deploying and running Straw): read the
  [operations guide](server/docs/public/operations.md).
- **Developer** (contributing to Straw): read the
  [development and contribution guide](server/docs/public/development.md).

## Working agreement

- **Trunk-based development:** commit and push directly to `main`. Do not create feature
  branches or pull requests; pull requests remain an optional mechanism for out-of-tree
  changes.
- Run `make check` from the repository root before you commit.
- Add a `CHANGELOG.md` entry when public behavior changes, and keep `docs/public` current.
- Never edit generated files (`*.pb.go`, `*_pb2.py`, `*_pb2.pyi`). Change `proto/` and
  regenerate with `make generate`.
- Report vulnerabilities through [SECURITY.md](SECURITY.md), never a public issue.

The full working agreement — including the cross-project contract-change flow and the
release order — is in the [development and contribution guide](server/docs/public/development.md);
the root [agent guide](AGENTS.md) states it for agents, and
[COMPATIBILITY.md](COMPATIBILITY.md) is the canonical compatibility policy.
