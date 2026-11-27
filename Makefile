BINDINGS := bindings/go bindings/python
GENERATED_BINDINGS := \
	bindings/go/straw/v1/straw.pb.go \
	bindings/python/straw_protos/straw/v1/straw_pb2.py \
	bindings/python/straw_protos/straw/v1/straw_pb2.pyi
LIBRARIES := proto bindings/go bindings/python sdks/go sdks/python

.PHONY: generate check-generated python-lint docs-links check-libraries published-deps-check check

generate:
	for b in $(BINDINGS); do $(MAKE) -C $$b generate || exit 1; done

# check-generated compares regenerated bindings against HEAD (committed state).
# After a proto change, commit the regenerated bindings first, then run make check.
check-generated: generate
	git diff --exit-code -- $(GENERATED_BINDINGS) || { echo "check-generated: generated bindings differ from HEAD. Commit the regenerated bindings (make generate) first, then re-run."; exit 1; }
	test -z "$$(git status --porcelain -- $(GENERATED_BINDINGS))"

python-lint:
	uv run --frozen ruff format --check .
	uv run --frozen ruff check .

docs-links:
	scripts/check-doc-links.sh

check-libraries: check-generated python-lint docs-links
	for p in $(LIBRARIES); do $(MAKE) -C $$p check || exit 1; done

published-deps-check:
	scripts/check-published-deps.sh

check: check-libraries
	$(MAKE) -C server check
