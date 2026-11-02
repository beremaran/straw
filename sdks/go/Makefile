.PHONY: check fuzz-smoke

check:
	test -z "$$(gofmt -l $$(find . -name '*.go'))"
	go vet ./...
	golangci-lint run --max-issues-per-linter 0 --max-same-issues 0
	go test ./...

fuzz-smoke:
	go test ./egress -run '^$$' -fuzz FuzzUnmarshalEnvelope -fuzztime=3s
	go test ./egress -run '^$$' -fuzz FuzzStreamFrameSequences -fuzztime=3s
