.PHONY: help helper dev build test check app run clean

help: ## Show maintained commands.
	@awk 'BEGIN {FS = ":.*## "} /^[a-zA-Z0-9_.-]+:.*## / {printf "%-12s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

helper: ## Download and verify the helper for this Mac.
	./scripts/fetch-egress-helper.sh "$$(uname -m)" .build/helper/straw-egress

dev: helper ## Run the menu-bar app from SwiftPM.
	swift build --product StrawEgressWatchdog
	swift run StrawEgressDesktop

build: ## Build the native Swift executable.
	swift build

test: ## Run unit tests.
	swift test

check: ## Run the local verification gate.
	bash -n scripts/*.sh
	swift format lint --recursive Sources Tests Package.swift
	swift test
	swift build --product StrawEgressWatchdog
	./scripts/test-watchdog.sh "$$(swift build --show-bin-path)/StrawEgressWatchdog"
	swift build -c release

app: ## Build an ad-hoc-signed universal .app bundle.
	./scripts/build-app.sh

run: app ## Build and open the packaged app.
	open "dist/Straw Egress.app"

clean: ## Remove generated build products.
	rm -rf .build dist
