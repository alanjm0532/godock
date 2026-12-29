package util

import "sync"

type MemoryCache[T any] struct {
	mu    sync.RWMutex
	value T
	ready bool
}

func NewMemoryCache[T any]() *MemoryCache[T] {
	return &MemoryCache[T]{}
}

func (c *MemoryCache[T]) Get() (T, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.value, c.ready
}

func (c *MemoryCache[T]) Set(value T) {
	c.mu.Lock()
	c.value = value
	c.ready = true
	c.mu.Unlock()
}

func (c *MemoryCache[T]) Delete() {
	c.mu.Lock()
	var zero T
	c.value = zero
	c.ready = false
	c.mu.Unlock()
}
