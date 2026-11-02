package egress

import (
	"testing"
	"time"

	"google.golang.org/protobuf/proto"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

func FuzzStreamFrameSequences(f *testing.F) {
	f.Add([]byte{}, uint64(1024))
	f.Add([]byte{0x08, 0x01}, uint64(0))
	f.Add([]byte{0x08, 0x01, 0x6a, 0x03, 0x12, 0x01, 0x01}, uint64(1))
	f.Fuzz(func(t *testing.T, raw []byte, credit uint64) {
		if len(raw) > 1<<20 {
			t.Skip()
		}
		frame := &strawpb.StreamFrame{}
		if proto.Unmarshal(raw, frame) != nil {
			return
		}
		validator := NewStreamValidatorWithOptions(StreamValidatorOptions{InitialCredit: credit, IdleTimeout: time.Second})
		outcome := validator.Accept(frame)
		duplicate := validator.Accept(frame)
		if outcome == FrameAccepted {
			wantDuplicate := FrameDuplicate
			if validator.Terminated() {
				wantDuplicate = FrameAfterTerminal
			}
			if duplicate != wantDuplicate || validator.ExpectedSeq() != 2 {
				t.Fatalf("accepted frame did not become a duplicate: outcome %v, duplicate %v, next seq %d", outcome, duplicate, validator.ExpectedSeq())
			}
		} else if duplicate != outcome || validator.ExpectedSeq() != 1 {
			t.Fatalf("rejected frame changed stream state: first %v, second %v, next seq %d", outcome, duplicate, validator.ExpectedSeq())
		}
	})
}
