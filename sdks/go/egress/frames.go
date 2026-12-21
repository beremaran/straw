package egress

import (
	"github.com/nats-io/nats.go"

	strawpb "github.com/beremaran/straw/bindings/go/straw/v1"
	"github.com/beremaran/straw/sdks/go/egressproto"
)

func applyCancellation(frames []*strawpb.StreamFrame, reason string) []*strawpb.StreamFrame {
	if len(frames) == 0 {
		return frames
	}

	last := frames[len(frames)-1]
	if _, ok := last.GetPayload().(*strawpb.StreamFrame_End); ok {
		return frames
	}

	frames[len(frames)-1] = &strawpb.StreamFrame{
		StreamSeq: last.GetStreamSeq(),
		Payload:   &strawpb.StreamFrame_Cancelled{Cancelled: &strawpb.CancelledFrame{Reason: reason}},
	}

	return frames
}

func (w *Worker) publish(subject string, env *strawpb.Envelope, frames []*strawpb.StreamFrame) {
	for _, frame := range frames {
		out := egressproto.StreamFrameEnvelope(env, frame)

		raw, err := egressproto.MarshalEnvelope(out)
		if err != nil {
			return
		}

		err = w.conn.Publish(subject, raw)
		if err != nil {
			return
		}
	}
}

func (w *Worker) reply(msg *nats.Msg, env *strawpb.Envelope, ack *strawpb.AssignAck) {
	reply := egressproto.AssignmentAckEnvelope(env, ack)

	raw, err := egressproto.MarshalEnvelope(reply)
	if err == nil {
		_ = msg.Respond(raw)
	}
}
