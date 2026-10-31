SOURCE_DIR ?= ../../proto

.PHONY: check generate

check:
	golangci-lint run --max-issues-per-linter 0 --max-same-issues 0
	go test ./...

generate:
	buf generate "$(SOURCE_DIR)" --template buf.gen.yaml
