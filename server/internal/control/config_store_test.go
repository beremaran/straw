package control

import (
	"slices"
	"sync"
	"time"

	"git.kwilabs.net/straw/straw-monorepo/server/internal/config"
)

type MemoryConfigStore struct {
	mu      sync.Mutex
	records []ConfigRecord
}

func NewMemoryConfigStore(initial config.Snapshot) *MemoryConfigStore {
	return &MemoryConfigStore{records: []ConfigRecord{{Snapshot: initial.Clone(), Actor: "system", Action: ConfigAction{Kind: ConfigActionInitialize}, CreatedAt: time.Now().UTC(), Revision: 1}}}
}

func (s *MemoryConfigStore) Current() (ConfigRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	return cloneRecord(s.records[len(s.records)-1]), nil
}

func (s *MemoryConfigStore) Save(expectedRevision uint64, record ConfigRecord) (ConfigRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if expectedRevision != s.records[len(s.records)-1].Revision {
		return ConfigRecord{}, ErrConfigConflict
	}

	record.Revision = expectedRevision + 1
	record.CreatedAt = time.Now().UTC()
	record.Snapshot = record.Snapshot.Clone()
	s.records = append(s.records, record)

	return cloneRecord(record), nil
}

func (s *MemoryConfigStore) History() ([]ConfigRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	out := make([]ConfigRecord, 0, len(s.records))
	for _, record := range slices.Backward(s.records) {
		out = append(out, cloneRecord(record))
	}

	return out, nil
}
