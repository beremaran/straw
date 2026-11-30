.PHONY: help check diagnostic-bundle-external examples-check fuzz-smoke public-surface-check race scripts-check test lint production-deploy-check dev down

help: ## List maintained developer commands.
	@awk 'BEGIN {FS = ":.*## "} /^[a-zA-Z0-9_.-]+:.*## / {printf "%-24s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

test:
	go test ./...

lint:
	golangci-lint run --max-issues-per-linter 0 --max-same-issues 0

production-deploy-check:
	./deploy/production/check-compose.sh

public-surface-check: ## Ensure the public surface and the normative docs agree in both directions.
	./scripts/verify-public-surface.py

examples-check: ## Compile and syntax-check maintained examples.
	go test ./examples/go
	uv run --project ../sdks/python --frozen python -m py_compile ../sdks/python/examples/request.py

# bash -n with multiple operands checks only the first file, so loop over the
# glob list. examples/ has no top-level scripts; the maintained ones live one
# level down. A glob that matches nothing is a stale list, so fail on it.
scripts-check: ## Syntax-check every maintained script entry point and run the public-surface check tests.
	set -e; for script in scripts/*.sh deploy/local/scripts/*.sh examples/*/*.sh; do \
		[ -f "$$script" ] || { echo "scripts-check: no such script: $$script" >&2; exit 1; }; \
		bash -n "$$script"; \
	done
	sh -n deploy/production/check-compose.sh
	set -e; for script in scripts/*.py; do python3 -m py_compile "$$script"; done
	python3 scripts/verify_public_surface_test.py

race: ## Run the supported Go suite with the race detector.
	go test -race ./...

fuzz-smoke: ## Run bounded parser/state-machine fuzz targets.
	go test ./internal/config -run '^$$' -fuzz FuzzConfigJSON -fuzztime=3s
	go test ./internal/control -run '^$$' -fuzz FuzzValidateRequest -fuzztime=3s
	go test ./internal/egress -run '^$$' -fuzz FuzzDestinationParsers -fuzztime=3s
	go test ./internal/objectstore -run '^$$' -fuzz FuzzDecodeS3List -fuzztime=3s
	go test ./internal/receipt -run '^$$' -fuzz FuzzDecodeReceiptRecord -fuzztime=3s

diagnostic-bundle: ## Print an allowlisted, shareable local diagnostic summary.
	./scripts/collect-diagnostics.sh

check: test lint public-surface-check examples-check scripts-check ## Run the server validation suite.

dev: ## Build and start the default local Compose stack.
	@./deploy/local/scripts/dev-up.sh

down: ## Stop the default local Compose stack.
	docker compose -f deploy/local/docker-compose.yml down
