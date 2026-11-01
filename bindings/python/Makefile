SOURCE_DIR ?= ../../proto

.PHONY: check generate

check:
	uv run --frozen python -m unittest discover tests
	uv build --no-sources

generate:
	@tmp=$$(mktemp -d); trap 'rm -rf "$$tmp"' EXIT; \
	buf build "$(SOURCE_DIR)" --output "$$tmp/descriptor.binpb"; \
	protoc --descriptor_set_in="$$tmp/descriptor.binpb" --python_out=straw_protos --pyi_out=straw_protos straw/v1/straw.proto
