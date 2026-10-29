SOURCE_DIR ?= ../../proto

.PHONY: check generate

check:
	test -z "$$(gofmt -l $$(find . -name '*.go'))"
	go test ./...

generate:
	buf generate "$(SOURCE_DIR)" --template buf.gen.yaml
