package control

import (
	"sync/atomic"

	"git.kwilabs.net/straw/straw-monorepo/server/internal/config"
)

// ConfigCache holds the immutable configuration for this Control process.
type ConfigCache struct {
	snapshot atomic.Pointer[cachedSnapshot]
}

// NewConfigCache creates an immutable deployment configuration holder.
func NewConfigCache(snapshot config.Snapshot) *ConfigCache {
	cache := &ConfigCache{}
	cache.Replace(snapshot)

	return cache
}

// Snapshot returns an isolated copy of the deployment configuration.
func (c *ConfigCache) Snapshot() config.Snapshot {
	snapshot := c.load()
	if snapshot == nil {
		return config.Snapshot{}
	}

	return snapshot.config.Clone()
}

// Version returns the active configuration version without copying the snapshot.
func (c *ConfigCache) Version() uint64 {
	snapshot := c.load()
	if snapshot == nil {
		return 0
	}

	return snapshot.config.ConfigVersion
}

// Replace atomically activates a validated immutable snapshot for new requests.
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
