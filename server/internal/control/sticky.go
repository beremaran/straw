package control

import (
	"context"
	"sync"
	"time"

	"git.kwilabs.net/straw/straw-monorepo/server/internal/config"
)

const stickySweepInterval = time.Minute

type StickyBackend interface {
	Get(ctx context.Context, sessionID string) (string, bool, error)
	Set(ctx context.Context, sessionID, workerID string, ttl time.Duration) error
}
type stickyEntry struct {
	workerID  string
	expiresAt time.Time
}
type StickyStore struct {
	mu        sync.Mutex
	now       func() time.Time
	entries   map[string]stickyEntry
	nextSweep time.Time
}

func NewStickyStore(now func() time.Time) *StickyStore {
	if now == nil {
		now = time.Now
	}

	return &StickyStore{now: now, entries: make(map[string]stickyEntry)}
}

func stickyKey(sessionID string) string {
	return "straw:sticky:" + config.DefaultDeploymentID + ":" + sessionID
}

func (s *StickyStore) Get(_ context.Context, sessionID string) (string, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := s.now()
	s.sweepExpiredLocked(now)

	key := stickyKey(sessionID)

	e, ok := s.entries[key]
	if !ok {
		return "", false, nil
	}

	if !now.Before(e.expiresAt) {
		delete(s.entries, key)

		return "", false, nil
	}

	return e.workerID, true, nil
}

func (s *StickyStore) Set(_ context.Context, sessionID, workerID string, ttl time.Duration) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := s.now()
	s.sweepExpiredLocked(now)

	s.entries[stickyKey(sessionID)] = stickyEntry{workerID: workerID, expiresAt: now.Add(ttl)}

	return nil
}

func (s *StickyStore) sweepExpiredLocked(now time.Time) {
	if now.Before(s.nextSweep) {
		return
	}

	entries := make(map[string]stickyEntry, len(s.entries))
	for key, entry := range s.entries {
		if now.Before(entry.expiresAt) {
			entries[key] = entry
		}
	}

	s.entries = entries

	s.nextSweep = now.Add(stickySweepInterval)
}
