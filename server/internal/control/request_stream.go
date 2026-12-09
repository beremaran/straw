package control

import (
	"fmt"
	"sync"
	"time"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
	sdkegress "git.kwilabs.net/straw/straw-monorepo/sdks/go/egress"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/config"
)

type requestBodyUpload struct {
	gate *tunnelUploadGate
	err  <-chan error
	c2e  *c2eStreamSender
}
type tunnelUploadGate struct {
	mu     sync.Mutex
	credit uint64
	wake   chan struct{}
	closed bool
}

func newTunnelUploadGate(initial uint64) *tunnelUploadGate {
	return &tunnelUploadGate{credit: initial, wake: make(chan struct{}, 1)}
}

func (g *tunnelUploadGate) grant(bytes uint64) {
	if bytes == 0 {
		return
	}

	g.mu.Lock()
	g.credit += bytes
	g.mu.Unlock()

	select {
	case g.wake <- struct{}{}:
	default:
	}
}

func (g *tunnelUploadGate) takeMax(maxBytes uint64) (uint64, bool) {
	for {
		g.mu.Lock()
		if g.closed {
			g.mu.Unlock()

			return 0, false
		}

		if g.credit > 0 {
			bytes := min(g.credit, maxBytes)
			g.credit -= bytes
			g.mu.Unlock()

			return bytes, true
		}
		g.mu.Unlock()

		<-g.wake
	}
}

func (g *tunnelUploadGate) close() {
	g.mu.Lock()
	g.closed = true
	g.mu.Unlock()

	select {
	case g.wake <- struct{}{}:
	default:
	}
}

func (d *DefaultRequestDispatcher) publishFrame(subject string, in DispatchInput, deadline time.Time, frame *strawpb.StreamFrame) error {
	env := &strawpb.Envelope{
		RequestId:      in.RequestID,
		DeploymentId:   config.DefaultDeploymentID,
		DeadlineUnixMs: deadline.UnixMilli(),
		ProtocolMajor:  ProtocolMajor,
		ProtocolMinor:  in.ProtocolMinor,
		Attempt:        defaultRequestAttempt,
		Payload:        &strawpb.Envelope_StreamFrame{StreamFrame: frame},
	}

	raw, err := sdkegress.MarshalEnvelope(env)
	if err != nil {
		return fmt.Errorf("marshal stream frame: %w", err)
	}

	err = d.opts.NATS.Publish(subject, raw)
	if err != nil {
		return fmt.Errorf("publish stream frame: %w", err)
	}

	return nil
}
