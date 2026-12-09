package control

import (
	"context"
	"encoding/base64"
	"time"

	"git.kwilabs.net/straw/straw-monorepo/server/internal/config"
)

func encodeKeyPart(value string) string {
	return base64.RawURLEncoding.EncodeToString([]byte(value))
}

func (s *JetStreamRuntimeState) getSticky(ctx context.Context, sessionID string) (string, bool, error) {
	entry, exists, err := s.get(ctx, s.key("sticky", encodeKeyPart(config.DefaultDeploymentID), encodeKeyPart(sessionID)))
	if err != nil || !exists {
		return "", exists, err
	}

	return string(entry.Value()), true, nil
}

func (s *JetStreamRuntimeState) setSticky(ctx context.Context, sessionID, workerID string, ttl time.Duration) error {
	return s.put(ctx, s.key("sticky", encodeKeyPart(config.DefaultDeploymentID), encodeKeyPart(sessionID)), []byte(workerID), ttl)
}

type sharedStickyBackend struct{ state RuntimeState }

func NewSharedStickyBackend(state RuntimeState) StickyBackend {
	return sharedStickyBackend{state: state}
}

func (s sharedStickyBackend) Get(ctx context.Context, sessionID string) (string, bool, error) {
	return s.state.getSticky(ctx, sessionID)
}

func (s sharedStickyBackend) Set(ctx context.Context, sessionID, workerID string, ttl time.Duration) error {
	return s.state.setSticky(ctx, sessionID, workerID, ttl)
}
