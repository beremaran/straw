# Contributing to Straw

Straw is a self-hosted egress proxy. This monorepo holds the server, its protocol, the
generated bindings, and the Go and Python SDKs; the root [README](README.md) maps every
project.

## Working agreement

- **Trunk-based development:** commit and push directly to `main`. Do not create feature
  branches or pull requests; pull requests remain an optional mechanism for out-of-tree
  changes.
- Run `make check` from the repository root before you commit.
- Add a `CHANGELOG.md` entry when public behavior changes.
- Never edit generated files (`*.pb.go`, `*_pb2.py`, `*_pb2.pyi`). Change `proto/` and
  regenerate with `make generate`.
- Report vulnerabilities through [SECURITY.md](SECURITY.md), never a public issue.

The root [agent guide](AGENTS.md) states the working agreement — including the cross-project
contract-change flow and the release order — for agents, and
[COMPATIBILITY.md](COMPATIBILITY.md) is the canonical compatibility policy.
