package control

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/nats-io/nats.go/jetstream"
)

type requestOwnerRecord struct {
	Owner string `json:"owner"`
}

func (s *JetStreamRuntimeState) claimRequest(ctx context.Context, requestID, owner string, ttl time.Duration) (bool, error) {
	ttl, err := normalizeRuntimeStateTTL(ttl)
	if err != nil {
		return false, err
	}

	raw, err := json.Marshal(requestOwnerRecord{Owner: owner})
	if err != nil {
		return false, fmt.Errorf("encode request owner: %w", err)
	}

	_, err = s.kv.Create(ctx, s.key("request", requestID), raw, jetstream.KeyTTL(ttl.Round(time.Second)))
	if errors.Is(err, jetstream.ErrKeyExists) {
		return false, nil
	}

	if err != nil {
		return false, fmt.Errorf("claim shared request: %w", err)
	}

	return true, nil
}

func (s *JetStreamRuntimeState) renewRequest(ctx context.Context, requestID, owner string, ttl time.Duration) (bool, error) {
	key := s.key("request", requestID)

	entry, exists, err := s.get(ctx, key)
	if err != nil || !exists {
		return false, err
	}

	var record requestOwnerRecord

	err = json.Unmarshal(entry.Value(), &record)
	if err != nil {
		return false, fmt.Errorf("decode request owner: %w", err)
	}

	if record.Owner != owner {
		return false, nil
	}

	_, err = s.update(ctx, key, entry.Value(), entry.Revision(), ttl)
	if errors.Is(err, jetstream.ErrKeyExists) {
		return false, nil
	}

	if err != nil {
		return false, fmt.Errorf("renew shared request: %w", err)
	}

	return true, nil
}

func (s *JetStreamRuntimeState) releaseRequest(ctx context.Context, requestID, owner string) error {
	key := s.key("request", requestID)

	entry, exists, err := s.get(ctx, key)
	if err != nil || !exists {
		return err
	}

	var record requestOwnerRecord

	err = json.Unmarshal(entry.Value(), &record)
	if err != nil {
		return fmt.Errorf("decode request owner: %w", err)
	}

	if record.Owner != owner {
		return nil
	}

	err = s.kv.Delete(ctx, key, jetstream.LastRevision(entry.Revision()))
	if err != nil && !errors.Is(err, jetstream.ErrKeyNotFound) {
		return fmt.Errorf("release shared request: %w", err)
	}

	return nil
}

func (s *JetStreamRuntimeState) requestOwner(ctx context.Context, requestID string) (string, bool, error) {
	entry, exists, err := s.get(ctx, s.key("request", requestID))
	if err != nil || !exists {
		return "", exists, err
	}

	var record requestOwnerRecord

	err = json.Unmarshal(entry.Value(), &record)
	if err != nil {
		return "", false, fmt.Errorf("decode request owner: %w", err)
	}

	return record.Owner, true, nil
}

func (s *JetStreamRuntimeState) requests(ctx context.Context) ([]InFlightRequest, error) {
	keys, err := s.kv.Keys(ctx)
	if err != nil {
		return nil, fmt.Errorf("list shared requests: %w", err)
	}

	prefix := s.key("request", "")

	requests := make([]InFlightRequest, 0, len(keys))
	for _, key := range keys {
		if !strings.HasPrefix(key, prefix) {
			continue
		}

		entry, exists, getErr := s.get(ctx, key)
		if getErr != nil {
			return nil, getErr
		}

		if !exists {
			continue
		}

		var record requestOwnerRecord

		err = json.Unmarshal(entry.Value(), &record)
		if err != nil {
			return nil, fmt.Errorf("decode shared request: %w", err)
		}

		if record.Owner == "" {
			continue
		}

		requests = append(requests, InFlightRequest{RequestID: strings.TrimPrefix(key, prefix)})
	}

	return requests, nil
}

func (s *JetStreamRuntimeState) touchInstance(ctx context.Context, id, state string, ttl time.Duration) error {
	return s.put(ctx, s.key("instance", id), []byte(state), ttl)
}
