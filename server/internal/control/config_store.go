package control

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/nats-io/nats.go"

	"git.kwilabs.net/straw/straw-monorepo/server/internal/config"
)

const runtimeConfigKey = "deployment"

var ErrConfigConflict = errors.New("runtime configuration revision conflict")

type ConfigRecord struct {
	Snapshot  config.Snapshot `json:"snapshot"`
	Actor     string          `json:"actor"`
	Action    ConfigAction    `json:"action"`
	CreatedAt time.Time       `json:"created_at"`
	Revision  uint64          `json:"revision,omitempty"`
}

type RuntimeConfigStore interface {
	Current() (ConfigRecord, error)
	Save(expectedRevision uint64, record ConfigRecord) (ConfigRecord, error)
	History() ([]ConfigRecord, error)
}

type NATSConfigStore struct{ kv nats.KeyValue }

func NewNATSConfigStore(conn *nats.Conn, bucket string, history uint8, initial config.Snapshot) (*NATSConfigStore, error) {
	if conn == nil {
		return nil, errors.New("nats connection is required")
	}

	js, err := conn.JetStream()
	if err != nil {
		return nil, fmt.Errorf("open jetstream: %w", err)
	}

	kv, err := js.KeyValue(bucket)
	if errors.Is(err, nats.ErrBucketNotFound) {
		kv, err = js.CreateKeyValue(&nats.KeyValueConfig{Bucket: bucket, Description: "Straw deployment runtime configuration", History: history, Storage: nats.FileStorage})
	}

	if err != nil {
		return nil, fmt.Errorf("open runtime configuration bucket: %w", err)
	}

	store := &NATSConfigStore{kv: kv}

	_, err = store.Current()
	if errors.Is(err, nats.ErrKeyNotFound) {
		initial.ConfigVersion = max(initial.ConfigVersion, 1)

		raw, marshalErr := json.Marshal(ConfigRecord{Snapshot: initial, Actor: "system", Action: ConfigAction{Kind: ConfigActionInitialize}, CreatedAt: time.Now().UTC()})
		if marshalErr != nil {
			return nil, fmt.Errorf("encode initial runtime configuration: %w", marshalErr)
		}

		_, err = kv.Create(runtimeConfigKey, raw)
	}

	if err != nil {
		return nil, fmt.Errorf("initialize runtime configuration: %w", err)
	}

	return store, nil
}

func (s *NATSConfigStore) Current() (ConfigRecord, error) {
	entry, err := s.kv.Get(runtimeConfigKey)
	if err != nil {
		return ConfigRecord{}, fmt.Errorf("read runtime configuration key: %w", err)
	}

	return decodeConfigRecord(entry)
}

func (s *NATSConfigStore) Save(expectedRevision uint64, record ConfigRecord) (ConfigRecord, error) {
	record.Revision = 0
	record.CreatedAt = time.Now().UTC()

	raw, err := json.Marshal(record)
	if err != nil {
		return ConfigRecord{}, fmt.Errorf("encode runtime configuration: %w", err)
	}

	revision, err := s.kv.Update(runtimeConfigKey, raw, expectedRevision)
	if err != nil {
		return ConfigRecord{}, fmt.Errorf("%w: %w", ErrConfigConflict, err)
	}

	record.Revision = revision

	return record, nil
}

func (s *NATSConfigStore) History() ([]ConfigRecord, error) {
	entries, err := s.kv.History(runtimeConfigKey)
	if err != nil {
		return nil, fmt.Errorf("read runtime configuration key history: %w", err)
	}

	records := make([]ConfigRecord, 0, len(entries))
	for _, v := range slices.Backward(entries) {
		record, decodeErr := decodeConfigRecord(v)
		if decodeErr != nil {
			return nil, fmt.Errorf("decode runtime configuration history: %w", decodeErr)
		}

		records = append(records, record)
	}

	return records, nil
}

func decodeConfigRecord(entry nats.KeyValueEntry) (ConfigRecord, error) {
	var record ConfigRecord

	err := json.Unmarshal(entry.Value(), &record)
	if err != nil {
		return ConfigRecord{}, fmt.Errorf("decode runtime configuration revision %d: %w", entry.Revision(), err)
	}

	record.Revision = entry.Revision()

	return record, nil
}

func cloneRecord(record ConfigRecord) ConfigRecord {
	record.Snapshot = record.Snapshot.Clone()

	return record
}
