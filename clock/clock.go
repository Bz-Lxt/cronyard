package clock

import (
	"sync"
	"time"
)

// Offset is the GMT+8 offset used for the Beijing timezone.
const Offset = 8 * time.Hour

// Clock reports the current moment. Concrete implementations can be
// supplied by callers so that a scheduler is driven forward deterministically.
type Clock interface {
	Now() time.Time
}

// Beijing reports wall-clock time in the GMT+8 zone, truncated to a second.
type Beijing struct{}

func (Beijing) Now() time.Time {
	return time.Now().In(time.FixedZone("CST", int(Offset.Seconds()))).Truncate(time.Second)
}

// Fixed returns a constant moment. Useful for tests that need a stable now.
type Fixed struct{ T time.Time }

func (f Fixed) Now() time.Time { return f.T }

// Step advances by a fixed duration on every call to Now, which lets a
// test march time forward deterministically across concurrent callers.
type Step struct {
	mu   sync.Mutex
	next time.Time
	step time.Duration
}

func NewStep(start time.Time, step time.Duration) *Step {
	if step <= 0 {
		step = time.Second
	}
	if start.IsZero() {
		start = time.Unix(0, 0).In(time.FixedZone("CST", int(Offset.Seconds())))
	}
	return &Step{next: start, step: step}
}

func (s *Step) Now() time.Time {
	s.mu.Lock()
	defer s.mu.Unlock()
	cur := s.next
	s.next = s.next.Add(s.step)
	return cur
}

// Advance moves the step clock forward by an explicit delta without
// producing a sample, so a test can jump straight to a trigger point.
func (s *Step) Advance(d time.Duration) time.Time {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.next = s.next.Add(d)
	return s.next
}

// Set positions the step clock at an explicit moment.
func (s *Step) Set(t time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.next = t
}
