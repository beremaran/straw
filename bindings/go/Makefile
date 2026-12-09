SOURCE_DIR ?= ../../proto

.PHONY: check generate

check:
	golangci-lint run --max-issues-per-linter 0 --max-same-issues 0
	go test ./...

generate:
	@tmp=$$(mktemp -d); trap 'rm -rf "$$tmp"' EXIT; \
	buf build "$(SOURCE_DIR)" --output "$$tmp/descriptor.binpb"; \
	protoc --descriptor_set_in="$$tmp/descriptor.binpb" --go_out=. --go_opt=paths=source_relative straw/v1/enums.proto straw/v1/control.proto straw/v1/straw.proto
	@mkdir -p straw/v1/testdata
	@cp "$(SOURCE_DIR)/conformance/fixtures/v1/envelope.json" "$(SOURCE_DIR)/conformance/fixtures/v1/streaming.json" straw/v1/testdata/
