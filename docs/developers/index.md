# Developers

Your first success is a change of your own on `main`: the repository cloned, the pinned toolchain working, and your
commit pushed with the checks green.

## The path

1. **Clone.** `git clone https://git.kwilabs.net/straw/straw-monorepo.git` — the [setup
   section](development.md#set-up) walks through a first checkout.
2. **Toolchain.** The canonical pin is `.tool-versions` at the repository root (Go 1.26.5, uv, buf, protoc,
   golangci-lint, plus `.python-version` for Python). [Set up](development.md#set-up) covers installation,
   `pre-commit install`, and starting the local stack.
3. **Run the checks.** `make check` from the repository root is the standard gate before you push; the [verification
   strategy](test-strategy.md) states what each CI check proves.
4. **Make a first change.** The workflow is trunk-based: commit and push directly to `main`. The [trunk-based
   workflow](development.md#trunk-based-workflow) section lists the per-change rules and the check commands.
5. **Cross-project contract changes.** A change to `proto/` reaches every consumer in the same commit. Follow the
   [cross-project contract change flow](development.md#cross-project-contract-changes): edit the protocol,
   regenerate the bindings, commit them in the same commit, update [COMPATIBILITY.md](../../COMPATIBILITY.md) when
   support changes, and run the published-deps check before releasing.
6. **Release.** Push a `<project-path>/v<version>` tag on `main`, in the order `bindings/*`, then `sdks/*`, then
   `server`. See [Releases](development.md#releases) and the [root release
   guide](../../README.md#releases).

## Recorded decisions and reference pages

- [ADR 0001: one deployment is one trust boundary](decisions/0001-deployment-trust-boundary.md)
- [ADR 0002: NATS is the only required service](decisions/0002-required-and-optional-services.md)
- [ADR 0003: ordered headers and bounded protocol streams](decisions/0003-protocol-and-stream-invariants.md)
- [ADR 0004: JetStream runtime state and receipt verification](decisions/0004-runtime-state-and-receipts.md)
- [Verification strategy](test-strategy.md) — CI jobs and manual checks
- [Documentation policy](documentation-policy.md) — reporting documentation issues and the analytics policy
