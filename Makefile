BINDINGS := bindings/go bindings/python
LIBRARIES := proto bindings/go bindings/python sdks/go sdks/python
PROFILE_CATALOG := server/internal/egress/profilecatalog
FIXTURE_COPIES := sdks/go/egress/testdata

.PHONY: generate fixtures check-generated profilecatalog no-comments file-length shell-lint python-lint lock-check go-versions changelog-check check-libraries published-deps-check check

generate:
	for b in $(BINDINGS); do $(MAKE) -C $$b generate || exit 1; done
	$(MAKE) fixtures
	$(MAKE) profilecatalog

fixtures:
	@mkdir -p bindings/go/straw/v1/testdata bindings/python/tests/fixtures sdks/go/egress/testdata
	@cp proto/conformance/fixtures/v1/envelope.json proto/conformance/fixtures/v1/streaming.json bindings/go/straw/v1/testdata/
	@cp proto/conformance/fixtures/v1/envelope.json proto/conformance/fixtures/v1/streaming.json bindings/python/tests/fixtures/
	@cp proto/conformance/fixtures/v1/streaming.json sdks/go/egress/testdata/

profilecatalog:
	cd server && go run ./cmd/profilecatalog generate -data internal/egress/profilecatalog/data -out internal/egress/profilecatalog

check-generated:
	@before=$$(git stash create 2>/dev/null); \
	before=$${before:-HEAD}; \
	pre_untracked=$$(git ls-files --others --exclude-standard -- $(BINDINGS) $(PROFILE_CATALOG) $(FIXTURE_COPIES)); \
	$(MAKE) generate || exit 1; \
	drift=$$( { git diff --name-only "$$before" -- $(BINDINGS) $(PROFILE_CATALOG) $(FIXTURE_COPIES); \
		git ls-files --others --exclude-standard -- $(BINDINGS) $(PROFILE_CATALOG) $(FIXTURE_COPIES) | while IFS= read -r f; do \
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

go-versions:
	python3 scripts/check-go-versions.py

changelog-check:
	scripts/check-changelog.sh

check-libraries: check-generated no-comments file-length shell-lint python-lint lock-check go-versions changelog-check
	for p in $(LIBRARIES); do $(MAKE) -C $$p check || exit 1; done

published-deps-check:
	scripts/check-published-deps.sh

check: check-libraries
	$(MAKE) -C server check
	$(MAKE) -C server race
	$(MAKE) -C sdks/go race
	$(MAKE) -C server fuzz-smoke
	$(MAKE) -C sdks/go fuzz-smoke
	$(MAKE) -C server production-deploy-check
