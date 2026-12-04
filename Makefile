BINDINGS := bindings/go bindings/python
LIBRARIES := proto bindings/go bindings/python sdks/go sdks/python

.PHONY: generate check-generated python-lint docs-links check-libraries published-deps-check check-changelog-tags check-compat-matrix check

generate:
	for b in $(BINDINGS); do $(MAKE) -C $$b generate || exit 1; done

# check-generated regenerates the bindings and fails if anything under the
# bindings modules differs from HEAD (modified, deleted, or untracked). The
# generated set is a consequence of running generation rather than a maintained
# file list: adding a .proto extends it automatically, and a protoc output that
# collides with a hand-written file surfaces as a modified path. After a proto
# change, commit the regenerated bindings first, then run make check.
check-generated: generate
	@dirty=$$(git status --porcelain -- $(BINDINGS)); \
	if [ -n "$$dirty" ]; then \
		echo "check-generated: bindings differ from HEAD after regeneration:"; \
		printf '%s\n' "$$dirty"; \
		echo "Commit the regenerated bindings (make generate) first, then re-run."; \
		exit 1; \
	fi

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

# check-compat-matrix verifies the machine-checkable supported-matrix claims in COMPATIBILITY.md:
# the sdks/go -> bindings/go pin against the canonical release line, and the Python binding/SDK
# version agreement. A pin lagging the canonical line is reported as a visible finding.
check-compat-matrix:
	scripts/check-compat-matrix.sh

# glossary-check enforces GLOSSARY.md's avoid-list vocabulary in Go identifier form under
# server/ and sdks/go/. The unittest run includes a live-tree consistency test, so the target
# is green only while the current tree passes.
glossary-check:
	python3 scripts/check_glossary_vocab_test.py

check-libraries: check-generated python-lint docs-links check-compat-matrix glossary-check
	for p in $(LIBRARIES); do $(MAKE) -C $$p check || exit 1; done

published-deps-check:
	scripts/check-published-deps.sh

check: check-libraries
	$(MAKE) -C server check
