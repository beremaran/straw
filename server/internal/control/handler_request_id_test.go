package control

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestGenerateRequestIDFromProducesPrefixedHex(t *testing.T) {
	t.Parallel()

	id, err := generateRequestIDFrom(bytes.NewReader(make([]byte, 16)))
	if err != nil {
		t.Fatalf("generateRequestIDFrom() error = %v", err)
	}
	if len(id) != len("req_")+32 || !strings.HasPrefix(id, "req_") {
		t.Fatalf("generateRequestIDFrom() = %q, want req_ plus 32 hex chars", id)
	}
}

func TestGenerateRequestIDFromPropagatesReaderError(t *testing.T) {
	t.Parallel()

	id, err := generateRequestIDFrom(errReader{})
	if id != "" || err == nil || !strings.Contains(err.Error(), "generate request ID") {
		t.Fatalf("generateRequestIDFrom() = (%q, %v), want empty id and generate request ID error", id, err)
	}
}

func TestGenerateRequestIDFromShortReadErrors(t *testing.T) {
	t.Parallel()

	_, err := generateRequestIDFrom(bytes.NewReader([]byte{1, 2, 3}))
	if err == nil {
		t.Fatal("generateRequestIDFrom(short reader) = nil error, want error")
	}
}

type errReader struct{}

func (errReader) Read([]byte) (int, error) {
	return 0, errors.New("random source unavailable")
}
