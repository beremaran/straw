package control

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

const (
	runtimeInstanceIDBytes = 12
	instanceDrainTimeout   = 2 * time.Second
	runtimeMarkerTTL       = time.Minute
)

var (
	errRuntimeStateKeyTTLUnsupported = errors.New("runtime-state bucket does not support per-key TTL")
	errRuntimeStateKeyTTLInvalid     = errors.New("runtime-state TTL must be at least one second")
)

type RuntimeState interface {
	Ping(ctx context.Context) error
	workerStore
	getSticky(ctx context.Context, sessionID string) (string, bool, error)
	setSticky(ctx context.Context, sessionID, workerID string, ttl time.Duration) error
	claimRequest(ctx context.Context, requestID, owner string, ttl time.Duration) (bool, error)
	renewRequest(ctx context.Context, requestID, owner string, ttl time.Duration) (bool, error)
	releaseRequest(ctx context.Context, requestID, owner string) error
	requests(ctx context.Context) ([]InFlightRequest, error)
	requestOwner(ctx context.Context, requestID string) (string, bool, error)
	touchInstance(ctx context.Context, instanceID, state string, ttl time.Duration) error
}
type JetStreamRuntimeState struct {
	kv     jetstream.KeyValue
	js     jetstream.JetStream
	prefix string
}

var _ RuntimeState = (*JetStreamRuntimeState)(nil)

func NewJetStreamRuntimeState(ctx context.Context, conn *nats.Conn, bucket, prefix string) (*JetStreamRuntimeState, error) {
	if conn == nil {
		return nil, errors.New("nats connection is required")
	}

	js, err := jetstream.New(conn)
	if err != nil {
		return nil, fmt.Errorf("open JetStream: %w", err)
	}

	kv, err := js.KeyValue(ctx, bucket)
	if errors.Is(err, jetstream.ErrBucketNotFound) {
		kv, err = js.CreateKeyValue(ctx, jetstream.KeyValueConfig{
			Bucket: bucket, Description: "Straw expiring runtime coordination", History: 1,
			Storage: jetstream.FileStorage, LimitMarkerTTL: runtimeMarkerTTL,
		})
	}

	if err != nil {
		return nil, fmt.Errorf("open runtime-state bucket: %w", err)
	}

	status, err := kv.Status(ctx)
	if err != nil {
		return nil, fmt.Errorf("read runtime-state bucket status: %w", err)
	}

	if status.LimitMarkerTTL() == 0 {
		return nil, fmt.Errorf("%w: %q", errRuntimeStateKeyTTLUnsupported, bucket)
	}

	return &JetStreamRuntimeState{kv: kv, js: js, prefix: strings.TrimSuffix(prefix, ".") + "."}, nil
}

func (s *JetStreamRuntimeState) Ping(ctx context.Context) error {
	_, err := s.kv.Status(ctx)
	if err != nil {
		return fmt.Errorf("check JetStream runtime state: %w", err)
	}

	return nil
}

func (s *JetStreamRuntimeState) key(parts ...string) string {
	return s.prefix + strings.Join(parts, ".")
}

func (s *JetStreamRuntimeState) get(ctx context.Context, key string) (jetstream.KeyValueEntry, bool, error) {
	entry, err := s.kv.Get(ctx, key)
	if errors.Is(err, jetstream.ErrKeyNotFound) {
		return nil, false, nil
	}

	if err != nil {
		return nil, false, fmt.Errorf("read runtime-state key: %w", err)
	}

	return entry, true, nil
}

func (s *JetStreamRuntimeState) put(ctx context.Context, key string, value []byte, ttl time.Duration) error {
	ttl, err := normalizeRuntimeStateTTL(ttl)
	if err != nil {
		return err
	}

	for {
		entry, exists, err := s.get(ctx, key)
		if err != nil {
			return err
		}

		if !exists {
			_, err = s.kv.Create(ctx, key, value, jetstream.KeyTTL(ttl))
			if errors.Is(err, jetstream.ErrKeyExists) {
				continue
			}

			if err != nil {
				return fmt.Errorf("create runtime-state key: %w", err)
			}

			return nil
		}

		_, err = s.update(ctx, key, value, entry.Revision(), ttl)
		if errors.Is(err, jetstream.ErrKeyExists) {
			continue
		}

		if err != nil {
			return fmt.Errorf("update runtime-state key: %w", err)
		}

		return nil
	}
}

func normalizeRuntimeStateTTL(ttl time.Duration) (time.Duration, error) {
	if ttl < time.Second {
		return 0, errRuntimeStateKeyTTLInvalid
	}

	if remainder := ttl % time.Second; remainder != 0 {
		ttl = ttl.Truncate(time.Second) + time.Second
	}

	return ttl, nil
}
