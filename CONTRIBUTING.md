# Contributing to Straw

Thanks for your interest in improving Straw. This monorepo holds the server,
its protocol, the generated bindings, and the Go and Python SDKs; the root
[README](README.md) maps every project.

## Before you start

- Read the [code of conduct](CODE_OF_CONDUCT.md); it applies everywhere.
- Search [existing issues](https://github.com/beremaran/straw/issues) before
  opening a new one, and describe the problem you are actually hitting.
- Report security vulnerabilities through
  [SECURITY.md](SECURITY.md), never a public issue.

## Working agreement

- **Trunk-based development.** Commit and push directly to `main`. Do not
  create feature branches or pull requests for ordinary changes; pull requests
  stay available for out-of-tree work that needs review first.
- **Keep the tree green.** Run `make check` from the repository root before you
  commit. It covers generated-code drift, the no-comments and file-length
  guards, linting, and tests for every library and the server.
- **Regenerate, do not hand-edit.** Never edit generated files (`*.pb.go`,
  `*_pb2.py`, `*_pb2.pyi`). Change `proto/` and run `make generate`; commit the
  regenerated Go output with the change that required it. Python bindings are
  generated in CI only and are not committed or published.
- **One concern per commit.** Small, focused commits keep the history readable
  and bisectable.
- **Note public changes.** Add a `CHANGELOG.md` entry whenever public behavior,
  the protocol, or a published API changes.

## Setting up

The toolchain is pinned in `.tool-versions`. Install the pinned set with
`scripts/ci/install-tools.sh`, then:

```sh
make check                          # everything, the same gate CI runs
make -C server dev                  # local stack: control, egress, NATS
```

Useful entry points:

- `make generate` — regenerate bindings after editing `proto/`.
- `make check-generated` — fail if committed generated output is stale.
- `make -C server test` / `make -C server race` — server tests, with and
  without the race detector.
- `make -C server fuzz-smoke` — short fuzz runs over the config, request
  validation, and destination parsers.

## Pull requests

When you do open a pull request, fill in the template, keep it to a single
concern, and make sure CI is green. A concise description of the problem and
the approach helps reviewers more than a list of commits.

## License

By contributing, you agree that your contributions are licensed under the
[MIT License](LICENSE) that covers this project.