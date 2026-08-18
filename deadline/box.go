package deadline

import (
	"sync"
	"time"
)

// Box tracks a single deadline and reports whether it has elapsed.
type Box struct {
	mu       sync.Mutex
	deadline time.Time
}

// New returns a box with no deadline (never elapses).
func New() *Box { return &Box{} }

// Set the deadline to now + d.
func (b *Box) Set(d time.Duration) time.Time {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.deadline = time.Now().Add(d)
	return b.deadline
}

// SetAt pins the deadline to an explicit moment.
func (b *Box) SetAt(t time.Time) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.deadline = t
}

// Elapsed reports whether the deadline has passed.
func (b *Box) Elapsed() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return !b.deadline.IsZero() && time.Now().After(b.deadline)
}

// Remaining reports how long until the deadline elapses, or zero.
func (b *Box) Remaining() time.Duration {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.deadline.IsZero() {
		return 0
	}
	d := time.Until(b.deadline)
	if d < 0 {
		return 0
	}
	return d
}

// Clear removes the deadline.
func (b *Box) Clear() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.deadline = time.Time{}
}

// Deadline returns the configured moment.
func (b *Box) Deadline() time.Time {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.deadline
}
