package egress

import (
	"context"
	"fmt"
	"sync"
	"time"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

type Worker struct {
	conn      NATSConn
	id        Identity
	executor  Executor
	bodyRefs  BodyRefResolver
	tunnels   TunnelOpener
	sessionID string

	maxConcurrency uint32
	supportedModes []strawpb.RequestMode

	mu       sync.Mutex
	active   uint32
	draining bool
	cancels  map[string]context.CancelFunc

	wg sync.WaitGroup
}
type WorkerOptions struct {
	Conn           NATSConn
	Identity       Identity
	Executor       Executor
	BodyRefs       BodyRefResolver
	Tunnels        TunnelOpener
	SessionID      string
	MaxConcurrency uint32
	SupportedModes []strawpb.RequestMode
}

func NewWorker(opts WorkerOptions) (*Worker, error) {
	if opts.Conn == nil {
		return nil, errConnRequired
	}

	if opts.Executor == nil {
		return nil, errExecutorRequired
	}

	err := ValidateSubjectToken(opts.SessionID)
	if err != nil {
		return nil, fmt.Errorf("session_id: %w", err)
	}

	modes := opts.SupportedModes
	if len(modes) == 0 {
		modes = []strawpb.RequestMode{strawpb.RequestMode_REQUEST_MODE_DECODED_HTTP}
	}

	return &Worker{
		conn:           opts.Conn,
		id:             opts.Identity,
		executor:       opts.Executor,
		bodyRefs:       opts.BodyRefs,
		tunnels:        opts.Tunnels,
		sessionID:      opts.SessionID,
		maxConcurrency: opts.MaxConcurrency,
		supportedModes: modes,
		cancels:        make(map[string]context.CancelFunc),
	}, nil
}

func (w *Worker) ActiveRequests() uint32 {
	w.mu.Lock()
	defer w.mu.Unlock()

	return w.active
}

func (w *Worker) SetDraining(draining bool) {
	w.mu.Lock()
	w.draining = draining
	w.mu.Unlock()
}

func (w *Worker) Draining() bool {
	w.mu.Lock()
	defer w.mu.Unlock()

	return w.draining
}

func (w *Worker) Serve(stop <-chan struct{}) error {
	subject, err := AssignmentSubject(w.id.WorkerID, w.sessionID)
	if err != nil {
		return fmt.Errorf("assignment subject: %w", err)
	}

	sub, err := w.conn.Subscribe(subject, w.handleAssign)
	if err != nil {
		return fmt.Errorf("subscribe assignment: %w", err)
	}

	err = w.conn.Flush()
	if err != nil {
		_ = sub.Unsubscribe()

		return fmt.Errorf("flush assignment subscription: %w", err)
	}

	<-stop
	w.mu.Lock()
	w.draining = true
	w.mu.Unlock()

	_ = sub.Unsubscribe()

	drained := make(chan struct{})

	go func() {
		w.wg.Wait()
		close(drained)
	}()

	select {
	case <-drained:
	case <-time.After(workerDrainTimeout):
		w.abandonInFlight()
		<-drained
	}

	return nil
}

func (w *Worker) abandonInFlight() {
	w.mu.Lock()

	cancels := make([]context.CancelFunc, 0, len(w.cancels))
	for _, cancel := range w.cancels {
		cancels = append(cancels, cancel)
	}
	w.mu.Unlock()

	for _, cancel := range cancels {
		cancel()
	}
}
