package strawpb_test

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"

	"google.golang.org/protobuf/proto"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

func TestEnvelopeAndUnknownValueFixture(t *testing.T) {
	var fixture struct {
		RequestID            string `json:"request_id"`
		DeploymentID         string `json:"deployment_id"`
		ProtocolMajor        uint32 `json:"protocol_major"`
		ProtocolMinor        uint32 `json:"protocol_minor"`
		Attempt              uint32 `json:"attempt"`
		AssignAck            string `json:"assign_ack"`
		DeterministicWireHex string `json:"deterministic_wire_hex"`
		UnknownFieldWireHex  string `json:"unknown_field_wire_hex"`
	}
	readFixture(t, "envelope.json", &fixture)
	ackCode, ok := strawpb.AssignAckCode_value[fixture.AssignAck]
	if !ok {
		t.Fatalf("envelope fixture assign_ack %q is not an AssignAckCode name", fixture.AssignAck)
	}
	envelope := &strawpb.Envelope{
		RequestId: fixture.RequestID, DeploymentId: fixture.DeploymentID,
		ProtocolMajor: fixture.ProtocolMajor, ProtocolMinor: fixture.ProtocolMinor, Attempt: fixture.Attempt,
		Payload: &strawpb.Envelope_AssignAck{AssignAck: &strawpb.AssignAck{Code: strawpb.AssignAckCode(ackCode)}},
	}
	wire, err := proto.MarshalOptions{Deterministic: true}.Marshal(envelope)
	if err != nil {
		t.Fatal(err)
	}
	if want := decodeHex(t, fixture.DeterministicWireHex); !bytes.Equal(wire, want) {
		t.Fatalf("wire = %x, want %x", wire, want)
	}
	var decoded strawpb.Envelope
	unknownWire := decodeHex(t, fixture.UnknownFieldWireHex)
	err = proto.Unmarshal(unknownWire, &decoded)
	if err != nil {
		t.Fatal(err)
	}
	roundTrip, err := proto.MarshalOptions{Deterministic: true}.Marshal(&decoded)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(roundTrip, unknownWire) {
		t.Fatalf("unknown field was not preserved: %x", roundTrip)
	}
}

// TestAssignmentAcknowledgementFixtureCoversDescriptor pins the fixture's acknowledgement codes against the
// generated enum in both directions: every non-zero AssignAckCode must be listed, and nothing else.
func TestAssignmentAcknowledgementFixtureCoversDescriptor(t *testing.T) {
	var fixture struct {
		AssignmentAcknowledgement []string `json:"assignment_acknowledgement"`
	}
	readFixture(t, "streaming.json", &fixture)

	got := map[strawpb.AssignAckCode]bool{}
	for _, name := range fixture.AssignmentAcknowledgement {
		number, ok := strawpb.AssignAckCode_value[name]
		if !ok {
			t.Fatalf("assignment_acknowledgement entry %q is not an AssignAckCode name", name)
		}
		got[strawpb.AssignAckCode(number)] = true
	}

	want := map[strawpb.AssignAckCode]bool{}
	for _, number := range strawpb.AssignAckCode_value {
		if number == 0 {
			continue // the unspecified zero value is not an acknowledgement outcome
		}
		want[strawpb.AssignAckCode(number)] = true
	}

	for code := range want {
		if !got[code] {
			t.Errorf("assignment_acknowledgement is missing %v", strawpb.AssignAckCode_name[int32(code)])
		}
	}
	for code := range got {
		if !want[code] {
			t.Errorf("assignment_acknowledgement lists %v, which is not a non-zero AssignAckCode", strawpb.AssignAckCode_name[int32(code)])
		}
	}
}

// TestEnvelopeAttemptIsPinnedToFirst pins the attempt-ownership invariant: every envelope in both conformance
// fixtures is the first attempt.
func TestEnvelopeAttemptIsPinnedToFirst(t *testing.T) {
	var streaming struct {
		EnvelopeAttempt uint32 `json:"envelope_attempt"`
	}
	readFixture(t, "streaming.json", &streaming)
	if streaming.EnvelopeAttempt != 1 {
		t.Fatalf("streaming fixture envelope_attempt = %d, want 1", streaming.EnvelopeAttempt)
	}

	var envelope struct {
		Attempt uint32 `json:"attempt"`
	}
	readFixture(t, "envelope.json", &envelope)
	if envelope.Attempt != 1 {
		t.Fatalf("envelope fixture attempt = %d, want 1", envelope.Attempt)
	}
}

func readFixture(t *testing.T, name string, target any) {
	t.Helper()
	var (
		data []byte
		err  error
	)
	switch name {
	case "envelope.json":
		data, err = os.ReadFile("../../../../proto/conformance/fixtures/v1/envelope.json")
	case "streaming.json":
		data, err = os.ReadFile("../../../../proto/conformance/fixtures/v1/streaming.json")
	default:
		t.Fatalf("unknown fixture %q", name)
	}
	if err != nil {
		if os.IsNotExist(err) {
			_, workspaceErr := os.Stat("../../../../go.work")
			if os.IsNotExist(workspaceErr) {
				t.Skipf("canonical conformance fixture %s is available only in the monorepo checkout", name)
			}
		}
		t.Fatalf("read %s: %v", name, err)
	}

	err = json.Unmarshal(data, target)
	if err != nil {
		t.Fatalf("decode %s: %v", name, err)
	}
}

func decodeHex(t *testing.T, value string) []byte {
	t.Helper()
	decoded, err := hex.DecodeString(value)
	if err != nil {
		t.Fatal(err)
	}

	return decoded
}
