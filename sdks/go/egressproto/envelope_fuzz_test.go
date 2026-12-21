package egressproto

import (
	"testing"

	"google.golang.org/protobuf/proto"
)

func FuzzUnmarshalEnvelope(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{0x0a, 0x00})
	f.Fuzz(func(t *testing.T, raw []byte) {
		if len(raw) > 1<<20 {
			t.Skip()
		}
		envelope, err := UnmarshalEnvelope(raw)
		if err != nil {
			return
		}
		encoded, err := MarshalEnvelope(envelope)
		if err != nil {
			t.Fatalf("marshal accepted envelope: %v", err)
		}
		roundTripped, err := UnmarshalEnvelope(encoded)
		if err != nil || !proto.Equal(roundTripped, envelope) {
			t.Fatalf("envelope changed after protobuf round trip: got %#v, err %v", roundTripped, err)
		}
	})
}
