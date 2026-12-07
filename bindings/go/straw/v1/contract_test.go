package strawpb_test

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"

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
	desc := (&strawpb.AssignRequest{}).ProtoReflect().Descriptor()

	for _, test := range []struct {
		name   protoreflect.Name
		number protoreflect.FieldNumber
	}{
		{name: "initial_upload_credit_bytes", number: 11},
		{name: "initial_download_credit_bytes", number: 12},
	} {
		field := desc.Fields().ByName(test.name)
		if field == nil {
			t.Fatalf("AssignRequest is missing consumed credit field %q", test.name)
		}
		if field.Number() != test.number || field.Kind() != protoreflect.Uint64Kind {
			t.Fatalf("%s = number %d kind %s, want number %d uint64", test.name, field.Number(), field.Kind(), test.number)
		}
	}
}

func TestExecutorDelegatedDestinationResolutionKeepsWireNumber(t *testing.T) {
	if got := strawpb.DestinationResolutionMode_DESTINATION_RESOLUTION_MODE_EXECUTOR_DELEGATED.Number(); got != 3 {
		t.Fatalf("expected executor-delegated resolution wire number 3, got %d", got)
	}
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

type protoReservationSet struct {
	numbers map[int]bool
	names   map[string]bool
}

func (s *protoReservationSet) addNumber(n int)     { s.numbers[n] = true }
func (s *protoReservationSet) addName(name string) { s.names[name] = true }

func parseProtoReservations(src string) (map[string]*protoReservationSet, error) {
	reserved := map[string]*protoReservationSet{}

	var stack []string
	scopeName := ""
	wantScopeName := false

	i := 0
	for i < len(src) {
		c := src[i]
		switch {
		case c == '/' && i+1 < len(src) && (src[i+1] == '/' || src[i+1] == '*'):
			end, err := skipProtoComment(src, i)
			if err != nil {
				return nil, err
			}
			i = end
		case c == '"':
			end, err := skipProtoString(src, i)
			if err != nil {
				return nil, err
			}
			i = end
		case c == '{':
			stack = append(stack, scopeName)
			scopeName = ""
			i++
		case c == '}':
			if len(stack) == 0 {
				return nil, errors.New("unbalanced closing brace")
			}
			stack = stack[:len(stack)-1]
			i++
		case isProtoIdentChar(c):
			j := i
			for j < len(src) && isProtoIdentChar(src[j]) {
				j++
			}
			word := src[i:j]
			switch {
			case wantScopeName:
				scopeName = word
				wantScopeName = false
			case word == "message" || word == "enum":
				wantScopeName = true
			case word == "reserved":
				set, ok := scopeReservation(reserved, stack)
				if !ok {
					return nil, errors.New("reserved statement outside a message or enum")
				}
				end, err := parseProtoReservedStatement(src, j, set)
				if err != nil {
					return nil, err
				}
				i = end
				continue
			}
			i = j
		default:
			i++
		}
	}

	if len(stack) != 0 {
		return nil, fmt.Errorf("unbalanced braces: %d blocks left open", len(stack))
	}

	return reserved, nil
}

func scopeReservation(reserved map[string]*protoReservationSet, stack []string) (*protoReservationSet, bool) {
	var path strings.Builder
	for _, name := range stack {
		if name == "" {
			continue
		}
		if path.Len() > 0 {
			path.WriteByte('.')
		}
		path.WriteString(name)
	}
	if path.Len() == 0 {
		return nil, false
	}
	key := path.String()
	set, ok := reserved[key]
	if !ok {
		set = &protoReservationSet{numbers: map[int]bool{}, names: map[string]bool{}}
		reserved[key] = set
	}

	return set, true
}

func parseProtoReservedStatement(src string, pos int, set *protoReservationSet) (int, error) {
	i := pos
	for i < len(src) {
		c := src[i]
		switch {
		case c == ';':
			return i + 1, nil
		case c == ',':
			i++
		case isProtoSpace(c):
			i++
		case c == '/' && i+1 < len(src) && (src[i+1] == '/' || src[i+1] == '*'):
			end, err := skipProtoComment(src, i)
			if err != nil {
				return 0, err
			}
			i = end
		case c == '"':
			end, err := skipProtoString(src, i)
			if err != nil {
				return 0, err
			}
			set.addName(src[i+1 : end-1])
			i = end
		case isDigit(c):
			n, j := readProtoInt(src, i)
			k := skipProtoTrivia(src, j)
			if word, end, ok := protoIdentAt(src, k); ok && word == "to" {
				m, next, err := mustReadProtoInt(src, skipProtoTrivia(src, end))
				if err != nil {
					return 0, err
				}
				for v := n; v <= m; v++ {
					set.addNumber(v)
				}
				i = next
			} else {
				set.addNumber(n)
				i = j
			}
		default:
			return 0, fmt.Errorf("unexpected %q in reserved statement", c)
		}
	}

	return 0, errors.New("unterminated reserved statement")
}

func skipProtoComment(src string, i int) (int, error) {
	if src[i+1] == '/' {
		end := strings.IndexByte(src[i:], '\n')
		if end < 0 {
			return len(src), nil
		}

		return i + end, nil
	}

	end := strings.Index(src[i:], "*/")
	if end < 0 {
		return 0, errors.New("unterminated block comment")
	}

	return i + end + 2, nil
}

func skipProtoString(src string, i int) (int, error) {
	for j := i + 1; j < len(src); j++ {
		switch src[j] {
		case '\\':
			j++
		case '"':
			return j + 1, nil
		}
	}

	return 0, errors.New("unterminated string literal")
}

func skipProtoTrivia(src string, i int) int {
	for i < len(src) {
		c := src[i]
		if isProtoSpace(c) {
			i++
			continue
		}
		if c == '/' && i+1 < len(src) && (src[i+1] == '/' || src[i+1] == '*') {
			end, err := skipProtoComment(src, i)
			if err != nil {
				return i
			}
			i = end
			continue
		}

		return i
	}

	return i
}

func readProtoInt(src string, i int) (int, int) {
	j := i
	for j < len(src) && isDigit(src[j]) {
		j++
	}
	value, _ := strconv.Atoi(src[i:j])

	return value, j
}

func mustReadProtoInt(src string, i int) (int, int, error) {
	if i >= len(src) || !isDigit(src[i]) {
		return 0, i, errors.New("expected a number in reserved range")
	}

	value, j := readProtoInt(src, i)

	return value, j, nil
}

func protoIdentAt(src string, i int) (string, int, bool) {
	if i >= len(src) || !isProtoIdentChar(src[i]) {
		return "", i, false
	}
	j := i
	for j < len(src) && isProtoIdentChar(src[j]) {
		j++
	}

	return src[i:j], j, true
}

func isProtoIdentChar(c byte) bool {
	return c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || isDigit(c)
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

func isProtoSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r'
}

func TestEveryReservationMatchesGeneratedDescriptor(t *testing.T) {
	src, err := os.ReadFile("../../../../proto/straw/v1/straw.proto")
	if err != nil {
		if os.IsNotExist(err) {
			if _, workspaceErr := os.Stat("../../../../go.work"); os.IsNotExist(workspaceErr) {
				t.Skip("canonical straw.proto is available only in the monorepo checkout")
			}
		}
		t.Fatalf("read straw.proto: %v", err)
	}

	wanted, err := parseProtoReservations(string(src))
	if err != nil {
		t.Fatalf("parse straw.proto reservations: %v", err)
	}

	got := map[string]*protoReservationSet{}
	fdp := protodesc.ToFileDescriptorProto(strawpb.File_straw_v1_straw_proto)

	var walkMessages func(prefix string, messages []*descriptorpb.DescriptorProto)
	walkMessages = func(prefix string, messages []*descriptorpb.DescriptorProto) {
		for _, m := range messages {
			path := prefix + m.GetName()
			set := &protoReservationSet{numbers: map[int]bool{}, names: map[string]bool{}}
			for _, r := range m.GetReservedRange() {
				for n := int(r.GetStart()); n < int(r.GetEnd()); n++ {
					set.addNumber(n)
				}
			}
			for _, name := range m.GetReservedName() {
				set.addName(name)
			}
			if len(set.numbers) > 0 || len(set.names) > 0 {
				got[path] = set
			}
			walkMessages(path+".", m.GetNestedType())
		}
	}
	for _, e := range fdp.GetEnumType() {
		set := &protoReservationSet{numbers: map[int]bool{}, names: map[string]bool{}}
		for _, r := range e.GetReservedRange() {
			for n := int(r.GetStart()); n <= int(r.GetEnd()); n++ {
				set.addNumber(n)
			}
		}
		for _, name := range e.GetReservedName() {
			set.addName(name)
		}
		if len(set.numbers) > 0 || len(set.names) > 0 {
			got[e.GetName()] = set
		}
	}
	walkMessages("", fdp.GetMessageType())

	for path, wantSet := range wanted {
		gotSet, ok := got[path]
		if !ok {
			t.Errorf("%s declares reservations in straw.proto that the generated descriptor does not carry", path)
			continue
		}
		for n := range wantSet.numbers {
			if !gotSet.numbers[n] {
				t.Errorf("%s: number %d is reserved in straw.proto but not in the generated descriptor", path, n)
			}
		}
		for n := range gotSet.numbers {
			if !wantSet.numbers[n] {
				t.Errorf("%s: number %d is reserved in the generated descriptor but not declared in straw.proto", path, n)
			}
		}
		for name := range wantSet.names {
			if !gotSet.names[name] {
				t.Errorf("%s: name %q is reserved in straw.proto but not in the generated descriptor", path, name)
			}
		}
		for name := range gotSet.names {
			if !wantSet.names[name] {
				t.Errorf("%s: name %q is reserved in the generated descriptor but not declared in straw.proto", path, name)
			}
		}
	}
	for path := range got {
		if _, ok := wanted[path]; !ok {
			t.Errorf("%s carries reservations in the generated descriptor that straw.proto does not declare", path)
		}
	}
}

func TestUnknownEnumRoundTrips(t *testing.T) {
	wire := []byte{0x08, 0x63}
	var ack strawpb.AssignAck
	err := proto.Unmarshal(wire, &ack)
	if err != nil {
		t.Fatalf("unmarshal unknown enum: %v", err)
	}
	if got := int32(ack.Code); got != 99 {
		t.Fatalf("decoded enum value = %d, want 99", got)
	}
	got, err := proto.Marshal(&ack)
	if err != nil {
		t.Fatalf("marshal unknown enum: %v", err)
	}
	if !bytes.Equal(got, wire) {
		t.Fatalf("round-tripped wire = %x, want %x", got, wire)
	}
}
