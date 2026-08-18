package metric

import "sync"

// Counters is a thread-safe bag of named integer counters.
type Counters struct {
	mu sync.Mutex
	m  map[string]int64
}

// New returns an empty counter bag.
func New() *Counters { return &Counters{m: map[string]int64{}} }

// Add adjusts a named counter by delta.
func (c *Counters) Add(name string, n int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.m[name] += n
}

// Get returns the current value of a named counter.
func (c *Counters) Get(name string) int64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.m[name]
}

// Snapshot returns a value copy of the whole bag.
func (c *Counters) Snapshot() map[string]int64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make(map[string]int64, len(c.m))
	for k, v := range c.m {
		out[k] = v
	}
	return out
}

// Reset zeroes every counter, returning the previous snapshot.
func (c *Counters) Reset() map[string]int64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	prev := make(map[string]int64, len(c.m))
	for k, v := range c.m {
		prev[k] = v
		c.m[k] = 0
	}
	return prev
}
