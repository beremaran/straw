package control

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/nats-io/nats.go/jetstream"
)

type failureWindow struct {
	Count     int       `json:"count"`
	StartedAt time.Time `json:"started_at"`
}

func (s *JetStreamRuntimeState) recordWorkerFailure(ctx context.Context, id string, timings WorkerTimings) error {
	worker, exists, err := s.worker(ctx, id)
	if err != nil || !exists {
		return err
	}

	key := s.key("failure", id, worker.SessionID)

	window, revision, err := s.incrementFailureWindow(ctx, key, timings.CooldownWindow)
	if err != nil {
		return err
	}

	if window.Count < timings.CooldownFailureCount {
		return nil
	}

	err = s.put(ctx, s.key("cooldown", id, worker.SessionID), []byte("1"), timings.CooldownDuration)
	if err != nil {
		return err
	}

	err = s.kv.Delete(ctx, key, jetstream.LastRevision(revision))
	if err != nil && !errors.Is(err, jetstream.ErrKeyExists) && !errors.Is(err, jetstream.ErrKeyNotFound) {
		return fmt.Errorf("clear worker failure window: %w", err)
	}

	return nil
}

func (s *JetStreamRuntimeState) incrementFailureWindow(ctx context.Context, key string, duration time.Duration) (failureWindow, uint64, error) {
	for {
		entry, found, getErr := s.get(ctx, key)
		if getErr != nil {
			return failureWindow{}, 0, getErr
		}

		now := time.Now()

		window, ttl, windowErr := nextFailureWindow(entry, found, now, duration)
		if windowErr != nil {
			return failureWindow{}, 0, windowErr
		}

		raw, marshalErr := json.Marshal(window)
		if marshalErr != nil {
			return failureWindow{}, 0, fmt.Errorf("encode worker failure window: %w", marshalErr)
		}

		var (
			revision uint64
			writeErr error
		)

		if found {
			revision, writeErr = s.update(ctx, key, raw, entry.Revision(), ttl)
		} else {
			revision, writeErr = s.kv.Create(ctx, key, raw, jetstream.KeyTTL(ttl))
		}

		if errors.Is(writeErr, jetstream.ErrKeyExists) {
			continue
		}

		if writeErr != nil {
			return failureWindow{}, 0, fmt.Errorf("update worker failure window: %w", writeErr)
		}

		return window, revision, nil
	}
}

func nextFailureWindow(entry jetstream.KeyValueEntry, found bool, now time.Time, duration time.Duration) (failureWindow, time.Duration, error) {
	window := failureWindow{Count: 1, StartedAt: now}
	ttl := duration

	if found {
		err := json.Unmarshal(entry.Value(), &window)
		if err != nil {
			return failureWindow{}, 0, fmt.Errorf("decode worker failure window: %w", err)
		}

		elapsed := now.Sub(window.StartedAt)
		if elapsed >= duration {
			window = failureWindow{Count: 1, StartedAt: now}
		} else {
			window.Count++
			ttl = duration - elapsed
		}
	}

	ttl, err := normalizeRuntimeStateTTL(ttl)
	if err != nil {
		return failureWindow{}, 0, err
	}

	return window, ttl, nil
}

func (s *JetStreamRuntimeState) workerCoolingDown(ctx context.Context, id, sessionID string) (bool, error) {
	_, exists, err := s.get(ctx, s.key("cooldown", id, sessionID))

	return exists, err
}
