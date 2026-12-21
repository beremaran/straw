package egressproto

import (
	"testing"

	strawpb "github.com/beremaran/straw/bindings/go/straw/v1"
)

func BenchmarkUnmarshalEnvelopeValidateAssignRequest(b *testing.B) {
	env := &strawpb.Envelope{
		RequestId:     "req_1",
		DeploymentId:  "ten_sdk",
		TraceId:       "trace_1",
		ProtocolMajor: ProtocolMajor,
		Attempt:       1,
		Payload: &strawpb.Envelope_AssignRequest{AssignRequest: &strawpb.AssignRequest{
			Mode:                       strawpb.RequestMode_REQUEST_MODE_DECODED_HTTP,
			ExpectedUploadBytes:        128,
			InitialUploadCreditBytes:   1 << 20,
			InitialDownloadCreditBytes: 1 << 20,
		}},
	}
	raw, err := MarshalEnvelope(env)
	if err != nil {
		b.Fatalf("MarshalEnvelope: %v", err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		got, err := UnmarshalEnvelope(raw)
		if err != nil {
			b.Fatalf("UnmarshalEnvelope: %v", err)
		}
		if err := ValidateAssignRequest(got.GetAssignRequest()); err != nil {
			b.Fatalf("ValidateAssignRequest: %v", err)
		}
	}
}

func BenchmarkStreamValidatorAccept(b *testing.B) {
	frame := &strawpb.StreamFrame{
		StreamSeq: 1,
		Payload: &strawpb.StreamFrame_Data{
			Data: &strawpb.DataFrame{Offset: 0, Data: []byte("hello world")},
		},
	}
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		validator := NewStreamValidator(1<<20, 0, nil)
		if outcome := validator.Accept(frame); outcome != FrameAccepted {
			b.Fatalf("Accept() = %v, want FrameAccepted", outcome)
		}
	}
}
