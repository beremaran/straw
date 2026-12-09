package egress

import (
	"context"
	"errors"
	"io"
	"net"
	"time"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

type rawTunnelStream struct {
	worker    *Worker
	env       *strawpb.Envelope
	subject   string
	conn      net.Conn
	builder   *tunnelFrameBuilder
	validator *StreamValidator
	credit    *responseCreditGate
}

func (s rawTunnelStream) run(ctx context.Context, frames <-chan *strawpb.StreamFrame) {
	done := make(chan error, 1)

	go streamTunnelDownload(ctx, s.conn, s.credit, s.builder, s.publishOne, done)

	ticker := time.NewTicker(idleCheckInterval)
	defer ticker.Stop()

	for {
		select {
		case err := <-done:
			s.handleDone(err)

			return
		case <-ctx.Done():
			s.publishOne(s.builder.error(&strawpb.ErrorFrame{Code: strawpb.ErrorCode_ERROR_CODE_TIMEOUT_EXCEEDED, Fact: "request_cancelled"}))

			return
		case <-ticker.C:
			if s.validator.IdleExpired() {
				return
			}
		case frame := <-frames:
			if s.handleFrame(ctx, frame) {
				return
			}
		}
	}
}

func (s rawTunnelStream) handleDone(err error) {
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, net.ErrClosed) {
		s.publishOne(s.builder.error(&strawpb.ErrorFrame{Code: strawpb.ErrorCode_ERROR_CODE_UPSTREAM_RESET, Fact: upstreamResetBeforeHeaders}))

		return
	}

	s.publishOne(s.builder.end())
}

func (s rawTunnelStream) handleFrame(ctx context.Context, frame *strawpb.StreamFrame) bool {
	if s.validator.Accept(frame) != FrameAccepted {
		return false
	}

	if data := frame.GetData(); data != nil {
		return s.handleData(ctx, data)
	}

	if credit := frame.GetCredit(); credit != nil {
		s.credit.grant(credit.GetDownloadCreditBytes())

		return false
	}

	if cancelFrame := frame.GetCancel(); cancelFrame != nil {
		s.publishOne(s.builder.cancelled(cancelFrame.GetReason()))

		return true
	}

	return false
}

func (s rawTunnelStream) handleData(_ context.Context, data *strawpb.DataFrame) bool {
	_, err := s.conn.Write(data.GetData())
	if err != nil {
		s.publishOne(s.builder.error(&strawpb.ErrorFrame{Code: strawpb.ErrorCode_ERROR_CODE_UPSTREAM_RESET, Fact: upstreamResetBeforeHeaders}))

		return true
	}

	s.publishOne(s.builder.uploadCredit(uint64FromInt(len(data.GetData()))))

	return false
}

func (s rawTunnelStream) publish(frames ...*strawpb.StreamFrame) {
	s.worker.publish(s.subject, s.env, frames)
}

func (s rawTunnelStream) publishOne(frame *strawpb.StreamFrame) {
	s.publish(frame)
}

func streamTunnelDownload(ctx context.Context, conn net.Conn, credit *responseCreditGate, builder *tunnelFrameBuilder, publish func(*strawpb.StreamFrame), done chan<- error) {
	buf := make([]byte, ResponseFrameDataBytes)
	offset := uint64(0)

	for {
		n, err := conn.Read(buf)
		if n > 0 {
			remaining := buf[:n]
			for len(remaining) > 0 {
				taken, ok := credit.takeAvailable(ctx, len(remaining))
				if !ok {
					done <- ctx.Err()

					return
				}

				chunk := append([]byte(nil), remaining[:taken]...)
				publish(builder.data(offset, chunk))
				offset += uint64FromInt(taken)
				remaining = remaining[taken:]
			}
		}

		if err != nil {
			done <- err

			return
		}
	}
}
