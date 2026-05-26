package cache

import (
	"fmt"
	"time"
)

func (c *Cache[T]) cleanupLoop() {
	ticker := time.NewTicker(c.options.CleanupInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			c.cleanupExpired()
			if c.debug {
				fmt.Println("[cache] Cleanup expired items")
			}
		case <-c.stop:
			if c.debug {
				fmt.Println("[cache] Stopping cleanup loop")
			}
			return
		}
	}
}

func (c *Cache[T]) cleanupExpired() {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := time.Now()
	for k, itm := range c.items {
		if now.After(itm.expiresAt) {
			delete(c.items, k)
			c.stats.IncExpiration()
			if c.options.OnExpire != nil {
				c.options.OnExpire(k)
			}
		}
	}
}
