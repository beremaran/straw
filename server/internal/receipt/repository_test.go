package receipt

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestDecodeRecordRejectsUnknownStateAndDirection(t *testing.T) {
	t.Parallel()

	for _, raw := range []string{
		`{"direction":"request","state":"uploaded"}`,
		`{"direction":"stream","state":"verified"}`,
	} {
		_, err := decodeRecord(strings.NewReader(raw))
		if err == nil {
			t.Fatalf("invalid record decoded: %s", raw)
		}
	}
}

func TestReceiptEnumsKeepPersistenceJSONValues(t *testing.T) {
	t.Parallel()

	record := Record{Direction: DirectionRequest, State: StateUploading}
	raw, err := json.Marshal(record)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(raw, []byte(`"direction":"request"`)) || !bytes.Contains(raw, []byte(`"state":"uploading"`)) {
		t.Fatalf("receipt JSON = %s", raw)
	}

	decoded, err := decodeRecord(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	if decoded.Direction != DirectionRequest || decoded.State != StateUploading {
		t.Fatalf("decoded receipt = direction %q state %q", decoded.Direction, decoded.State)
	}
}
