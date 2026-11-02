.PHONY: check

check:
	uv run --frozen python -m unittest discover tests
	uv run --frozen python -m py_compile examples/request.py
	uv build --no-sources
