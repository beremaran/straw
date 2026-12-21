FUZZTIME ?= 30s

.PHONY: check fuzz-smoke race

check:
	go vet ./...
	golangci-lint run --max-issues-per-linter 0 --max-same-issues 0
	go test ./...

race:
	go test -race ./...

fuzz-smoke:
	go test ./egressproto -run '^$$' -fuzz FuzzUnmarshalEnvelope -fuzztime=$(FUZZTIME)
	go test ./egressproto -run '^$$' -fuzz FuzzStreamFrameSequences -fuzztime=$(FUZZTIME)
