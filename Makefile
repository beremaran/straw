BINDINGS := bindings/go bindings/python
LIBRARIES := proto bindings/go bindings/python sdks/go sdks/python

.PHONY: generate check-generated toolchain-check python-lint check-libraries published-deps-check check

generate:
	for b in $(BINDINGS); do $(MAKE) -C $$b generate || exit 1; done

check-generated: generate
	git diff --exit-code -- $(BINDINGS)
	test -z "$$(git status --porcelain -- $(BINDINGS))"
	for p in bindings/go bindings/python server; do diff -r proto/conformance/fixtures $$p/conformance/fixtures || exit 1; done

toolchain-check:
	scripts/check-toolchain.sh

python-lint:
	uv run --frozen ruff format --check .
	uv run --frozen ruff check .

check-libraries: check-generated toolchain-check python-lint
	for p in $(LIBRARIES); do $(MAKE) -C $$p check || exit 1; done

published-deps-check:
	scripts/check-published-deps.sh

check: check-libraries
	$(MAKE) -C server check
