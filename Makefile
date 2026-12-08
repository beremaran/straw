BINDINGS := bindings/go bindings/python
LIBRARIES := proto bindings/go bindings/python sdks/go sdks/python

.PHONY: generate check-generated no-comments file-length python-lint check-libraries published-deps-check check

generate:
	for b in $(BINDINGS); do $(MAKE) -C $$b generate || exit 1; done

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

no-comments:
	python3 scripts/check-no-comments.py

file-length:
	python3 scripts/check-file-length.py

check-libraries: check-generated no-comments file-length python-lint
	for p in $(LIBRARIES); do $(MAKE) -C $$p check || exit 1; done

published-deps-check:
	scripts/check-published-deps.sh

check: check-libraries
	$(MAKE) -C server check
