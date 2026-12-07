.PHONY: check breaking

check:
	buf format --diff --exit-code
	buf lint
	@for fixture in conformance/fixtures/v1/*.json; do python3 -m json.tool "$$fixture" >/dev/null; done

breaking:
	@if [ "$(origin BASE)" = "command line" ] && [ -z "$(BASE)" ]; then \
		echo "proto: BASE is explicitly empty — pass a real git ref (BASE=<ref>)" >&2; \
		exit 2; \
	fi; \
	base="$(or $(BASE),HEAD^)"; \
	if [ -n "$$base" ] && [ "$$base" != "0000000000000000000000000000000000000000" ]; then \
		if git rev-parse --verify --quiet "$$base" >/dev/null; then \
			tmpdir="$$(mktemp -d)"; \
			trap 'rm -rf "$$tmpdir"' EXIT; \
			git -C "$(CURDIR)/.." archive "$$base" proto | tar -x -C "$$tmpdir"; \
			echo "proto: checking FILE breaking rules vs $$base"; \
			if ! buf breaking . --against "$$tmpdir/proto"; then \
				echo "proto: breaking change detected against $$base" >&2; \
				exit 1; \
			fi; \
		else \
			echo "proto: base ref $$base unavailable in checkout (shallow fetch?) — skipping gate (git fetch --depth=2 origin to fetch it)" >&2; \
		fi; \
	else \
		echo "proto: no base ref available (first push?) — skipping breaking gate"; \
	fi
