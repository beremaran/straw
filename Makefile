BINDINGS := bindings/go bindings/python bindings/swift
LINUX_CHECKS := proto bindings/go bindings/python sdks/go sdks/python server

.PHONY: generate check-generated check verify-import

generate:
	for b in $(BINDINGS); do $(MAKE) -C $$b generate || exit 1; done

check-generated: generate
	git diff --exit-code -- $(BINDINGS)
	test -z "$$(git status --porcelain -- $(BINDINGS))"
	for b in bindings/go bindings/python; do diff -r proto/conformance $$b/conformance || exit 1; done

check: check-generated
	for p in $(LINUX_CHECKS); do $(MAKE) -C $$p check || exit 1; done

verify-import:
	scripts/verify-import.sh
