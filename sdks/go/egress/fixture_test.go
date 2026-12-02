package egress

import (
	"encoding/json"
	"os"
	"testing"
)

// readStreamingFixture loads the vendored streaming conformance fixture from testdata/.
func readStreamingFixture(t *testing.T, target any) {
	t.Helper()

	data, err := os.ReadFile("testdata/streaming.json")
	if err != nil {
		t.Fatalf("read streaming fixture: %v", err)
	}

	if err := json.Unmarshal(data, target); err != nil {
		t.Fatalf("decode streaming fixture: %v", err)
	}
}
