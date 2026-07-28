.PHONY: check

check:
	swift format lint --recursive Package.swift Sources Tests
	swift test
	swift build -c release
