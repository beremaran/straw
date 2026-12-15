BINDINGS := bindings/go bindings/python
LIBRARIES := proto bindings/go bindings/python sdks/go sdks/python
PROFILE_CATALOG := server/internal/egress/profilecatalog

.PHONY: generate check-generated profilecatalog no-comments file-length shell-lint python-lint lock-check check-libraries published-deps-check check

generate:
	for b in $(BINDINGS); do $(MAKE) -C $$b generate || exit 1; done
	$(MAKE) profilecatalog

profilecatalog:
	cd server && go run ./cmd/profilecatalog generate -data internal/egress/profilecatalog/data -out internal/egress/profilecatalog

check-generated:
	@before=$$(git stash create 2>/dev/null); \
	before=$${before:-HEAD}; \
	pre_untracked=$$(git ls-files --others --exclude-standard -- $(BINDINGS) $(PROFILE_CATALOG)); \
	$(MAKE) generate || exit 1; \
	drift=$$( { git diff --name-only "$$before" -- $(BINDINGS) $(PROFILE_CATALOG); \
		git ls-files --others --exclude-standard -- $(BINDINGS) $(PROFILE_CATALOG) | while IFS= read -r f; do \
			printf '%s\n' "$$pre_untracked" | grep -qxF -- "$$f" || printf '%s\n' "$$f"; \
		done; } | LC_ALL=C sort -u | sed '/^$$/d'); \
	if [ -n "$$drift" ]; then \
		echo "check-generated: make generate produced changes under the generated output:"; \
		printf '%s\n' "$$drift"; \
		echo "Commit the regenerated output (make generate) first, then re-run."; \
		exit 1; \
	fi

python-lint:
	uv run --frozen ruff format --check .
	uv run --frozen ruff check .

lock-check:
	uv lock --check

no-comments:
	python3 scripts/check-no-comments.py

file-length:
	python3 scripts/check-file-length.py

shell-lint:
	git ls-files -z '*.sh' | xargs -0 shellcheck -x -P SCRIPTDIR

check-libraries: check-generated no-comments file-length shell-lint python-lint lock-check
	for p in $(LIBRARIES); do $(MAKE) -C $$p check || exit 1; done

published-deps-check:
	scripts/check-published-deps.sh

check: check-libraries
	$(MAKE) -C server check
