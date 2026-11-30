package egress

import (
	"encoding/json"
	"os"
	"testing"
)

// readStreamingFixture loads the canonical streaming conformance fixture from the monorepo checkout. Outside
// the workspace (published module checkout) the fixture is unavailable and the test is skipped.
func readStreamingFixture(t *testing.T, target any) {
	t.Helper()

	data, err := os.ReadFile("../../../proto/conformance/fixtures/v1/streaming.json")
	if err != nil {
		if os.IsNotExist(err) {
			if _, workspaceErr := os.Stat("../../../go.work"); os.IsNotExist(workspaceErr) {
				t.Skip("canonical conformance fixture streaming.json is available only in the monorepo checkout")
			}
		}
		t.Fatalf("read streaming fixture: %v", err)
	}

	if err := json.Unmarshal(data, target); err != nil {
		t.Fatalf("decode streaming fixture: %v", err)
	}
}
