package cache

import "sync/atomic"

type Stats struct {
	hits        int64
	misses      int64
	evictions   int64
	expirations int64
}

func newStats() *Stats {
	return &Stats{}
}

func (s *Stats) IncHit()        { atomic.AddInt64(&s.hits, 1) }
func (s *Stats) IncMiss()       { atomic.AddInt64(&s.misses, 1) }
func (s *Stats) IncEviction()   { atomic.AddInt64(&s.evictions, 1) }
func (s *Stats) IncExpiration() { atomic.AddInt64(&s.expirations, 1) }

func (s *Stats) Snapshot() Stats {
	return Stats{
		hits:        atomic.LoadInt64(&s.hits),
		misses:      atomic.LoadInt64(&s.misses),
		evictions:   atomic.LoadInt64(&s.evictions),
		expirations: atomic.LoadInt64(&s.expirations),
	}
}
