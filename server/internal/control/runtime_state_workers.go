package control

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

func (s *JetStreamRuntimeState) update(ctx context.Context, key string, value []byte, revision uint64, ttl time.Duration) (uint64, error) {
	ttl, err := normalizeRuntimeStateTTL(ttl)
	if err != nil {
		return 0, err
	}

	ack, err := s.js.PublishMsg(ctx, &nats.Msg{
		Subject: "$KV." + s.kv.Bucket() + "." + key,
		Data:    value,
	}, jetstream.WithExpectStream("KV_"+s.kv.Bucket()), jetstream.WithExpectLastSequencePerSubject(revision), jetstream.WithMsgTTL(ttl))
	if err != nil {
		return 0, fmt.Errorf("publish runtime-state key update: %w", err)
	}

	return ack.Sequence, nil
}

func (s *JetStreamRuntimeState) putWorker(ctx context.Context, id string, worker workerSession, ttl time.Duration) error {
	raw, err := json.Marshal(worker)
	if err != nil {
		return fmt.Errorf("encode shared worker: %w", err)
	}

	return s.put(ctx, s.key("worker", id), raw, ttl)
}

func (s *JetStreamRuntimeState) worker(ctx context.Context, id string) (workerSession, bool, error) {
	entry, exists, err := s.get(ctx, s.key("worker", id))
	if err != nil || !exists {
		return workerSession{}, exists, err
	}

	var worker workerSession

	err = json.Unmarshal(entry.Value(), &worker)
	if err != nil {
		return workerSession{}, false, fmt.Errorf("decode shared worker: %w", err)
	}

	return worker, true, nil
}

func (s *JetStreamRuntimeState) heartbeatWorker(ctx context.Context, id, sessionID string, worker workerSession, ttl time.Duration) (bool, error) {
	entry, exists, err := s.get(ctx, s.key("worker", id))
	if err != nil || !exists {
		return false, err
	}

	var current workerSession

	err = json.Unmarshal(entry.Value(), &current)
	if err != nil {
		return false, fmt.Errorf("decode shared worker heartbeat: %w", err)
	}

	if current.SessionID != sessionID {
		return false, nil
	}

	raw, err := json.Marshal(worker)
	if err != nil {
		return false, fmt.Errorf("encode shared worker heartbeat: %w", err)
	}

	_, err = s.update(ctx, s.key("worker", id), raw, entry.Revision(), ttl)
	if errors.Is(err, jetstream.ErrKeyExists) {
		return false, nil
	}

	if err != nil {
		return false, fmt.Errorf("update shared worker heartbeat: %w", err)
	}

	return true, nil
}

func (s *JetStreamRuntimeState) workers(ctx context.Context) (map[string]workerSession, error) {
	keys, err := s.kv.Keys(ctx)
	if err != nil {
		return nil, fmt.Errorf("list runtime-state keys: %w", err)
	}

	prefix := s.key("worker", "")
	workers := make(map[string]workerSession)

	for _, key := range keys {
		if !strings.HasPrefix(key, prefix) {
			continue
		}

		id := strings.TrimPrefix(key, prefix)

		worker, exists, getErr := s.worker(ctx, id)
		if getErr != nil {
			return nil, getErr
		}

		if exists {
			workers[id] = worker
		}
	}

	return workers, nil
}
