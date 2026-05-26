package cache

import (
	"fmt"
	"sync"
	"time"
)

type Cache[T any] struct {
	mu      sync.RWMutex
	items   map[string]item[T]
	options Options[T]
	stop    chan struct{}
	stats   *Stats
	policy  EvictionPolicy[T]
	debug   bool // store debug flag here for convenience
}

func NewCache[T any](opts Options[T]) *Cache[T] {
	c := &Cache[T]{
		items:   make(map[string]item[T]),
		options: opts,
		stop:    make(chan struct{}),
		stats:   newStats(),
		policy:  opts.EvictionPolicy,
		debug:   opts.Debug, // set debug flag
	}
	if c.debug {
		fmt.Println("[cache] Starting new cache instance")
	}
	go c.cleanupLoop()
	return c
}

func (c *Cache[T]) Set(key string, value T, ttl time.Duration) {
	if ttl == 0 {
		ttl = c.options.DefaultTTL
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items[key] = newItem(value, ttl)
	if c.debug {
		fmt.Printf("[cache] Set key=%q ttl=%v\n", key, ttl)
	}
	if c.policy != nil {
		c.policy.OnSet(key, value)
	}
	if c.options.OnSet != nil {
		c.options.OnSet(key, value)
	}
	c.evictIfNeeded()
}

func (c *Cache[T]) Get(key string) (T, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	itm, ok := c.items[key]
	if !ok || itm.expired() {
		c.stats.IncMiss()
		if c.debug {
			fmt.Printf("[cache] Miss key=%q\n", key)
		}
		var zero T
		return zero, false
	}
	c.stats.IncHit()
	if c.debug {
		fmt.Printf("[cache] Hit key=%q\n", key)
	}
	if c.policy != nil {
		c.policy.OnAccess(key)
	}
	return itm.value, true
}

func (c *Cache[T]) Delete(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.items, key)
}

func (c *Cache[T]) Close() {
	close(c.stop)
}

func (c *Cache[T]) evictIfNeeded() {
	if c.options.MaxSize > 0 && len(c.items) > c.options.MaxSize && c.policy != nil {
		victim := c.policy.Evict()
		delete(c.items, victim)
		c.stats.IncEviction()
		if c.debug {
			fmt.Printf("[cache] Evicted key=%q due to MaxSize limit\n", victim)
		}
		if c.options.OnEvict != nil {
			c.options.OnEvict(victim)
		}
	}
}

type call[T any] struct {
	wg  sync.WaitGroup
	val T
	err error
}

func (c *Cache[T]) GetOrCompute(key string, fn func() (T, error)) (T, error) {
	// Fast path
	if val, ok := c.Get(key); ok {
		if c.options.Debug {
			fmt.Printf("[cache] hit key=%q\n", key)
		}
		return val, nil
	}

	c.mu.Lock()
	// Ensure inflight map exists
	if c.options.inflight == nil {
		c.options.inflight = make(map[string]*call[T])
	}

	// Check if another goroutine is computing
	if existing, ok := c.options.inflight[key]; ok {
		if c.options.Debug {
			fmt.Printf("[cache] waiting on in-flight key=%q\n", key)
		}
		c.mu.Unlock()
		existing.wg.Wait()
		return existing.val, existing.err
	}

	// Start a new in-flight computation
	caller := &call[T]{}
	caller.wg.Add(1)
	c.options.inflight[key] = caller
	c.mu.Unlock()

	// Compute outside lock
	val, err := fn()

	c.mu.Lock()
	defer c.mu.Unlock()

	// Remove from inflight
	delete(c.options.inflight, key)

	if err != nil {
		if c.options.Debug {
			fmt.Printf("[cache] fn error for key=%q: %v\n", key, err)
		}
		caller.err = err
		caller.wg.Done()
		var zero T
		return zero, err
	}

	// Store result
	c.items[key] = newItem(val, c.options.DefaultTTL)
	if c.policy != nil {
		c.policy.OnSet(key, val)
	}
	if c.options.OnSet != nil {
		c.options.OnSet(key, val)
	}

	if c.options.Debug {
		fmt.Printf("[cache] computed and cached key=%q\n", key)
	}

	caller.val = val
	caller.err = nil
	caller.wg.Done()

	return val, nil
}
