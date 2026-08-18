package policy

import "time"

// BackoffStep returns a delay for the n-th attempt using a base unit.
func BackoffStep(n int, unit time.Duration) time.Duration {
	if n <= 0 || unit <= 0 {
		return 0
	}
	d := unit
	for i := 1; i < n; i++ {
		d *= 2
	}
	return d
}

// Cap bounds a delay at a maximum.
func Cap(d, max time.Duration) time.Duration {
	if max > 0 && d > max {
		return max
	}
	return d
}

// After returns a channel that closes after the delay, or immediately
// when the delay is non-positive.
func After(d time.Duration) <-chan time.Time {
	if d <= 0 {
		ch := make(chan time.Time)
		close(ch)
		return ch
	}
	return time.After(d)
}

// Within reports whether a deadline is still in the future.
func Within(deadline time.Time) bool {
	return deadline.IsZero() || time.Until(deadline) > 0
}
