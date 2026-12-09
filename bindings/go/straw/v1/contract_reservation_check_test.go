package strawpb_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/types/descriptorpb"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

func walkFileReservations(fdp *descriptorpb.FileDescriptorProto, got map[string]*protoReservationSet) {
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
}

func TestEveryReservationMatchesGeneratedDescriptor(t *testing.T) {
	dir := "../../../../proto/straw/v1"
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			if _, workspaceErr := os.Stat("../../../../go.work"); os.IsNotExist(workspaceErr) {
				t.Skip("canonical proto sources are available only in the monorepo checkout")
			}
		}
		t.Fatalf("read proto directory: %v", err)
	}

	wanted := map[string]*protoReservationSet{}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".proto") {
			continue
		}
		src, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			t.Fatalf("read %s: %v", entry.Name(), err)
		}
		parsed, err := parseProtoReservations(string(src))
		if err != nil {
			t.Fatalf("parse %s reservations: %v", entry.Name(), err)
		}
		for path, set := range parsed {
			merged, ok := wanted[path]
			if !ok {
				merged = &protoReservationSet{numbers: map[int]bool{}, names: map[string]bool{}}
				wanted[path] = merged
			}
			for n := range set.numbers {
				merged.numbers[n] = true
			}
			for name := range set.names {
				merged.names[name] = true
			}
		}
	}

	got := map[string]*protoReservationSet{}
	for _, fdp := range []*descriptorpb.FileDescriptorProto{
		protodesc.ToFileDescriptorProto(strawpb.File_straw_v1_enums_proto),
		protodesc.ToFileDescriptorProto(strawpb.File_straw_v1_control_proto),
		protodesc.ToFileDescriptorProto(strawpb.File_straw_v1_straw_proto),
	} {
		walkFileReservations(fdp, got)
	}

	for path, wantSet := range wanted {
		gotSet, ok := got[path]
		if !ok {
			t.Errorf("%s declares reservations in the proto sources that the generated descriptor does not carry", path)
			continue
		}
		for n := range wantSet.numbers {
			if !gotSet.numbers[n] {
				t.Errorf("%s: number %d is reserved in the proto sources but not in the generated descriptor", path, n)
			}
		}
		for n := range gotSet.numbers {
			if !wantSet.numbers[n] {
				t.Errorf("%s: number %d is reserved in the generated descriptor but not declared in the proto sources", path, n)
			}
		}
		for name := range wantSet.names {
			if !gotSet.names[name] {
				t.Errorf("%s: name %q is reserved in the proto sources but not in the generated descriptor", path, name)
			}
		}
		for name := range gotSet.names {
			if !wantSet.names[name] {
				t.Errorf("%s: name %q is reserved in the generated descriptor but not declared in the proto sources", path, name)
			}
		}
	}
	for path := range got {
		if _, ok := wanted[path]; !ok {
			t.Errorf("%s carries reservations in the generated descriptor that the proto sources do not declare", path)
		}
	}
}
