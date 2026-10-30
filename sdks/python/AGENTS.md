# Repository Guidelines

## Project Structure & Module Organization

- `straw/` contains the installable SDK package. `straw/client.py` implements the REST client; `straw/egress/` contains the Egress runtime, protocol helpers, and NATS wire client.
- `tests/` contains `unittest` suites matching the implementation areas, including client, protocol, runtime, and NATS behavior.
- `pyproject.toml` defines package metadata and the exact `straw-protos` dependency. The monorepo's root `uv.lock` records the frozen environment, and `Makefile` provides the standard verification target.
- Keep this package independent of `server/`; do not copy generated protobuf bindings or protocol-signing helpers here.

## Build, Test, and Development Commands

```sh
uv sync --frozen                              # Install the locked development environment
uv run --frozen python -m unittest discover tests  # Run all tests
uv build --no-sources                         # Build the distribution without local sources
make check                                    # Run tests and build (canonical pre-PR check)
```

Use Python 3.9 or newer. Run commands from this directory. The workspace builds against `../../bindings/python`. Pin `straw-protos` only to a version that is already released.

## Coding Style & Naming Conventions

Use four-space indentation, standard-library-first imports, and clear type annotations where they improve public API clarity. Follow Python naming conventions: `snake_case` for functions, methods, and variables; `PascalCase` for classes; and `UPPER_SNAKE_CASE` for constants. Keep public behavior minimal and compatible with the documented API. Avoid introducing runtime dependencies without updating `pyproject.toml` and `uv.lock`.

## Testing Guidelines

Tests use Python’s built-in `unittest` framework. Name files `test_<area>.py`, test classes descriptively, and test methods `test_<behavior>`. Preserve protocol framing, serialization, error handling, and concurrency coverage when changing those areas. Add regression tests for every bug fix; `make check` must pass before submitting changes.

## Commit & Pull Request Guidelines

Use short, imperative commit subjects, consistent with history (for example, `Restore per-request routing hints`). Keep commits focused and reference an issue when applicable. Pull requests should explain the behavior change, identify affected modules, include test evidence (normally `make check`), and call out compatibility or protocol changes. Report vulnerabilities through the root `SECURITY.md`, never through a public issue.
