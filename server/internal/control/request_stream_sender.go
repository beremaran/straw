package control

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	strawpb "github.com/beremaran/straw/bindings/go/straw/v1"
	"github.com/beremaran/straw/sdks/go/egressproto"
)

type c2eStreamSender struct {
	mu         sync.Mutex
	dispatcher *DefaultRequestDispatcher
	subject    string
	in         DispatchInput
	deadline   time.Time
	seq        uint64
}

func (s *c2eStreamSender) data(offset uint64, data []byte) {
	s.publish(func(seq uint64) *strawpb.StreamFrame {
		return &strawpb.StreamFrame{
			StreamSeq: seq,
			Payload:   &strawpb.StreamFrame_Data{Data: &strawpb.DataFrame{Offset: offset, Data: data}},
		}
	})
}

func (s *c2eStreamSender) credit(bytes uint64) {
	if bytes == 0 {
		return
	}

	s.publish(func(seq uint64) *strawpb.StreamFrame {
		return &strawpb.StreamFrame{
			StreamSeq: seq,
			Payload:   &strawpb.StreamFrame_Credit{Credit: &strawpb.CreditFrame{DownloadCreditBytes: bytes}},
		}
	})
}

func (s *c2eStreamSender) cancel(reason string) {
	s.publish(func(seq uint64) *strawpb.StreamFrame {
		return &strawpb.StreamFrame{
			StreamSeq: seq,
			Payload:   &strawpb.StreamFrame_Cancel{Cancel: &strawpb.CancelFrame{Reason: reason}},
		}
	})
}

func (s *c2eStreamSender) publish(build func(uint64) *strawpb.StreamFrame) {
	s.mu.Lock()
	defer s.mu.Unlock()

	frame := build(s.seq)
	if err := s.dispatcher.publishFrame(s.subject, s.in, s.deadline, frame); err != nil {
		slog.Warn("publish stream frame failed", "request_id", s.in.RequestID, "error", err)
	}
	s.seq++
}

func (d *DefaultRequestDispatcher) startStreamingRequestBody(ctx context.Context, subject string, in DispatchInput, deadline time.Time, seq uint64) *requestBodyUpload {
	if in.Request == nil || in.Request.BodyReader == nil {
		return nil
	}

	gate := newTunnelUploadGate(defaultInitialStreamCredit)
	errs := make(chan error, 1)
	upload := &requestBodyUpload{
		gate: gate,
		err:  errs,
		c2e:  &c2eStreamSender{dispatcher: d, subject: subject, in: in, deadline: deadline, seq: seq},
	}

	go func() {
		defer gate.close()
		defer func() { _ = in.Request.BodyReader.Close() }()

		errs <- d.streamRequestBody(ctx, in, upload)
	}()

	return upload
}

func (d *DefaultRequestDispatcher) streamRequestBody(ctx context.Context, in DispatchInput, upload *requestBodyUpload) error {
	buf := make([]byte, d.opts.MaxFrameDataBytes)
	offset := uint64(0)

	for {
		if in.Request.BodySizeBytes >= 0 && offset >= uint64(in.Request.BodySizeBytes) {
			return nil
		}

		credit, ok := upload.gate.takeMax(uint64(len(buf)))
		if !ok {
			return context.Canceled
		}

		n, err := in.Request.BodyReader.Read(buf[:credit])
		if n > 0 {
			chunk := append([]byte(nil), buf[:n]...)
			upload.c2e.data(offset, chunk)
			offset += egressproto.Uint64FromInt(n)
		}

		if egressproto.Uint64FromInt(n) < credit {
			upload.gate.grant(credit - egressproto.Uint64FromInt(n))
		}

		perr := streamingRequestBodyReadError(err)
		if perr != nil {
			return perr
		}

		select {
		case <-ctx.Done():
			return fmt.Errorf("stream request body context: %w", ctx.Err())
		default:
		}
	}
}
