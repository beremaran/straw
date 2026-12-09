package receipt

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"git.kwilabs.net/straw/straw-monorepo/server/internal/objectstore"
)

type objectRecordRepository struct{ store objectstore.Store }

const maxReceiptRecordBytes = 1 << 20

func (r objectRecordRepository) Save(ctx context.Context, record Record) error {
	raw, err := json.Marshal(record)
	if err != nil {
		return fmt.Errorf("encode receipt record: %w", err)
	}

	err = r.store.Put(ctx, recordKey(record.DeploymentID, record.ID), strings.NewReader(string(raw)), int64(len(raw)), nil)
	if err != nil {
		return fmt.Errorf("store receipt record: %w", err)
	}

	return nil
}

func (r objectRecordRepository) Load(ctx context.Context, deploymentID, id string) (Record, error) {
	reader, _, err := r.store.Open(ctx, recordKey(deploymentID, id))
	if errors.Is(err, objectstore.ErrNotFound) {
		return Record{}, ErrNotFound
	}

	if err != nil {
		return Record{}, fmt.Errorf("open receipt record: %w", err)
	}

	defer func() { _ = reader.Close() }()

	record, err := decodeRecord(reader)
	if err != nil {
		return Record{}, fmt.Errorf("decode receipt record: %w", err)
	}

	record.DeploymentID = deploymentID

	return record, nil
}

func decodeRecord(reader io.Reader) (Record, error) {
	var record Record

	err := json.NewDecoder(io.LimitReader(reader, maxReceiptRecordBytes)).Decode(&record)
	if err != nil {
		return Record{}, fmt.Errorf("decode bounded receipt record: %w", err)
	}

	direction, err := ParseDirection(string(record.Direction))
	if err != nil {
		return Record{}, fmt.Errorf("decode receipt direction: %w", err)
	}

	state, err := ParseState(string(record.State))
	if err != nil {
		return Record{}, fmt.Errorf("decode receipt state: %w", err)
	}

	record.Direction = direction
	record.State = state

	return record, nil
}

func (r objectRecordRepository) SaveIdempotency(ctx context.Context, record Record) error {
	raw := []byte(record.ID)

	err := r.store.Put(ctx, idempotencyKey(record.DeploymentID, record.IdempotencyKey), strings.NewReader(record.ID), int64(len(raw)), nil)
	if err != nil {
		return fmt.Errorf("store receipt idempotency key: %w", err)
	}

	return nil
}

func (r objectRecordRepository) LoadIdempotency(ctx context.Context, deploymentID, key string) (Record, error) {
	reader, _, err := r.store.Open(ctx, idempotencyKey(deploymentID, key))
	if err != nil {
		return Record{}, fmt.Errorf("open receipt idempotency key: %w", err)
	}

	raw, err := io.ReadAll(io.LimitReader(reader, maxStoredReceiptIDBytes))
	_ = reader.Close()

	if err != nil {
		return Record{}, fmt.Errorf("read receipt idempotency key: %w", err)
	}

	return r.Load(ctx, deploymentID, string(raw))
}

func (s *Service) findIdempotentReceipt(ctx context.Context, deploymentID, key string) (Record, bool, error) {
	record, err := s.records.LoadIdempotency(ctx, deploymentID, key)
	if errors.Is(err, objectstore.ErrNotFound) || errors.Is(err, ErrNotFound) {
		return Record{}, false, nil
	}

	if err != nil {
		return Record{}, false, err
	}

	return record, true, nil
}

func (s *Service) deletePayload(ctx context.Context, r Record) error {
	_ = s.store.Delete(ctx, bodyKey(r.DeploymentID, r.ID))
	for _, part := range r.Parts {
		_ = s.store.Delete(ctx, partKey(r.DeploymentID, r.ID, part.Number))
	}

	return nil
}
