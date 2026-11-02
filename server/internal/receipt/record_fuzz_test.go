package receipt

import (
	"bytes"
	"encoding/json"
	"testing"
)

func FuzzDecodeReceiptRecord(f *testing.F) {
	f.Add([]byte(`{"receipt_id":"rcpt_00000000000000000000000000000000","state":"verified","size_bytes":1}`))
	f.Add([]byte(`null`))
	f.Fuzz(func(t *testing.T, raw []byte) {
		if len(raw) > 1<<20 {
			t.Skip()
		}
		record, err := decodeRecord(bytes.NewReader(raw))
		if err != nil {
			return
		}
		encoded, err := json.Marshal(record)
		if err != nil {
			t.Fatalf("marshal accepted receipt record: %v", err)
		}
		roundTripped, err := decodeRecord(bytes.NewReader(encoded))
		if err != nil {
			t.Fatalf("decode marshaled receipt record: %v", err)
		}
		reencoded, marshalErr := json.Marshal(roundTripped)
		if marshalErr != nil || !bytes.Equal(reencoded, encoded) {
			t.Fatalf("receipt record changed after JSON round trip: got %#v, err %v", roundTripped, err)
		}
	})
}
