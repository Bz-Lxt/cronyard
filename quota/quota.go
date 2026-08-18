package quota

import "sync"

// Counter is a bounded admission gate: callers Acquire a slot before doing
// work and Release it after. When the gate is saturated Acquire fails.
type Counter struct {
	mu   sync.Mutex
	used int
	max  int
}

// New returns a gate that admits up to max concurrent holders.
func New(max int) *Counter {
	if max <= 0 {
		max = 1
	}
	return &Counter{max: max}
}

// Acquire claims a slot and reports whether there was room.
func (c *Counter) Acquire() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.used >= c.max {
		return false
	}
	c.used++
	return true
}

// Release returns a slot to the gate, never decrementing below zero.
func (c *Counter) Release() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.used > 0 {
		c.used--
	}
}

// Used reports the current number of held slots.
func (c *Counter) Used() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.used
}

// Avail reports how many more slots can be claimed.
func (c *Counter) Avail() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.max - c.used
}

// Max reports the configured capacity.
func (c *Counter) Max() int { return c.max }

// Reset clears every held slot.
func (c *Counter) Reset() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.used = 0
}
