package egress

import (
	"testing"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

func TestValidateMaxPayload(t *testing.T) {
	t.Parallel()

	maxPayload := uint64(1_120_000)
	err := ValidateMaxPayload(&maxPayload, 1_048_576, 1_000_000, 1_000_000)
	if err != nil {
		t.Fatalf("ValidateMaxPayload() error = %v", err)
	}
	tooSmall := uint64(1_100_000)
	err = ValidateMaxPayload(&tooSmall, 1_048_576, 1_000_000, 1_000_000)
	if err == nil {
		t.Fatal("ValidateMaxPayload() = nil, want error")
	}
}

func TestValidateServersRejectsWhitespaceOnly(t *testing.T) {
	t.Parallel()

	for _, server := range []string{"", " \t\n"} {
		err := ValidateServers([]string{server})
		if err == nil {
			t.Fatalf("ValidateServers(%q) = nil, want error", server)
		}
	}
}

func TestValidateServersAcceptsConfiguredListAndRejectsEmptyList(t *testing.T) {
	t.Parallel()

	err := ValidateServers([]string{"nats://nats:4222"})
	if err != nil {
		t.Fatalf("ValidateServers() error = %v", err)
	}

	err = ValidateServers(nil)
	if err == nil {
		t.Fatal("ValidateServers(nil) = nil, want error")
	}
}

func TestEnvelopeRoundTrip(t *testing.T) {
	t.Parallel()

	env := &strawpb.Envelope{
		RequestId:      "req_1",
		DeploymentId:   testTenantA,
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
	if decodeStreamFrame(raw, 1) == nil {
		t.Fatal("stream frame with matching envelope attempt was rejected")
	}
	if decodeStreamFrame(raw, 2) != nil {
		t.Fatal("stream frame with mismatched envelope attempt was accepted")
	}
	_, err = MarshalEnvelope(nil)
	if err == nil {
		t.Fatal("MarshalEnvelope(nil) succeeded")
	}
}
