package egress

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"time"
)

func setReady(ready *atomic.Bool, v bool) {
	if ready != nil {
		ready.Store(v)
	}
}

func request(ctx context.Context, conn NATSConn, subject string, raw []byte, timeout time.Duration) ([]byte, error) {
	requestCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	msg, err := conn.RequestWithContext(requestCtx, subject, raw)
	if err != nil {
		return nil, fmt.Errorf("request %s: %w", subject, err)
	}

	return msg.Data, nil
}

func capacityFromConcurrency(activeRequests, maxConcurrency uint32) uint32 {
	if maxConcurrency == 0 {
		return 0
	}

	if activeRequests >= maxConcurrency {
		return 0
	}

	return maxConcurrency - activeRequests
}

var (
	errRegisterAckMissing        = errors.New("register ack missing")
	errRegistrationRejected      = errors.New("registration rejected")
	errRegistrationNoSession     = errors.New("registration accepted without session id")
	errHeartbeatAckMissing       = errors.New("heartbeat ack missing")
	errHeartbeatRejected         = errors.New("heartbeat rejected")
	errConnRequired              = errors.New("nats connection is required")
	errAssignmentFactoryRequired = errors.New("assignment factory is required")
)
