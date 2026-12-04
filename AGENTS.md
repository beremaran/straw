# Agent guide

This monorepo holds the Straw egress proxy (`server/`), its protocol (`proto/`), generated bindings
(`bindings/go`, `bindings/python`), and SDKs (`sdks/go`, `sdks/python`). Each project keeps its own README and
`Makefile`. Protocol and binding release history lives in `proto/CHANGELOG.md`; other projects keep their own
changelogs. Read the project's `AGENTS.md` when it has one.

## How projects connect

- Go modules live at `git.kwilabs.net/straw/straw-monorepo/<dir>`. The server resolves in-repo Go modules through
  `go.work`; its Docker and release builds use the repository root as their workspace. Public Go SDKs keep tagged
  dependency pins.
- Python projects form one uv workspace in the root `pyproject.toml` with one `uv.lock` and one `.venv`.
- `COMPATIBILITY.md` is the canonical cross-project wire, SDK, and runtime compatibility policy.
- A change to `proto/` reaches every consumer in the same commit. Run `make generate`, then commit the regenerated
  bindings.
- Public SDK manifests pin released versions of their in-repo dependencies. `make published-deps-check` builds the
  SDKs against those pins outside the workspace. The server uses the in-repo Go workspace directly and has no
  released-version pins for in-repo Go modules.

## Commands

```sh
make generate            # regenerate bindings from proto/
make check               # bindings drift, proto, bindings, SDKs, server
make check-libraries     # the same without server
make -C <project> check  # one project
```

Tool versions live in `.tool-versions` and `.python-version`. Lint rules for every Go module live in the root
`.golangci.yml`. Run `pre-commit install` once per checkout so the format and docs-links hooks (`.pre-commit-config.yaml`)
run on every commit. Ruff formats and lints the workspace Python code. Its version is in `uv.lock` and its config is in the
root `pyproject.toml`. Run `uv run ruff format .` before you commit Python changes.

## Releases

Tag `<project-path>/v<version>` on `main`. Release `bindings/*`, then `sdks/*`, then `server`. See the root
`README.md`.

## Working agreement

- Keep a change inside one project unless it changes a contract between projects.
- Use trunk-based development: commit and push directly to `main`. Do not create feature branches or pull requests.
- Never edit generated files (`*.pb.go`, `*_pb2.py`, `*_pb2.pyi`). Change `proto/` and regenerate.
- Never use `git commit --no-verify`, lint suppressions, or `.golangci.yml` changes to evade findings.
- Report vulnerabilities through `SECURITY.md`, never a public issue.

## Agent skills

### Issue tracker

Issues live on Forgejo (`straw/straw-monorepo` at git.kwilabs.net), driven by the `fj` CLI; labels go through the Forgejo REST API. See `docs/agents/issue-tracker.md`.

### Triage labels

The five canonical triage roles, each label string equal to its name. See `docs/agents/triage-labels.md`.

### Domain docs

Single-context: one `GLOSSARY.md` and `docs/adr/` at the repo root. See `docs/agents/domain.md`.
