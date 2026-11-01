package egress

import (
	"container/list"
	"sync"
	"time"
)

const maxHTTP11FallbackCacheEntries = 1024

type http11FallbackCacheEntry struct {
	host      string
	expiresAt time.Time
}

type http11FallbackCache struct {
	mu      sync.Mutex
	entries map[string]*list.Element
	newest  list.List
}

func (c *http11FallbackCache) has(host string, now time.Time) bool {
	c.mu.Lock()
	defer c.mu.Unlock()

	element, ok := c.entries[host]
	if !ok {
		return false
	}

	entry := element.Value.(*http11FallbackCacheEntry)
	if !now.Before(entry.expiresAt) {
		delete(c.entries, host)
		c.newest.Remove(element)

		return false
	}

	c.newest.MoveToFront(element)

	return true
}

func (c *http11FallbackCache) store(host string, expiresAt time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.entries == nil {
		c.entries = make(map[string]*list.Element)
	}

	if element, ok := c.entries[host]; ok {
		entry := element.Value.(*http11FallbackCacheEntry)
		entry.expiresAt = expiresAt

		c.newest.MoveToFront(element)

		return
	}

	element := c.newest.PushFront(&http11FallbackCacheEntry{host: host, expiresAt: expiresAt})

	c.entries[host] = element
	if c.newest.Len() > maxHTTP11FallbackCacheEntries {
		oldest := c.newest.Back()
		delete(c.entries, oldest.Value.(*http11FallbackCacheEntry).host)
		c.newest.Remove(oldest)
	}
}
