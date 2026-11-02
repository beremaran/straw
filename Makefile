BINDINGS := bindings/go bindings/python
GENERATED_BINDINGS := \
	bindings/go/straw/v1/straw.pb.go \
	bindings/python/straw_protos/straw/v1/straw_pb2.py \
	bindings/python/straw_protos/straw/v1/straw_pb2.pyi
LIBRARIES := proto bindings/go bindings/python sdks/go sdks/python

.PHONY: generate check-generated python-lint check-libraries published-deps-check check

generate:
	for b in $(BINDINGS); do $(MAKE) -C $$b generate || exit 1; done

check-generated: generate
	git diff --exit-code -- $(GENERATED_BINDINGS)
	test -z "$$(git status --porcelain -- $(GENERATED_BINDINGS))"
	for p in bindings/go bindings/python server; do diff -r proto/conformance/fixtures $$p/conformance/fixtures || exit 1; done

python-lint:
	uv run --frozen ruff format --check .
	uv run --frozen ruff check .

check-libraries: check-generated python-lint
	for p in $(LIBRARIES); do $(MAKE) -C $$p check || exit 1; done

published-deps-check:
	scripts/check-published-deps.sh

check: check-libraries
	$(MAKE) -C server check
