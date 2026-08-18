package metric

import "sync"

// Gauge tracks a single int64 value that callers set rather than add.
type Gauge struct {
	mu sync.Mutex
	v  int64
}

// Set replaces the current gauge value and returns the previous one.
func (g *Gauge) Set(v int64) int64 {
	g.mu.Lock()
	defer g.mu.Unlock()
	prev := g.v
	g.v = v
	return prev
}

// Get returns the current gauge value.
func (g *Gauge) Get() int64 {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.v
}

// Inc increments the gauge by one.
func (g *Gauge) Inc() int64 { return g.Add(1) }

// Dec decrements the gauge by one.
func (g *Gauge) Dec() int64 { return g.Add(-1) }

// Add adjusts the gauge by delta and returns the new value.
func (g *Gauge) Add(delta int64) int64 {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.v += delta
	return g.v
}

// NewGauge returns a zeroed gauge.
func NewGauge() *Gauge { return &Gauge{} }
