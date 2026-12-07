package control

import (
	"sync/atomic"

	"git.kwilabs.net/straw/straw-monorepo/server/internal/config"
)

type ConfigCache struct {
	snapshot atomic.Pointer[cachedSnapshot]
}

func NewConfigCache(snapshot config.Snapshot) *ConfigCache {
	cache := &ConfigCache{}
	cache.Replace(snapshot)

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

func (c *ConfigCache) Replace(snapshot config.Snapshot) {
	c.snapshot.Store(prepareCachedSnapshot(snapshot))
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
