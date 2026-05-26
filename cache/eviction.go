package cache

type EvictionPolicy[T any] interface {
	OnSet(key string, value T)
	OnAccess(key string)
	Evict() string
}
