package memory

import (
	"context"
	"sync"
	"time"

	"github.com/Kabhyan-Technologies/Anvil/ports"
)

type cacheItem struct {
	value     []byte
	expiresAt time.Time
}

// Cache is a thread-safe in-memory implementation of ports.Cache.
type Cache struct {
	mu    sync.RWMutex
	items map[string]cacheItem
	clock ports.Clock
}

// NewCache creates an in-memory cache using the provided clock (or SystemClock).
func NewCache(clock ports.Clock) *Cache {
	if clock == nil {
		clock = SystemClock{}
	}
	return &Cache{
		items: make(map[string]cacheItem),
		clock: clock,
	}
}

func (c *Cache) Get(_ context.Context, key string) ([]byte, bool, error) {
	c.mu.RLock()
	item, ok := c.items[key]
	c.mu.RUnlock()
	if !ok {
		return nil, false, nil
	}
	if !item.expiresAt.IsZero() && c.clock.Now().After(item.expiresAt) {
		c.mu.Lock()
		delete(c.items, key)
		c.mu.Unlock()
		return nil, false, nil
	}
	cp := append([]byte(nil), item.value...)
	return cp, true, nil
}

func (c *Cache) Set(_ context.Context, key string, value []byte, ttl time.Duration) error {
	var exp time.Time
	if ttl > 0 {
		exp = c.clock.Now().Add(ttl)
	}
	cp := append([]byte(nil), value...)
	c.mu.Lock()
	c.items[key] = cacheItem{value: cp, expiresAt: exp}
	c.mu.Unlock()
	return nil
}

func (c *Cache) Delete(_ context.Context, key string) error {
	c.mu.Lock()
	delete(c.items, key)
	c.mu.Unlock()
	return nil
}
