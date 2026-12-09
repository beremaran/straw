package control

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/nats-io/nats.go"

	sdkegress "git.kwilabs.net/straw/straw-monorepo/sdks/go/egress"
)

const (
	RuntimeSnapshotSubject = "straw.v1.config.snapshot"

	RuntimeSnapshotAckSubject        = "straw.v1.config.ack"
	runtimeConfigInvalidationSubject = "straw.v1.config.invalidate"

	republishInterval = 5 * time.Second
)

var (
	errAdminDependencies     = errors.New("runtime admin store, cache, and worker registry are required")
	errConfigVersionNotFound = errors.New("configuration version not found")
	errWorkerIDRequired      = errors.New("worker id is required")
	errWorkerAction          = errors.New("unsupported worker action")
	errInvalidRolloutState   = errors.New("invalid rollout state")
	errAdminTokenRequired    = errors.New("runtime administration requires a non-empty admin token")
)

type snapshotPublisher interface {
	Publish(subject string, data []byte) error
}
type rolloutSubscriber interface {
	Subscribe(subject string, handler nats.MsgHandler) (*nats.Subscription, error)
	Flush() error
}
type RolloutStatus struct {
	ConfigVersion uint64          `json:"config_version"`
	Control       RolloutState    `json:"control"`
	Workers       []WorkerRollout `json:"workers"`
}
type RolloutState string

const (
	RolloutApplied RolloutState = sdkegress.RuntimeConfigStatusApplied

	RolloutPending RolloutState = "pending"
)

type WorkerRollout struct {
	WorkerID string       `json:"worker_id"`
	Status   RolloutState `json:"status"`
}
type AdminService struct {
	store        RuntimeConfigStore
	cache        *ConfigCache
	workers      *WorkerRegistry
	inflight     *InFlightRegistry
	publisher    snapshotPublisher
	mu           sync.Mutex
	activationMu sync.Mutex
	acked        map[string]uint64
}

func NewAdminService(store RuntimeConfigStore, cache *ConfigCache, workers *WorkerRegistry, inflight *InFlightRegistry, publisher snapshotPublisher) (*AdminService, error) {
	if store == nil || cache == nil || workers == nil || inflight == nil {
		return nil, errAdminDependencies
	}

	service := &AdminService{
		store: store, cache: cache, workers: workers, inflight: inflight,
		publisher: publisher, acked: make(map[string]uint64),
	}

	record, err := store.Current()
	if err != nil {
		return nil, fmt.Errorf("load runtime configuration: %w", err)
	}

	prepared, err := prepareRuntimeSnapshot(record.Snapshot)
	if err != nil {
		return nil, fmt.Errorf("validate stored runtime configuration: %w", err)
	}

	service.activate(prepared)

	return service, nil
}

const adminIdentityID = "admin"

func NewAdminAuthenticator(token string) (*Authenticator, error) {
	if strings.TrimSpace(token) == "" {
		return nil, errAdminTokenRequired
	}

	return newAuthenticator(token, Identity{
		APIKeyID:  adminIdentityID,
		ScopeType: ScopeDeployment,
	}), nil
}
