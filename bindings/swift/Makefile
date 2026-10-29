SOURCE_DIR ?= ../../proto

.PHONY: check generate

check:
	swift format lint --recursive Package.swift Sources Tests
	swift test
	swift build -c release

generate:
	buf generate "$(SOURCE_DIR)" --template buf.gen.yaml
