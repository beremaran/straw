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
		DeterministicWireHex string `json:"deterministic_wire_hex"`
		UnknownFieldWireHex  string `json:"unknown_field_wire_hex"`
	}
	readFixture(t, "envelope.json", &fixture)
	envelope := &strawpb.Envelope{
		RequestId: fixture.RequestID, DeploymentId: fixture.DeploymentID,
		ProtocolMajor: fixture.ProtocolMajor, ProtocolMinor: fixture.ProtocolMinor, Attempt: fixture.Attempt,
		Payload: &strawpb.Envelope_AssignAck{AssignAck: &strawpb.AssignAck{Code: strawpb.AssignAckCode_ASSIGN_ACK_CODE_ACCEPTED}},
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
