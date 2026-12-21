package receipt

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"testing"
	"time"
)

func TestCreateIdempotencyConflicts(t *testing.T) {
	t.Parallel()
	now := time.Unix(1000, 0)
	service := newTestService(t, &now)
	ctx := context.Background()
	sum := sha256.Sum256([]byte("hello world"))
	input := CreateInput{Direction: DirectionRequest, SizeBytes: 11, SHA256Hex: hex.EncodeToString(sum[:]), IdempotencyKey: "key-1"}
	first, err := service.Create(ctx, "default", input)
	if err != nil {
		t.Fatal(err)
	}
	again, err := service.Create(ctx, "default", input)
	if err != nil || again.ID != first.ID || service.Stats().Created != 1 {
		t.Fatalf("duplicate create = %#v, %v, created=%d", again, err, service.Stats().Created)
	}
	otherSum := sha256.Sum256([]byte("other"))
	conflicts := []CreateInput{
		{Direction: DirectionRequest, SizeBytes: 12, SHA256Hex: input.SHA256Hex, IdempotencyKey: "key-1"},
		{Direction: DirectionRequest, SizeBytes: 11, SHA256Hex: hex.EncodeToString(otherSum[:]), IdempotencyKey: "key-1"},
		{Direction: DirectionResponse, SizeBytes: 11, SHA256Hex: input.SHA256Hex, IdempotencyKey: "key-1"},
	}
	for _, in := range conflicts {
		if _, err := service.Create(ctx, "default", in); !errors.Is(err, ErrConflict) {
			t.Errorf("conflicting duplicate %+v: err = %v, want ErrConflict", in, err)
		}
	}
	if service.Stats().Created != 1 {
		t.Fatalf("conflicting duplicates created receipts: created=%d", service.Stats().Created)
	}
	other, err := service.Create(ctx, "other-deployment", input)
	if err != nil || other.ID == first.ID {
		t.Fatalf("same key under another deployment = %#v, %v", other, err)
	}
	empty := input
	empty.IdempotencyKey = ""
	one, err := service.Create(ctx, "default", empty)
	if err != nil {
		t.Fatal(err)
	}
	two, err := service.Create(ctx, "default", empty)
	if err != nil || two.ID == one.ID || two.ID == first.ID {
		t.Fatalf("empty idempotency key created %+v then %+v", one, two)
	}
}
