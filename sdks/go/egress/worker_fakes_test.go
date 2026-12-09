package egress

import (
	"context"
	"errors"
	"net"
	"sync"
	"testing"
	"time"

	"github.com/nats-io/nats.go"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

type assignmentFakeConn struct {
	mu          sync.Mutex
	subscribed  []string
	flushes     int
	published   []*strawpb.StreamFrame
	envelopes   []*strawpb.Envelope
	publishCh   chan *strawpb.StreamFrame
	subHandlers map[string]nats.MsgHandler
}

func newAssignmentFakeConn() *assignmentFakeConn {
	return &assignmentFakeConn{publishCh: make(chan *strawpb.StreamFrame, 16), subHandlers: make(map[string]nats.MsgHandler)}
}

func (c *assignmentFakeConn) RequestWithContext(context.Context, string, []byte) (*nats.Msg, error) {
	return nil, errors.New("request not implemented")
}

func (c *assignmentFakeConn) Subscribe(subject string, cb nats.MsgHandler) (*nats.Subscription, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.subscribed = append(c.subscribed, subject)
	c.subHandlers[subject] = cb

	return &nats.Subscription{}, nil
}

func (c *assignmentFakeConn) Flush() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.flushes++

	return nil
}

func (c *assignmentFakeConn) Publish(_ string, raw []byte) error {
	env, err := UnmarshalEnvelope(raw)
	if err != nil {
		return err
	}
	frame := env.GetStreamFrame()
	c.mu.Lock()
	c.published = append(c.published, frame)
	c.envelopes = append(c.envelopes, env)
	c.mu.Unlock()
	c.publishCh <- frame

	return nil
}

func (c *assignmentFakeConn) nextFrame(t *testing.T) *strawpb.StreamFrame {
	t.Helper()
	select {
	case frame := <-c.publishCh:
		return frame
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for published frame")

		return nil
	}
}

type scriptedExecutor struct {
	result          []*strawpb.StreamFrame
	stream          []*strawpb.StreamFrame
	block           chan struct{}
	started         chan struct{}
	outboundProfile string
}

func (e *scriptedExecutor) Execute(ctx context.Context, _ *strawpb.RequestStart, _ []byte, _ uint32, send func(*strawpb.StreamFrame)) []*strawpb.StreamFrame {
	if e.started != nil {
		close(e.started)
	}
	if send != nil {
		send(&strawpb.StreamFrame{Payload: &strawpb.StreamFrame_OutboundStart{OutboundStart: &strawpb.OutboundStartFrame{TargetHost: "example.com", TargetPort: 80, ExecutedFingerprintProfile: e.outboundProfile}}})
		for _, frame := range e.stream {
			send(frame)
		}
	}
	if e.block != nil {
		select {
		case <-ctx.Done():
			return []*strawpb.StreamFrame{{Payload: &strawpb.StreamFrame_Error{Error: &strawpb.ErrorFrame{Code: strawpb.ErrorCode_ERROR_CODE_CANCELLED}}}}
		case <-e.block:
		}
	}

	return e.result
}

type fakeTunnelOpener struct {
	conn   net.Conn
	target TunnelTarget
	err    *strawpb.ErrorFrame
}

func (o fakeTunnelOpener) OpenTunnel(context.Context, *strawpb.RequestStart) (net.Conn, TunnelTarget, *strawpb.ErrorFrame) {
	return o.conn, o.target, o.err
}
