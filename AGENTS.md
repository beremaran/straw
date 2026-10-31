# Agent guide

This monorepo holds the Straw egress proxy (`server/`), its protocol (`proto/`), generated bindings
(`bindings/go`, `bindings/python`), SDKs (`sdks/go`, `sdks/python`), and tools (`tools/harvester`,
`tools/playwright_stealth`). Each project keeps its own README and `Makefile`. Protocol and binding release history
lives in `proto/CHANGELOG.md`; other projects keep their own changelogs. Read the project's `AGENTS.md` when it has one.

## How projects connect

- Go modules live at `git.kwilabs.net/straw/straw-monorepo/<dir>`. `go.work` builds them from this checkout.
- Python projects form one uv workspace in the root `pyproject.toml` with one `uv.lock` and one `.venv`.
  `tools/playwright_stealth` stays outside it and uses Poetry.
- A change to `proto/` reaches every consumer in the same commit. Run `make generate`, then commit the regenerated
  bindings.
- `go.mod` and `pyproject.toml` pin the released version of each in-repo dependency. Bump a pin only to a version that
  is already tagged. `make published-deps-check` builds each package against its pins outside the workspace.

## Commands

```sh
make generate            # regenerate bindings from proto/
make check               # bindings drift, proto, bindings, SDKs, server
make check-libraries     # the same without server
make -C <project> check  # one project
```

Tool versions live in `.tool-versions` and `.python-version`. Lint rules for every Go module live in the root
`.golangci.yml`. Ruff formats and lints the workspace Python code. Its version is in `uv.lock` and its config is in the
root `pyproject.toml`. Run `uv run ruff format .` before you commit Python changes.

## Releases

Tag `<project-path>/v<version>` on `main`. Release `bindings/*`, then `sdks/*`, then `server`. See the root
`README.md`.

## Working agreement

- Keep a change inside one project unless it changes a contract between projects.
- Never edit generated files (`*.pb.go`, `*_pb2.py`, `*_pb2.pyi`). Change `proto/` and regenerate.
- Never use `git commit --no-verify`, lint suppressions, or `.golangci.yml` changes to evade findings.
- Report vulnerabilities through `SECURITY.md`, never a public issue.
