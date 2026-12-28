package util

import (
	"context"
	"sync"
	"time"
)

// RefreshCache keeps the previous value available while a stale value is
// refreshed in the background.
type RefreshCache[T any] struct {
	mu       sync.Mutex
	ttl      time.Duration
	value    T
	loadedAt time.Time
	ready    bool
	loading  bool
	loadDone chan struct{}
}

func NewRefreshCache[T any](ttl time.Duration) *RefreshCache[T] {
	return &RefreshCache[T]{ttl: ttl}
}

func (c *RefreshCache[T]) Get(ctx context.Context, load func() (T, error)) (T, error) {
	c.mu.Lock()
	if c.ready {
		value := c.value
		if time.Since(c.loadedAt) < c.ttl {
			c.mu.Unlock()
			return value, nil
		}
		if !c.loading {
			c.loading = true
			c.loadDone = make(chan struct{})
			go c.refresh(load, c.loadDone)
		}
		c.mu.Unlock()
		return value, nil
	}
	if c.loading {
		done := c.loadDone
		c.mu.Unlock()
		select {
		case <-ctx.Done():
			var zero T
			return zero, ctx.Err()
		case <-done:
			return c.Get(ctx, load)
		}
	}
	c.loading = true
	c.loadDone = make(chan struct{})
	done := c.loadDone
	c.mu.Unlock()
	value, err := load()
	c.finish(value, err, done)
	return value, err
}

func (c *RefreshCache[T]) Invalidate() {
	c.mu.Lock()
	c.loadedAt = time.Time{}
	c.mu.Unlock()
}

func (c *RefreshCache[T]) refresh(load func() (T, error), done chan struct{}) {
	value, err := load()
	c.finish(value, err, done)
}

func (c *RefreshCache[T]) finish(value T, err error, done chan struct{}) {
	c.mu.Lock()
	if err == nil {
		c.value = value
		c.loadedAt = time.Now()
		c.ready = true
	}
	c.loading = false
	close(done)
	c.mu.Unlock()
}
