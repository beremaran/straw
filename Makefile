BINDINGS := bindings/go bindings/python
LIBRARIES := proto bindings/go bindings/python sdks/go sdks/python

.PHONY: generate check-generated python-lint docs-links check-libraries published-deps-check check-changelog-tags check-compat-matrix check

generate:
	for b in $(BINDINGS); do $(MAKE) -C $$b generate || exit 1; done

# check-generated runs make generate and fails only on changes that generation
# itself produces: a tracked path under the bindings modules whose content
# generate changed, or a path generate created that was not there before. It
# snapshots the worktree before generating (git stash create captures staged
# and unstaged changes alike; an empty result on a clean tree falls back to
# HEAD) and diffs against that snapshot, so hand-edits under bindings/ no
# longer false-positive. The generated set is still a consequence of running
# generation rather than a maintained file list: adding a .proto extends it
# automatically, and a protoc output that collides with a hand-written file
# surfaces as a modified path. After a proto change, commit the regenerated
# bindings first, then run make check.
check-generated:
	@before=$$(git stash create 2>/dev/null); \
	before=$${before:-HEAD}; \
	pre_untracked=$$(git ls-files --others --exclude-standard -- $(BINDINGS)); \
	$(MAKE) generate || exit 1; \
	drift=$$( { git diff --name-only "$$before" -- $(BINDINGS); \
		git ls-files --others --exclude-standard -- $(BINDINGS) | while IFS= read -r f; do \
			printf '%s\n' "$$pre_untracked" | grep -qxF -- "$$f" || printf '%s\n' "$$f"; \
		done; } | LC_ALL=C sort -u | sed '/^$$/d'); \
	if [ -n "$$drift" ]; then \
		echo "check-generated: make generate produced changes under the bindings modules:"; \
		printf '%s\n' "$$drift"; \
		echo "Commit the regenerated bindings (make generate) first, then re-run."; \
		exit 1; \
	fi

python-lint:
	uv run --frozen ruff format --check .
	uv run --frozen ruff check .

docs-links:
	scripts/check-doc-links.sh

# check-changelog-tags verifies that every release-convention tag has a matching
# version heading in the project's section of the consolidated root CHANGELOG.md.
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

check-libraries: check-generated python-lint docs-links check-compat-matrix check-changelog-tags glossary-check
	for p in $(LIBRARIES); do $(MAKE) -C $$p check || exit 1; done

published-deps-check:
	scripts/check-published-deps.sh

check: check-libraries
	$(MAKE) -C server check
