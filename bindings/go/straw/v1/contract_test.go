package strawpb_test

import (
	"bytes"
	"slices"
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

const chrome120Profile = "chrome_120"

func TestStreamFrameBodyRefCompiles(t *testing.T) {
	frame := &strawpb.StreamFrame{
		Payload: &strawpb.StreamFrame_BodyRef{
			BodyRef: &strawpb.BodyRefFrame{
				ExpectedSizeBytes: 42,
			},
		},
	}

	got := frame.GetBodyRef()
	if got == nil {
		t.Fatal("expected body ref payload")
	}
	if got.ExpectedSizeBytes != 42 {
		t.Fatalf("expected size 42, got %d", got.ExpectedSizeBytes)
	}
}

func TestAssignRequestCreditFieldsExist(t *testing.T) {
	req := &strawpb.AssignRequest{
		InitialUploadCreditBytes:   1,
		InitialDownloadCreditBytes: 2,
		MaxInflightUploadBytes:     3,
		MaxInflightDownloadBytes:   4,
	}

	if req.InitialUploadCreditBytes != 1 || req.InitialDownloadCreditBytes != 2 {
		t.Fatalf("unexpected initial credit fields: %+v", req)
	}
	if req.MaxInflightUploadBytes != 3 || req.MaxInflightDownloadBytes != 4 {
		t.Fatalf("unexpected inflight credit fields: %+v", req)
	}
}

func TestExecutorDelegatedDestinationResolutionKeepsWireNumber(t *testing.T) {
	if got := strawpb.DestinationResolutionMode_DESTINATION_RESOLUTION_MODE_EXECUTOR_DELEGATED.Number(); got != 3 {
		t.Fatalf("expected executor-delegated resolution wire number 3, got %d", got)
	}
	if !strawpb.DestinationResolutionMode_DESTINATION_RESOLUTION_MODE_EXECUTOR_DELEGATED.Valid() {
		t.Fatal("expected executor-delegated resolution mode to validate")
	}
}

func TestValidateRejectsUnknownEnums(t *testing.T) {
	t.Run("assignment mode", func(t *testing.T) {
		err := (&strawpb.AssignRequest{Mode: strawpb.RequestMode(99)}).Validate()
		if err == nil {
			t.Fatal("expected unknown request mode to be rejected")
		}
	})

	t.Run("destination policy redirect", func(t *testing.T) {
		err := (&strawpb.DestinationPolicy{RedirectPolicy: strawpb.RedirectPolicy(99)}).Validate()
		if err == nil {
			t.Fatal("expected unknown redirect policy to be rejected")
		}
	})

	t.Run("removed worker health values", func(t *testing.T) {
		if (strawpb.WorkerHealth(2)).Valid() || (strawpb.WorkerHealth(3)).Valid() {
			t.Fatal("removed worker health values must be rejected")
		}
	})

	t.Run("removed SNI mismatch policies", func(t *testing.T) {
		if (strawpb.SniHostMismatchPolicy(1)).Valid() || (strawpb.SniHostMismatchPolicy(2)).Valid() {
			t.Fatal("removed SNI mismatch policies must be rejected")
		}
	})
}

func TestFingerprintProfileFieldsAreAdditiveAndRoundTrip(t *testing.T) {
	t.Parallel()

	profiles := requireStringField(t, &strawpb.RegisterRequest{}, "supported_fingerprint_profiles", 19)
	executed := requireStringField(t, &strawpb.OutboundStartFrame{}, "executed_fingerprint_profile", 6)

	legacy := &strawpb.RegisterRequest{
		WorkerId: "worker-1",
	}
	legacyWire, err := proto.Marshal(legacy)
	if err != nil {
		t.Fatalf("marshal legacy registration: %v", err)
	}
	if want := []byte{0x0a, 0x08, 'w', 'o', 'r', 'k', 'e', 'r', '-', '1'}; !bytes.Equal(legacyWire, want) {
		t.Fatalf("legacy registration bytes changed: got %x, want %x", legacyWire, want)
	}

	setStringList(t, legacy, profiles, []string{chrome120Profile})
	profileWire, err := proto.Marshal(legacy)
	if err != nil {
		t.Fatalf("marshal registration with profile capability: %v", err)
	}
	var decoded strawpb.RegisterRequest
	err = proto.Unmarshal(profileWire, &decoded)
	if err != nil {
		t.Fatalf("unmarshal registration with profile capability: %v", err)
	}
	if got := stringList(&decoded, profiles); !slices.Equal(got, []string{chrome120Profile}) {
		t.Fatalf("supported fingerprint profiles = %v, want [chrome_120]", got)
	}

	outbound := &strawpb.OutboundStartFrame{TargetHost: "example.test"}
	outbound.ProtoReflect().Set(executed, protoreflect.ValueOfString(chrome120Profile))
	outboundWire, err := proto.Marshal(outbound)
	if err != nil {
		t.Fatalf("marshal outbound start frame: %v", err)
	}
	var decodedOutbound strawpb.OutboundStartFrame
	err = proto.Unmarshal(outboundWire, &decodedOutbound)
	if err != nil {
		t.Fatalf("unmarshal outbound start frame: %v", err)
	}
	if got := decodedOutbound.ProtoReflect().Get(executed).String(); got != chrome120Profile {
		t.Fatalf("executed fingerprint profile = %q, want chrome_120", got)
	}
}

func requireStringField(t *testing.T, message proto.Message, name string, number protoreflect.FieldNumber) protoreflect.FieldDescriptor {
	t.Helper()

	field := message.ProtoReflect().Descriptor().Fields().ByName(protoreflect.Name(name))
	if field == nil {
		t.Fatalf("%s is missing required field %q", message.ProtoReflect().Descriptor().FullName(), name)
	}
	if field.Number() != number || field.Kind() != protoreflect.StringKind {
		t.Fatalf("%s = number %d kind %s, want number %d string", name, field.Number(), field.Kind(), number)
	}

	return field
}

func setStringList(t *testing.T, message proto.Message, field protoreflect.FieldDescriptor, values []string) {
	t.Helper()

	if !field.IsList() {
		t.Fatalf("%s is not repeated", field.FullName())
	}
	list := message.ProtoReflect().Mutable(field).List()
	list.Truncate(0)
	for _, value := range values {
		list.Append(protoreflect.ValueOfString(value))
	}
}

func stringList(message proto.Message, field protoreflect.FieldDescriptor) []string {
	list := message.ProtoReflect().Get(field).List()
	values := make([]string, list.Len())
	for i := range list.Len() {
		values[i] = list.Get(i).String()
	}

	return values
}

func TestDuplicateProtocolFieldsAreReservedAtTheirFormerLocations(t *testing.T) {
	const attemptFieldName protoreflect.Name = "attempt"

	for _, test := range []struct {
		message protoreflect.ProtoMessage
		fields  []protoreflect.Name
		numbers []protoreflect.FieldNumber
	}{
		{message: &strawpb.RegisterRequest{}, fields: []protoreflect.Name{"protocol_major", "protocol_minor"}, numbers: []protoreflect.FieldNumber{5, 6}},
		{message: &strawpb.AssignRequest{}, fields: []protoreflect.Name{"deadline_unix_ms", "selected_route_id", "selected_pool_id", "replayable", attemptFieldName, "policy_version"}, numbers: []protoreflect.FieldNumber{2, 4, 5, 8, 9, 10}},
		{message: &strawpb.RequestStart{}, fields: []protoreflect.Name{"mode", "deadline_unix_ms", "redirect_policy", "policy_version"}, numbers: []protoreflect.FieldNumber{1, 8, 13, 15}},
		{message: &strawpb.StreamFrame{}, fields: []protoreflect.Name{attemptFieldName}, numbers: []protoreflect.FieldNumber{2}},
		{message: &strawpb.OutboundStartFrame{}, fields: []protoreflect.Name{attemptFieldName}, numbers: []protoreflect.FieldNumber{4}},
	} {
		desc := test.message.ProtoReflect().Descriptor()
		for _, name := range test.fields {
			if !desc.ReservedNames().Has(name) {
				t.Errorf("%s: former field name %q is not reserved", desc.Name(), name)
			}
		}
		for _, number := range test.numbers {
			if !desc.ReservedRanges().Has(number) {
				t.Errorf("%s: former field number %d is not reserved", desc.Name(), number)
			}
		}
	}
}

func TestUnknownEnumRoundTripsButFailsExecutableValidation(t *testing.T) {
	wire := []byte{0x08, 0x63}
	var ack strawpb.AssignAck
	err := proto.Unmarshal(wire, &ack)
	if err != nil {
		t.Fatalf("unmarshal unknown enum: %v", err)
	}
	if got := int32(ack.Code); got != 99 {
		t.Fatalf("decoded enum value = %d, want 99", got)
	}
	err = ack.Validate()
	if err == nil {
		t.Fatal("unknown enum value passed executable validation")
	}
	got, err := proto.Marshal(&ack)
	if err != nil {
		t.Fatalf("marshal unknown enum: %v", err)
	}
	if !bytes.Equal(got, wire) {
		t.Fatalf("round-tripped wire = %x, want %x", got, wire)
	}
}
