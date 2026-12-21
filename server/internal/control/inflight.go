package control

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"github.com/nats-io/nats.go"
)

const leaseRefreshDivisor = 3

type InFlightRegistry struct {
	mu             sync.Mutex
	entries        map[string]inFlightEntry
	shared         RuntimeState
	instanceID     string
	ttl            time.Duration
	publisher      snapshotPublisher
	sharedFailures atomic.Uint64
}

type inFlightEntry struct {
	cancel func()
}

func NewInFlightRegistry() *InFlightRegistry {
	return &InFlightRegistry{entries: make(map[string]inFlightEntry)}
}

func NewSharedInFlightRegistry(state RuntimeState, instanceID string, ttl time.Duration, publisher snapshotPublisher) *InFlightRegistry {
	return &InFlightRegistry{entries: make(map[string]inFlightEntry), shared: state, instanceID: instanceID, ttl: ttl, publisher: publisher}
}

func (r *InFlightRegistry) SetupRemoteCancellation(conn *nats.Conn) error {
	if r.shared == nil {
		return nil
	}

	_, err := conn.Subscribe(remoteCancelSubject(r.instanceID), func(msg *nats.Msg) { cancelLocal(r, string(msg.Data)) })
	if err != nil {
		return fmt.Errorf("subscribe remote cancellation: %w", err)
	}

	err = conn.Flush()
	if err != nil {
		return fmt.Errorf("flush remote cancellation subscription: %w", err)
	}

	return nil
}

func remoteCancelSubject(instanceID string) string {
	return "straw.v1.control." + instanceID + ".cancel"
}

type InFlightRequest struct {
	RequestID string `json:"request_id"`
}

func (r *InFlightRegistry) Register(ctx context.Context, requestID string, cancel func()) {
	r.mu.Lock()
	r.entries[requestID] = inFlightEntry{cancel: cancel}
	r.mu.Unlock()

	if r.shared != nil {
		ok, err := r.shared.claimRequest(ctx, requestID, r.instanceID, r.ttl)
		if err != nil || !ok {
			cancelLocal(r, requestID)
			r.mu.Lock()
			delete(r.entries, requestID)
			r.mu.Unlock()

			return
		}

		go renewInFlight(ctx, r, requestID)
	}
}

func (r *InFlightRegistry) Cancel(ctx context.Context, requestID string) bool {
	if cancelLocal(r, requestID) {
		return true
	}

	if r.shared == nil {
		return false
	}

	owner, ok, err := r.shared.requestOwner(ctx, requestID)
	if err != nil || !ok || owner == "" || r.publisher == nil {
		return false
	}

	return r.publisher.Publish(remoteCancelSubject(owner), []byte(requestID)) == nil
}

func (r *InFlightRegistry) Requests(ctx context.Context) []InFlightRequest {
	if r.shared != nil {
		out, err := r.shared.requests(ctx)
		if err != nil {
			r.recordSharedFailure("shared in-flight request list failed", err)

			return nil
		}

		return out
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	out := make([]InFlightRequest, 0, len(r.entries))
	for id := range r.entries {
		out = append(out, InFlightRequest{RequestID: id})
	}

	return out
}

func (r *InFlightRegistry) Deregister(ctx context.Context, requestID string) {
	r.mu.Lock()
	delete(r.entries, requestID)
	r.mu.Unlock()

	if r.shared != nil {
		if err := r.shared.releaseRequest(ctx, requestID, r.instanceID); err != nil {
			r.recordSharedFailure("release shared in-flight request failed", err)
		}
	}
}

func (r *InFlightRegistry) recordSharedFailure(message string, err error) {
	r.sharedFailures.Add(1)
	slog.Warn(message, "error", err)
}

func (r *InFlightRegistry) SharedStoreFailures() uint64 {
	return r.sharedFailures.Load()
}

func renewInFlight(ctx context.Context, registry *InFlightRegistry, requestID string) {
	interval := registry.ttl / leaseRefreshDivisor
	if interval <= 0 {
		return
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			ok, err := registry.shared.renewRequest(ctx, requestID, registry.instanceID, registry.ttl)
			if err != nil || !ok {
				cancelLocal(registry, requestID)

				return
			}
		}
	}
}

func cancelLocal(registry *InFlightRegistry, requestID string) bool {
	registry.mu.Lock()
	entry, ok := registry.entries[requestID]
	registry.mu.Unlock()

	if ok && entry.cancel != nil {
		entry.cancel()
	}

	return ok
}
