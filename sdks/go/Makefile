.PHONY: check fuzz-smoke

check:
	go vet ./...
	golangci-lint run --max-issues-per-linter 0 --max-same-issues 0
	go test ./...

fuzz-smoke:
	go test ./egressproto -run '^$$' -fuzz FuzzUnmarshalEnvelope -fuzztime=3s
	go test ./egressproto -run '^$$' -fuzz FuzzStreamFrameSequences -fuzztime=3s
