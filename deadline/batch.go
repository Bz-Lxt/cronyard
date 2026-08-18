package deadline

import (
	"sync"
	"time"
)

// Batch holds many named deadlines, used to throttle groups of jobs.
type Batch struct {
	mu    sync.Mutex
	items map[string]time.Time
}

// NewBatch returns an empty batch.
func NewBatch() *Batch { return &Batch{items: map[string]time.Time{}} }

// Arm sets the deadline for name to now + d.
func (b *Batch) Arm(name string, d time.Duration) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.items[name] = time.Now().Add(d)
}

// Due returns the names whose deadline has elapsed.
func (b *Batch) Due() []string {
	b.mu.Lock()
	defer b.mu.Unlock()
	now := time.Now()
	out := make([]string, 0, len(b.items))
	for name, t := range b.items {
		if !t.IsZero() && now.After(t) {
			out = append(out, name)
		}
	}
	return out
}

// Disarm removes a deadline.
func (b *Batch) Disarm(name string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	delete(b.items, name)
}

// Count reports how many deadlines are armed.
func (b *Batch) Count() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return len(b.items)
}

// Clear removes every deadline.
func (b *Batch) Clear() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.items = map[string]time.Time{}
}
