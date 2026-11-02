package control

import (
	"context"
	"testing"
	"time"

	"github.com/nats-io/nats.go"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

func TestDispatchFrameHandlerReturnsWhenReaderStops(t *testing.T) {
	frames := make(chan *strawpb.StreamFrame, defaultRequestFrameBuffer)
	for range defaultRequestFrameBuffer {
		frames <- &strawpb.StreamFrame{}
	}

	ctx, cancel := context.WithCancel(context.Background())
	handler := dispatchFrameHandler(ctx, frames, 0)
	done := make(chan struct{})
	go func() {
		handler(&nats.Msg{})
		close(done)
	}()
	cancel()

	select {
	case <-done:
	case <-time.After(100 * time.Millisecond):
		t.Error("NATS callback stayed blocked after the request reader stopped")
		<-frames
		select {
		case <-done:
		case <-time.After(time.Second):
			t.Fatal("NATS callback did not finish after the reader drained a frame")
		}
	}
}
