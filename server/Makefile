FUZZTIME ?= 30s

.PHONY: help check diagnostic-bundle-external examples-check fuzz-smoke race scripts-check test lint production-deploy-check dev down

help:
	@awk 'BEGIN {FS = ":.*## "} /^[a-zA-Z0-9_.-]+:.*## / {printf "%-24s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

test:
	go test ./...

lint:
	golangci-lint run --max-issues-per-linter 0 --max-same-issues 0

production-deploy-check:
	./deploy/production/check-compose.sh

examples-check:
	go test ./examples/go
	uv run --project ../sdks/python --frozen python -m py_compile ../sdks/python/examples/request.py

scripts-check:
	set -e; for script in scripts/*.sh deploy/local/scripts/*.sh examples/*/*.sh; do \
		[ -f "$$script" ] || { echo "scripts-check: no such script: $$script" >&2; exit 1; }; \
		bash -n "$$script"; \
	done
	sh -n deploy/production/check-compose.sh

race:
	go test -race ./...

fuzz-smoke:
	go test ./internal/config -run '^$$' -fuzz FuzzConfigJSON -fuzztime=$(FUZZTIME)
	go test ./internal/control -run '^$$' -fuzz FuzzValidateRequest -fuzztime=$(FUZZTIME)
	go test ./internal/egress -run '^$$' -fuzz FuzzDestinationParsers -fuzztime=$(FUZZTIME)
	go test ./internal/objectstore -run '^$$' -fuzz FuzzDecodeS3List -fuzztime=$(FUZZTIME)
	go test ./internal/receipt -run '^$$' -fuzz FuzzDecodeReceiptRecord -fuzztime=$(FUZZTIME)

diagnostic-bundle:
	./scripts/collect-diagnostics.sh

check: test lint examples-check scripts-check

dev:
	@./deploy/local/scripts/dev-up.sh

down:
	docker compose -f deploy/local/docker-compose.yml down
