SOURCE_DIR ?= ../../proto

.PHONY: check generate

check: generate
	uv run --frozen python -m unittest discover tests

generate:
	@rm -f straw_protos/straw/v1/*_pb2.py straw_protos/straw/v1/*_pb2.pyi; \
	tmp=$$(mktemp -d); trap 'rm -rf "$$tmp"' EXIT; \
	buf build "$(SOURCE_DIR)" --output "$$tmp/descriptor.binpb"; \
	protoc --descriptor_set_in="$$tmp/descriptor.binpb" --python_out=straw_protos --pyi_out=straw_protos \
	straw/v1/enums.proto straw/v1/control.proto straw/v1/straw.proto \
	&& find straw_protos -name '*_pb2.py*' -exec perl -pi -e 's/^from straw\.v1 import/from straw_protos.straw.v1 import/' {} +
