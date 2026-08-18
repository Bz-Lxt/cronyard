package policy

import "time"

// Policy bundles the knobs that decide how a failing job retries.
type Policy struct {
	MaxTries int
	Backoff  time.Duration
	Cap      time.Duration
}

// Default returns a conservative retry policy.
func Default() Policy {
	return Policy{MaxTries: 5, Backoff: 5 * time.Second, Cap: 10 * time.Minute}
}

// Strict returns a policy that never retries.
func Strict() Policy {
	return Policy{MaxTries: 1, Backoff: 0, Cap: 0}
}

// ShouldRetry reports whether a job with tries attempts so far may retry.
func (p Policy) ShouldRetry(tries int) bool {
	if p.MaxTries <= 0 {
		return false
	}
	return tries < p.MaxTries
}

// Delay returns the back-off for a given attempt, capped at p.Cap.
func (p Policy) Delay(tries int) time.Duration {
	if tries <= 0 || p.Backoff <= 0 {
		return 0
	}
	d := p.Backoff
	for i := 1; i < tries && d < p.Cap; i++ {
		d *= 2
	}
	if p.Cap > 0 && d > p.Cap {
		d = p.Cap
	}
	return d
}
