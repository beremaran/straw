package egress

import (
	"encoding/json"
	"testing"
	"time"

	"google.golang.org/protobuf/encoding/protojson"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

// fixtureOutcomes maps the outcome names used by the streaming fixture to validator outcomes.
var fixtureOutcomes = map[string]FrameOutcome{
	"frameAccepted":        FrameAccepted,
	"frameDuplicate":       FrameDuplicate,
	"frameAfterTerminal":   FrameAfterTerminal,
	"frameSequenceGap":     FrameSequenceGap,
	"frameOffsetMismatch":  FrameOffsetMismatch,
	"frameCreditExhausted": FrameCreditExhausted,
	"frameInvalid":         FrameInvalid,
}

// fixtureStreamCredit is the grant given to the fixture's valid stream; it is generous so the stream itself,
// not its credit, is what is under test.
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

// TestStreamValidatorAcceptsFixtureStream feeds the fixture's valid stream through a fresh validator and
// requires every frame to be accepted in order, ending in a terminal frame.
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

// TestStreamValidatorRejectsFixtureInvalidStreams feeds each fixture invalid stream through a fresh validator
// and requires the first rejected frame to carry the outcome the fixture names.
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
