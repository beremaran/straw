package control

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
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

// RuntimeState is the shared coordination boundary for multi-Control deployments.
type RuntimeState interface {
	Ping(ctx context.Context) error
	putWorker(ctx context.Context, workerID string, worker sharedWorker, ttl time.Duration) error
	worker(ctx context.Context, workerID string) (sharedWorker, bool, error)
	heartbeatWorker(ctx context.Context, workerID, sessionID string, worker sharedWorker, ttl time.Duration) (bool, error)
	workers(ctx context.Context) (map[string]sharedWorker, error)
	recordWorkerFailure(ctx context.Context, workerID string, timings WorkerTimings) error
	workerCoolingDown(ctx context.Context, workerID, sessionID string) (bool, error)
	getSticky(ctx context.Context, deploymentID, sessionID string) (string, bool, error)
	setSticky(ctx context.Context, deploymentID, sessionID, workerID string, ttl time.Duration) error
	claimRequest(ctx context.Context, requestID, deploymentID, owner string, ttl time.Duration) (bool, error)
	renewRequest(ctx context.Context, requestID, owner string, ttl time.Duration) (bool, error)
	releaseRequest(ctx context.Context, requestID, owner string) error
	requests(ctx context.Context) ([]InFlightRequest, error)
	requestOwner(ctx context.Context, requestID string) (string, bool, error)
	touchInstance(ctx context.Context, instanceID, state string, ttl time.Duration) error
}

type sharedWorker struct {
	SessionID                    string               `json:"session_id"`
	ExecutorType                 string               `json:"executor_type"`
	SupportedProtocolMinor       uint32               `json:"supported_protocol_minor,omitempty"`
	ProtocolMinor                uint32               `json:"protocol_minor,omitempty"`
	Pools                        []AllowedPool        `json:"pools"`
	Tags                         []string             `json:"tags,omitempty"`
	Countries                    []string             `json:"countries,omitempty"`
	Regions                      []string             `json:"regions,omitempty"`
	IPTypes                      []string             `json:"ip_types,omitempty"`
	IngressModes                 []string             `json:"ingress_modes,omitempty"`
	SupportedFingerprintProfiles []string             `json:"supported_fingerprint_profiles,omitempty"`
	MaxConcurrency               uint32               `json:"max_concurrency"`
	ActiveRequests               uint32               `json:"active_requests"`
	AvailableCapacity            uint32               `json:"available_capacity"`
	Health                       strawpb.WorkerHealth `json:"health"`
	Draining                     bool                 `json:"draining"`
	RegisteredAt                 time.Time            `json:"registered_at"`
	LastHeartbeat                time.Time            `json:"last_heartbeat"`
	HasHeartbeat                 bool                 `json:"has_heartbeat"`
}

func sharedFromSession(s *workerSession) sharedWorker {
	return sharedWorker{
		SessionID: s.sessionID, ExecutorType: s.executorType, SupportedProtocolMinor: s.supportedProtocolMinor,
		ProtocolMinor: s.protocolMinor, Pools: s.pools, Tags: s.tags,
		Countries: s.countries, Regions: s.regions, IPTypes: s.ipTypes, IngressModes: s.ingressModes,
		SupportedFingerprintProfiles: s.supportedFingerprintProfiles, MaxConcurrency: s.maxConcurrency,
		ActiveRequests: s.activeRequests, AvailableCapacity: s.availableCapacity, Health: s.health,
		Draining: s.draining, RegisteredAt: s.registeredAt, LastHeartbeat: s.lastHeartbeat, HasHeartbeat: s.hasHeartbeat,
	}
}

func (w sharedWorker) session() *workerSession {
	return &workerSession{
		sessionID: w.SessionID, executorType: w.ExecutorType, supportedProtocolMinor: w.SupportedProtocolMinor,
		protocolMinor: w.ProtocolMinor, pools: w.Pools, tags: w.Tags,
		countries: w.Countries, regions: w.Regions, ipTypes: w.IPTypes, ingressModes: w.IngressModes,
		supportedFingerprintProfiles: w.SupportedFingerprintProfiles, maxConcurrency: w.MaxConcurrency,
		activeRequests: w.ActiveRequests, availableCapacity: w.AvailableCapacity, health: w.Health,
		draining: w.Draining, registeredAt: w.RegisteredAt, lastHeartbeat: w.LastHeartbeat, hasHeartbeat: w.HasHeartbeat,
	}
}

// JetStreamRuntimeState stores expiring coordination records in JetStream KV.
type JetStreamRuntimeState struct {
	kv     jetstream.KeyValue
	js     jetstream.JetStream
	prefix string
}

// NewJetStreamRuntimeState opens the expiring runtime-state bucket.
func NewJetStreamRuntimeState(ctx context.Context, conn *nats.Conn, bucket, prefix string) (*JetStreamRuntimeState, error) {
	if conn == nil {
		return nil, errRuntimeNATSRequired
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

// Ping verifies that the runtime-state bucket is reachable.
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

func (s *JetStreamRuntimeState) update(ctx context.Context, key string, value []byte, revision uint64, ttl time.Duration) (uint64, error) {
	ttl, err := normalizeRuntimeStateTTL(ttl)
	if err != nil {
		return 0, err
	}

	// KeyTTL is only available on Create, so publish updates with a fresh Nats-TTL.
	ack, err := s.js.PublishMsg(ctx, &nats.Msg{
		Subject: "$KV." + s.kv.Bucket() + "." + key,
		Data:    value,
	}, jetstream.WithExpectStream("KV_"+s.kv.Bucket()), jetstream.WithExpectLastSequencePerSubject(revision), jetstream.WithMsgTTL(ttl))
	if err != nil {
		return 0, fmt.Errorf("publish runtime-state key update: %w", err)
	}

	return ack.Sequence, nil
}

func (s *JetStreamRuntimeState) putWorker(ctx context.Context, id string, worker sharedWorker, ttl time.Duration) error {
	raw, err := json.Marshal(worker)
	if err != nil {
		return fmt.Errorf("encode shared worker: %w", err)
	}

	return s.put(ctx, s.key("worker", id), raw, ttl)
}

func (s *JetStreamRuntimeState) worker(ctx context.Context, id string) (sharedWorker, bool, error) {
	entry, exists, err := s.get(ctx, s.key("worker", id))
	if err != nil || !exists {
		return sharedWorker{}, exists, err
	}

	var worker sharedWorker

	err = json.Unmarshal(entry.Value(), &worker)
	if err != nil {
		return sharedWorker{}, false, fmt.Errorf("decode shared worker: %w", err)
	}

	return worker, true, nil
}

func (s *JetStreamRuntimeState) heartbeatWorker(ctx context.Context, id, sessionID string, worker sharedWorker, ttl time.Duration) (bool, error) {
	entry, exists, err := s.get(ctx, s.key("worker", id))
	if err != nil || !exists {
		return false, err
	}

	var current sharedWorker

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

func (s *JetStreamRuntimeState) workers(ctx context.Context) (map[string]sharedWorker, error) {
	keys, err := s.kv.Keys(ctx)
	if err != nil {
		return nil, fmt.Errorf("list runtime-state keys: %w", err)
	}

	prefix := s.key("worker", "")
	workers := make(map[string]sharedWorker)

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

func encodeKeyPart(value string) string {
	return base64.RawURLEncoding.EncodeToString([]byte(value))
}

func (s *JetStreamRuntimeState) getSticky(ctx context.Context, deploymentID, sessionID string) (string, bool, error) {
	entry, exists, err := s.get(ctx, s.key("sticky", encodeKeyPart(deploymentID), encodeKeyPart(sessionID)))
	if err != nil || !exists {
		return "", exists, err
	}

	return string(entry.Value()), true, nil
}

func (s *JetStreamRuntimeState) setSticky(ctx context.Context, deploymentID, sessionID, workerID string, ttl time.Duration) error {
	return s.put(ctx, s.key("sticky", encodeKeyPart(deploymentID), encodeKeyPart(sessionID)), []byte(workerID), ttl)
}

type sharedStickyBackend struct{ state RuntimeState }

// NewSharedStickyBackend adapts shared runtime state to the routing interface.
func NewSharedStickyBackend(state RuntimeState) StickyBackend {
	return sharedStickyBackend{state: state}
}

func (s sharedStickyBackend) Get(ctx context.Context, deploymentID, sessionID string) (string, bool, error) {
	return s.state.getSticky(ctx, deploymentID, sessionID)
}

func (s sharedStickyBackend) Set(ctx context.Context, deploymentID, sessionID, workerID string, ttl time.Duration) error {
	return s.state.setSticky(ctx, deploymentID, sessionID, workerID, ttl)
}

func (s sharedStickyBackend) Refresh(ctx context.Context, deploymentID, sessionID, workerID string, ttl time.Duration) error {
	return s.Set(ctx, deploymentID, sessionID, workerID, ttl)
}

type requestOwnerRecord struct {
	Owner        string `json:"owner"`
	DeploymentID string `json:"deployment_id"`
}

func (s *JetStreamRuntimeState) claimRequest(ctx context.Context, requestID, deploymentID, owner string, ttl time.Duration) (bool, error) {
	ttl, err := normalizeRuntimeStateTTL(ttl)
	if err != nil {
		return false, err
	}

	raw, err := json.Marshal(requestOwnerRecord{Owner: owner, DeploymentID: deploymentID})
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

		requests = append(requests, InFlightRequest{RequestID: strings.TrimPrefix(key, prefix), DeploymentID: record.DeploymentID})
	}

	return requests, nil
}

func (s *JetStreamRuntimeState) touchInstance(ctx context.Context, id, state string, ttl time.Duration) error {
	return s.put(ctx, s.key("instance", id), []byte(state), ttl)
}

// NewRuntimeInstanceID generates a process-unique fencing identity.
func NewRuntimeInstanceID() (string, error) {
	b := make([]byte, runtimeInstanceIDBytes)

	_, err := rand.Read(b)
	if err != nil {
		return "", fmt.Errorf("read instance id randomness: %w", err)
	}

	return "control-" + hex.EncodeToString(b), nil
}

// RunInstanceLease advertises active/draining lifecycle with an expiring KV entry.
func RunInstanceLease(ctx context.Context, state RuntimeState, instanceID string, ttl time.Duration) {
	touch := func(ctx context.Context, status string) { _ = state.touchInstance(ctx, instanceID, status, ttl) }
	touch(ctx, "active")

	interval := ttl / leaseRefreshDivisor
	if interval <= 0 {
		interval = time.Second
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			drainCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), min(ttl/leaseRefreshDivisor, instanceDrainTimeout))
			touch(drainCtx, "draining")
			cancel()

			return
		case <-ticker.C:
			touch(ctx, "active")
		}
	}
}
