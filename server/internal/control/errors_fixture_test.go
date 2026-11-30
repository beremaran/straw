package control

import (
	"encoding/json"
	"os"
	"testing"

	"google.golang.org/protobuf/encoding/protojson"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

// TestErrorFixtureMatchesRegistry pins the streaming fixture's error entry against the live error registry:
// the fixture must parse as a real ErrorFrame, and its code must resolve to a registry entry that carries the
// fixture's fact in the egress category.
func TestErrorFixtureMatchesRegistry(t *testing.T) {
	var fixture struct {
		Error json.RawMessage `json:"error"`
	}
	data, err := os.ReadFile("../../../proto/conformance/fixtures/v1/streaming.json")
	if err != nil {
		t.Fatalf("read streaming fixture: %v", err)
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatalf("decode streaming fixture: %v", err)
	}

	frame := &strawpb.ErrorFrame{}
	if err := protojson.Unmarshal(fixture.Error, frame); err != nil {
		t.Fatalf("error fixture is not a valid ErrorFrame: %v", err)
	}

	entry, ok := ErrorRegistry[ErrorCode(frame.GetCode())]
	if !ok {
		t.Fatalf("ErrorRegistry has no entry for code %d (%s)", frame.GetCode(), frame.GetCode().String())
	}
	if entry.Code != frame.GetFact() {
		t.Fatalf("registry code = %q, want fixture fact %q", entry.Code, frame.GetFact())
	}
	if entry.Category != errorCategoryEgress {
		t.Fatalf("registry category = %q, want %q", entry.Category, errorCategoryEgress)
	}
}
