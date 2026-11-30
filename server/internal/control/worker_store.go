package control

import (
	"context"
	"sync"
	"time"
)

type memoryWorkerStore struct {
	mu        sync.Mutex
	sessions  map[string]workerSession
	expires   map[string]time.Time
	failures  map[string][]time.Time
	cooldowns map[string]time.Time
	now       func() time.Time
}

var _ workerStore = (*memoryWorkerStore)(nil)

func newMemoryWorkerStore(now func() time.Time) *memoryWorkerStore {
	return &memoryWorkerStore{
		sessions:  make(map[string]workerSession),
		expires:   make(map[string]time.Time),
		failures:  make(map[string][]time.Time),
		cooldowns: make(map[string]time.Time),
		now:       now,
	}
}

func (s *memoryWorkerStore) putWorker(_ context.Context, id string, worker workerSession, ttl time.Duration) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.sessions[id] = worker
	delete(s.failures, id)
	delete(s.cooldowns, id)
	s.setExpiry(id, ttl)

	return nil
}

func (s *memoryWorkerStore) worker(_ context.Context, id string) (workerSession, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	worker, ok := s.sessions[id]
	if ok && s.expired(id) {
		s.delete(id)

		ok = false
	}

	return worker, ok, nil
}

func (s *memoryWorkerStore) heartbeatWorker(_ context.Context, id, sessionID string, worker workerSession, ttl time.Duration) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	_, ok := s.sessions[id]
	if !ok || s.expired(id) || s.sessions[id].SessionID != sessionID {
		if ok && s.expired(id) {
			s.delete(id)
		}

		return false, nil
	}

	s.sessions[id] = worker
	s.setExpiry(id, ttl)

	return true, nil
}

func (s *memoryWorkerStore) workers(_ context.Context) (map[string]workerSession, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	out := make(map[string]workerSession, len(s.sessions))
	for id, worker := range s.sessions {
		if s.expired(id) {
			s.delete(id)

			continue
		}

		out[id] = worker
	}

	return out, nil
}

func (s *memoryWorkerStore) recordWorkerFailure(_ context.Context, id string, timings WorkerTimings) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	_, ok := s.sessions[id]
	if !ok || s.expired(id) {
		if ok {
			s.delete(id)
		}

		return nil
	}

	now := s.now()
	cutoff := now.Add(-timings.CooldownWindow)
	kept := s.failures[id][:0]
	for _, failure := range s.failures[id] {
		if failure.After(cutoff) {
			kept = append(kept, failure)
		}
	}

	kept = append(kept, now)
	s.failures[id] = kept
	if len(s.failures[id]) >= timings.CooldownFailureCount {
		s.cooldowns[id] = now.Add(timings.CooldownDuration)
		s.failures[id] = nil
	}

	return nil
}

func (s *memoryWorkerStore) workerCoolingDown(_ context.Context, id, sessionID string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	worker, ok := s.sessions[id]
	if ok && s.expired(id) {
		s.delete(id)

		ok = false
	}

	coolingDown := s.now().Before(s.cooldowns[id])

	return ok && worker.SessionID == sessionID && coolingDown, nil
}

func (s *memoryWorkerStore) setExpiry(id string, ttl time.Duration) {
	if ttl > 0 {
		s.expires[id] = s.now().Add(ttl)
	} else {
		delete(s.expires, id)
	}
}

func (s *memoryWorkerStore) expired(id string) bool {
	expires, ok := s.expires[id]

	return ok && !s.now().Before(expires)
}

func (s *memoryWorkerStore) delete(id string) {
	delete(s.sessions, id)
	delete(s.expires, id)
	delete(s.failures, id)
	delete(s.cooldowns, id)
}
