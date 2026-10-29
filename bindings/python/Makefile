SOURCE_DIR ?= ../../proto

.PHONY: check generate

check:
	uv run --frozen python -m unittest discover tests
	uv build --no-sources

generate:
	buf generate "$(SOURCE_DIR)" --template buf.gen.yaml
