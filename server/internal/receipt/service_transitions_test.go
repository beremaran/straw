package receipt

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestTransitionRejectsIllegalTransitions(t *testing.T) {
	t.Parallel()
	states := []State{StateUploading, StateVerifying, StateVerified, StateAssigned, StateConsumed, StateRejected, StateCancelled, StateExpired}
	want := map[[2]State]bool{
		{StateUploading, StateVerifying}: true, {StateUploading, StateCancelled}: true, {StateUploading, StateExpired}: true,
		{StateVerifying, StateVerified}: true, {StateVerifying, StateRejected}: true, {StateVerifying, StateCancelled}: true, {StateVerifying, StateExpired}: true,
		{StateVerified, StateAssigned}: true, {StateVerified, StateCancelled}: true, {StateVerified, StateExpired}: true,
		{StateAssigned, StateVerified}: true, {StateAssigned, StateConsumed}: true, {StateAssigned, StateExpired}: true,
	}
	for _, from := range states {
		for _, to := range states {
			record := Record{State: from}
			err := transition(&record, to)
			switch {
			case from == to:
				if err != nil || record.State != from {
					t.Fatalf("transition %s -> %s = %v, state %s; want no-op", from, to, err, record.State)
				}
			case want[[2]State{from, to}]:
				if err != nil || record.State != to {
					t.Fatalf("transition %s -> %s = %v, state %s; want success", from, to, err, record.State)
				}
			default:
				if !errors.Is(err, ErrConflict) || record.State != from {
					t.Fatalf("transition %s -> %s = %v, state %s; want ErrConflict and unchanged state", from, to, err, record.State)
				}
			}
		}
	}
}

func TestServiceRejectsIllegalStateTransitions(t *testing.T) {
	t.Parallel()
	now := time.Unix(1000, 0)
	service := newTestService(t, &now)
	ctx := context.Background()
	sum := sha256.Sum256([]byte("hello world"))
	uploading, err := service.Create(ctx, "default", CreateInput{Direction: DirectionRequest, SizeBytes: 11, SHA256Hex: hex.EncodeToString(sum[:])})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.PrepareRequest(ctx, "default", uploading.ID, "req_1"); !errors.Is(err, ErrConflict) {
		t.Fatalf("PrepareRequest on uploading: err = %v, want ErrConflict", err)
	}
	if err := service.FinishRequest(ctx, "default", uploading.ID, "req_1", true); !errors.Is(err, ErrConflict) {
		t.Fatalf("FinishRequest on uploading: err = %v, want ErrConflict", err)
	}
	if _, err := service.Cancel(ctx, "default", uploading.ID); err != nil {
		t.Fatalf("Cancel on uploading: %v", err)
	}
	if _, err := service.PutPart(ctx, "default", uploading.ID, 1, strings.NewReader("hello "), 6, ""); !errors.Is(err, ErrConflict) {
		t.Fatalf("PutPart on cancelled: err = %v, want ErrConflict", err)
	}

	verified := verifiedRecord(t, service, "hello ", "world")
	if _, err := service.PrepareRequest(ctx, "default", verified.ID, "req_1"); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Cancel(ctx, "default", verified.ID); !errors.Is(err, ErrConflict) {
		t.Fatalf("Cancel on assigned: err = %v, want ErrConflict", err)
	}
	if err := service.FinishRequest(ctx, "default", verified.ID, "req_other", true); !errors.Is(err, ErrConflict) {
		t.Fatalf("FinishRequest with wrong request: err = %v, want ErrConflict", err)
	}
	if err := service.FinishRequest(ctx, "default", verified.ID, "req_1", true); err != nil {
		t.Fatal(err)
	}
	if err := service.FinishRequest(ctx, "default", verified.ID, "req_1", true); !errors.Is(err, ErrConflict) {
		t.Fatalf("FinishRequest on consumed: err = %v, want ErrConflict", err)
	}
	if _, err := service.Cancel(ctx, "default", verified.ID); !errors.Is(err, ErrConflict) {
		t.Fatalf("Cancel on consumed: err = %v, want ErrConflict", err)
	}
}
