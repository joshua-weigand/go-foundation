package cache

import (
	"errors"
	"sync"
	"testing"
	"time"
)

func TestCacheSetGet(t *testing.T) {
	c := NewCache[string](Options[string]{
		DefaultTTL:      50 * time.Millisecond,
		CleanupInterval: 10 * time.Millisecond,
		Debug:           true,
	})

	key := "foo"
	value := "bar"

	c.Set(key, value, 0)
	got, ok := c.Get(key)
	if !ok || got != value {
		t.Fatalf("expected %q, got %q, ok=%v", value, got, ok)
	}
}

func TestCacheExpiration(t *testing.T) {
	c := NewCache[string](Options[string]{
		DefaultTTL:      20 * time.Millisecond,
		CleanupInterval: 10 * time.Millisecond,
		Debug:           true,
	})

	key := "expire"
	value := "value"
	c.Set(key, value, 10*time.Millisecond)

	time.Sleep(25 * time.Millisecond) // wait for TTL to expire

	_, ok := c.Get(key)
	if ok {
		t.Fatalf("expected key %q to be expired", key)
	}
}

// Define eviction policy type outside the test function:
type evictTestPolicy struct {
	keys []string
}

func (p *evictTestPolicy) OnSet(key string, _ string) {
	p.keys = append(p.keys, key)
}

func (p *evictTestPolicy) OnAccess(key string) {}

func (p *evictTestPolicy) Evict() string {
	evict := p.keys[0]
	p.keys = p.keys[1:]
	return evict
}

func TestCacheEviction(t *testing.T) {
	policy := &evictTestPolicy{}
	c := NewCache[string](Options[string]{
		DefaultTTL:      100 * time.Millisecond,
		CleanupInterval: 100 * time.Millisecond,
		MaxSize:         2,
		EvictionPolicy:  policy,
		Debug:           true,
	})

	c.Set("a", "1", 0)
	c.Set("b", "2", 0)
	c.Set("c", "3", 0)

	if _, ok := c.Get("a"); ok {
		t.Fatalf("expected 'a' to be evicted")
	}
	if _, ok := c.Get("b"); !ok {
		t.Fatalf("expected 'b' to exist")
	}
	if _, ok := c.Get("c"); !ok {
		t.Fatalf("expected 'c' to exist")
	}
}

func TestGetOrCompute_Singleflight(t *testing.T) {
	c := NewCache[string](Options[string]{
		DefaultTTL:      100 * time.Millisecond,
		CleanupInterval: 100 * time.Millisecond,
		Debug:           true,
	})

	callCount := 0
	fn := func() (string, error) {
		callCount++
		time.Sleep(20 * time.Millisecond)
		return "computed", nil
	}

	var wg sync.WaitGroup
	const concurrency = 5
	results := make([]string, concurrency)
	errors := make([]error, concurrency)

	wg.Add(concurrency)
	for i := 0; i < concurrency; i++ {
		go func(i int) {
			defer wg.Done()
			val, err := c.GetOrCompute("key", fn)
			results[i] = val
			errors[i] = err
		}(i)
	}
	wg.Wait()

	if callCount != 1 {
		t.Fatalf("expected function to be called once, but was called %d times", callCount)
	}

	for i := 0; i < concurrency; i++ {
		if errors[i] != nil || results[i] != "computed" {
			t.Errorf("expected 'computed' with no error, got val=%q err=%v", results[i], errors[i])
		}
	}
}

func TestGetOrCompute_Error(t *testing.T) {
	c := NewCache[string](Options[string]{
		DefaultTTL:      100 * time.Millisecond,
		CleanupInterval: 100 * time.Millisecond,
		Debug:           true,
	})

	callCount := 0
	fn := func() (string, error) {
		callCount++
		return "", errors.New("fail")
	}

	val, err := c.GetOrCompute("key", fn)
	if err == nil {
		t.Fatal("expected error")
	}
	if val != "" {
		t.Fatalf("expected empty value, got %q", val)
	}

	// Next call tries again, should call fn again because previous failed
	val, err = c.GetOrCompute("key", fn)
	if callCount != 2 {
		t.Fatalf("expected fn to be called twice, but was called %d times", callCount)
	}
	if err == nil {
		t.Fatal("expected error")
	}
	if val != "" {
		t.Fatalf("expected empty value, got %q", val)
	}
}
