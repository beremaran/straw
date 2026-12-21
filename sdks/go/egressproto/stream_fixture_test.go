package egressproto

import (
	"encoding/json"
	"os"
	"testing"
	"time"

	"google.golang.org/protobuf/encoding/protojson"

	strawpb "github.com/beremaran/straw/bindings/go/straw/v1"
)

var fixtureOutcomes = map[string]FrameOutcome{
	"frameAccepted":        FrameAccepted,
	"frameDuplicate":       FrameDuplicate,
	"frameAfterTerminal":   FrameAfterTerminal,
	"frameSequenceGap":     FrameSequenceGap,
	"frameOffsetMismatch":  FrameOffsetMismatch,
	"frameCreditExhausted": FrameCreditExhausted,
	"frameInvalid":         FrameInvalid,
}

const fixtureStreamCredit = 1 << 20

type streamingFixture struct {
	ValidStream    []json.RawMessage `json:"valid_stream"`
	InvalidStreams []struct {
		Name               string            `json:"name"`
		Expected           string            `json:"expected"`
		InitialCreditBytes uint64            `json:"initial_credit_bytes"`
		Frames             []json.RawMessage `json:"frames"`
	} `json:"invalid_streams"`
}

func decodeFixtureFrames(t *testing.T, raw []json.RawMessage) []*strawpb.StreamFrame {
	t.Helper()

	frames := make([]*strawpb.StreamFrame, len(raw))
	for i, msg := range raw {
		frame := &strawpb.StreamFrame{}
		if err := protojson.Unmarshal(msg, frame); err != nil {
			t.Fatalf("decode fixture frame %d: %v", i, err)
		}
		frames[i] = frame
	}

	return frames
}

func newFixtureValidator(t *testing.T, initialCredit uint64) *StreamValidator {
	t.Helper()

	now := time.Unix(100, 0)

	return NewStreamValidator(initialCredit, time.Minute, func() time.Time { return now })
}

func readStreamingFixture(t *testing.T, target any) {
	t.Helper()

	data, err := os.ReadFile("../../../proto/conformance/fixtures/v1/streaming.json")
	if err != nil {
		t.Fatalf("read streaming fixture: %v", err)
	}

	if err := json.Unmarshal(data, target); err != nil {
		t.Fatalf("decode streaming fixture: %v", err)
	}
}

func TestStreamValidatorAcceptsFixtureStream(t *testing.T) {
	var fixture streamingFixture
	readStreamingFixture(t, &fixture)
	if len(fixture.ValidStream) == 0 {
		t.Fatal("streaming fixture valid_stream is empty")
	}

	frames := decodeFixtureFrames(t, fixture.ValidStream)
	v := newFixtureValidator(t, fixtureStreamCredit)
	for i, frame := range frames {
		if outcome := v.Accept(frame); outcome != FrameAccepted {
			t.Fatalf("valid_stream frame %d (%v) = %v, want FrameAccepted", i, frame.GetPayload(), outcome)
		}
	}
	if !v.Terminated() {
		t.Fatal("valid_stream did not end in a terminal frame")
	}
}

func TestStreamValidatorRejectsFixtureInvalidStreams(t *testing.T) {
	var fixture streamingFixture
	readStreamingFixture(t, &fixture)
	if len(fixture.InvalidStreams) == 0 {
		t.Fatal("streaming fixture invalid_streams is empty")
	}

	for _, tc := range fixture.InvalidStreams {
		t.Run(tc.Name, func(t *testing.T) {
			expected, ok := fixtureOutcomes[tc.Expected]
			if !ok {
				t.Fatalf("expected outcome %q is not a FrameOutcome name", tc.Expected)
			}
			credit := tc.InitialCreditBytes
			if credit == 0 {
				credit = fixtureStreamCredit
			}

			frames := decodeFixtureFrames(t, tc.Frames)
			v := newFixtureValidator(t, credit)
			rejected := false
			for i, frame := range frames {
				outcome := v.Accept(frame)
				if outcome == FrameAccepted {
					continue
				}
				if !rejected {
					rejected = true
					if outcome != expected {
						t.Fatalf("frame %d (%v) = %v, want %v", i, frame.GetPayload(), outcome, expected)
					}
				}
			}
			if !rejected {
				t.Fatalf("all %d frames accepted, want %v", len(frames), expected)
			}
		})
	}
}
