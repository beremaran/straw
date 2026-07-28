.PHONY: check format test build

check: format test build

format:
	swift format lint --recursive Package.swift Sources Tests

test:
	swift test

build:
	swift build -c release
