package cache

import "time"

type Options[T any] struct {
	DefaultTTL      time.Duration
	CleanupInterval time.Duration
	MaxSize         int
	EvictionPolicy  EvictionPolicy[T]

	OnEvict  func(key string)
	OnExpire func(key string)
	OnSet    func(key string, value T)

	// Internal map to track in-flight calls for singleflight
	inflight map[string]*call[T]

	Debug bool
}
