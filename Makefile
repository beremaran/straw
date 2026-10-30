BINDINGS := bindings/go bindings/python
LINUX_CHECKS := proto bindings/go bindings/python sdks/go sdks/python server

.PHONY: generate check-generated check

generate:
	for b in $(BINDINGS); do $(MAKE) -C $$b generate || exit 1; done

check-generated: generate
	git diff --exit-code -- $(BINDINGS)
	test -z "$$(git status --porcelain -- $(BINDINGS))"
	for p in bindings/go bindings/python server; do diff -r proto/conformance/fixtures $$p/conformance/fixtures || exit 1; done

check: check-generated
	for p in $(LINUX_CHECKS); do $(MAKE) -C $$p check || exit 1; done
