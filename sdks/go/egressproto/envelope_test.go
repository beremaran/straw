package egressproto

import (
	"testing"

	strawpb "github.com/beremaran/straw/bindings/go/straw/v1"
)

func TestEnvelopeRoundTrip(t *testing.T) {
	t.Parallel()

	env := &strawpb.Envelope{
		RequestId:      "req_1",
		DeploymentId:   "ten_sdk",
		TraceId:        "trace_1",
		ProtocolMajor:  ProtocolMajor,
		Attempt:        1,
		DeadlineUnixMs: 12345,
		Payload: &strawpb.Envelope_StreamFrame{
			StreamFrame: &strawpb.StreamFrame{
				StreamSeq: 1,
				Payload: &strawpb.StreamFrame_Data{
					Data: &strawpb.DataFrame{Offset: 0, Data: []byte("hello")},
				},
			},
		},
	}

	raw, err := MarshalEnvelope(env)
	if err != nil {
		t.Fatalf("MarshalEnvelope: %v", err)
	}
	got, err := UnmarshalEnvelope(raw)
	if err != nil {
		t.Fatalf("UnmarshalEnvelope: %v", err)
	}
	if got.GetRequestId() != env.GetRequestId() || string(got.GetStreamFrame().GetData().GetData()) != "hello" {
		t.Fatalf("round trip = %+v, want request/data preserved", got)
	}
	if DecodeStreamFrame(raw, 1) == nil {
		t.Fatal("stream frame with matching envelope attempt was rejected")
	}
	if DecodeStreamFrame(raw, 2) != nil {
		t.Fatal("stream frame with mismatched envelope attempt was accepted")
	}
	_, err = MarshalEnvelope(nil)
	if err == nil {
		t.Fatal("MarshalEnvelope(nil) succeeded")
	}
}
