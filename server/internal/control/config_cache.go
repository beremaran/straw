package control

import (
	"log/slog"
	"sync/atomic"

	"github.com/beremaran/straw/server/internal/config"
)

type ConfigCache struct {
	snapshot atomic.Pointer[cachedSnapshot]
}

func NewConfigCache(snapshot config.Snapshot) *ConfigCache {
	cache := &ConfigCache{}
	if err := cache.Replace(snapshot); err != nil {
		slog.Warn("initial config cache rejected", "error", err)
	}

	return cache
}

func (c *ConfigCache) Snapshot() config.Snapshot {
	snapshot := c.load()
	if snapshot == nil {
		return config.Snapshot{}
	}

	return snapshot.config.Clone()
}

func (c *ConfigCache) Version() uint64 {
	snapshot := c.load()
	if snapshot == nil {
		return 0
	}

	return snapshot.config.ConfigVersion
}

func (c *ConfigCache) Replace(snapshot config.Snapshot) error {
	prepared, err := prepareCachedSnapshot(snapshot)
	if err != nil {
		return err
	}

	c.snapshot.Store(prepared)

	return nil
}

func (c *ConfigCache) maxTimeout() uint64 {
	snapshot := c.load()
	if snapshot == nil {
		return 0
	}

	return snapshot.config.MaxTimeoutMs
}

func (c *ConfigCache) load() *cachedSnapshot {
	if c == nil {
		return nil
	}

	return c.snapshot.Load()
}
