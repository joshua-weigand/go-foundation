package cache

import "time"

type item[T any] struct {
	value     T
	expiresAt time.Time
}

func newItem[T any](val T, ttl time.Duration) item[T] {
	return item[T]{
		value:     val,
		expiresAt: time.Now().Add(ttl),
	}
}

func (i item[T]) expired() bool {
	return time.Now().After(i.expiresAt)
}
