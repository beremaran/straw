BINDINGS := bindings/go bindings/python
GENERATED_BINDINGS := \
	bindings/go/straw/v1/straw.pb.go \
	bindings/python/straw_protos/straw/v1/straw_pb2.py \
	bindings/python/straw_protos/straw/v1/straw_pb2.pyi
LIBRARIES := proto bindings/go bindings/python sdks/go sdks/python

.PHONY: generate check-generated python-lint docs-links check-libraries published-deps-check check-changelog-tags check-compat-matrix check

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

# check-changelog-tags reports release-convention tags missing a matching
# `## v<version>` heading in the project CHANGELOG.md. It is intentionally NOT
# wired into check-libraries/check: today it reports the (real, unresolved)
# sdks/python v0.2.1 gap, so those chains stay green until it is resolved.
check-changelog-tags:
	scripts/check-changelog-tags.sh

# check-compat-matrix verifies the machine-checkable supported-matrix claims in COMPATIBILITY.md.
# It is intentionally NOT wired into check-libraries/check: today it reports the (expected)
# K4 pin lag on sdks/go -> bindings/go (pin v0.5.0 vs canonical v0.5.1, bump pending in B21),
# and those chains stay green until that bump lands.
check-compat-matrix:
	scripts/check-compat-matrix.sh

check-libraries: check-generated python-lint docs-links
	for p in $(LIBRARIES); do $(MAKE) -C $$p check || exit 1; done

published-deps-check:
	scripts/check-published-deps.sh

check: check-libraries
	$(MAKE) -C server check
