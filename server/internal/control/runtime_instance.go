package control

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log/slog"
	"time"
)

func NewRuntimeInstanceID() (string, error) {
	b := make([]byte, runtimeInstanceIDBytes)

	_, err := rand.Read(b)
	if err != nil {
		return "", fmt.Errorf("read instance id randomness: %w", err)
	}

	return "control-" + hex.EncodeToString(b), nil
}

func RunInstanceLease(ctx context.Context, state RuntimeState, instanceID string, ttl time.Duration) {
	touch := func(ctx context.Context, status string) {
		if err := state.touchInstance(ctx, instanceID, status, ttl); err != nil {
			slog.Warn("touch runtime instance lease failed", "instance_id", instanceID, "status", status, "error", err)
		}
	}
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
