package egress

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/nats-io/nats.go"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

type fakeNATSConn struct {
	mu      sync.Mutex
	handler func(subject string, data []byte) (*strawpb.Envelope, error)
}
type cancellationNATSConn struct {
	fakeNATSConn
	started chan struct{}
	release chan struct{}
}

func (c *cancellationNATSConn) Request(string, []byte, time.Duration) (*nats.Msg, error) {
	close(c.started)
	<-c.release

	return &nats.Msg{Data: []byte("reply")}, nil
}

func (c *cancellationNATSConn) RequestWithContext(ctx context.Context, _ string, _ []byte) (*nats.Msg, error) {
	close(c.started)
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-c.release:
		return &nats.Msg{Data: []byte("reply")}, nil
	}
}

func (c *fakeNATSConn) RequestWithContext(ctx context.Context, subject string, data []byte) (*nats.Msg, error) {
	err := ctx.Err()
	if err != nil {
		return nil, err
	}

	c.mu.Lock()
	handler := c.handler
	c.mu.Unlock()

	if handler == nil {
		return nil, errors.New("no handler")
	}

	env, err := handler(subject, data)
	if err != nil {
		return nil, err
	}

	raw, err := MarshalEnvelope(env)
	if err != nil {
		return nil, err
	}

	return &nats.Msg{Data: raw}, nil
}

func (c *fakeNATSConn) Subscribe(string, nats.MsgHandler) (*nats.Subscription, error) {
	return nil, errors.New("subscribe not implemented")
}
func (c *fakeNATSConn) Flush() error { return nil }
func (c *fakeNATSConn) Publish(string, []byte) error {
	return errors.New("publish not implemented")
}

type fakeAssignmentServer struct{}

func newFakeAssignmentServer(string, uint32) (AssignmentServer, error) {
	return fakeAssignmentServer{}, nil
}
func (fakeAssignmentServer) ActiveRequests() uint32 { return 0 }
func (fakeAssignmentServer) Serve(stop <-chan struct{}) error {
	<-stop

	return nil
}

func waitForCondition(t *testing.T, timeout time.Duration, ok func() bool) {
	t.Helper()

	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if ok() {
			return
		}

		time.Sleep(time.Millisecond)
	}

	t.Fatal("condition timed out")
}
