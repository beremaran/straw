.PHONY: check

check:
	buf format --diff --exit-code
	buf lint
	@for fixture in conformance/fixtures/v1/*.json; do python3 -m json.tool "$$fixture" >/dev/null; done
