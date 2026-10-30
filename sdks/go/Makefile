.PHONY: check

check:
	test -z "$$(gofmt -l $$(find . -name '*.go'))"
	go vet ./...
	golangci-lint run --max-issues-per-linter 0 --max-same-issues 0
	go test ./...
