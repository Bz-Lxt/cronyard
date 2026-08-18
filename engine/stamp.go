package engine

import (
	"time"

	"github.com/Bz-Lxt/cronyard/clock"
)

// parseStamp parses a "YYYY-MM-DD HH:MM:SS" stamp from the store back into
// a time, using the Beijing zone.
func parseStamp(s string) (time.Time, error) {
	return clock.Parse(s)
}

// stampZero reports whether a stamp is empty or the zero time.
func stampZero(s string) bool {
	if s == "" {
		return true
	}
	t, err := clock.Parse(s)
	return err != nil || t.IsZero()
}

// stampBefore reports whether a is strictly before b in wall-clock order.
func stampBefore(a, b string) bool {
	if a == "" || b == "" {
		return false
	}
	ta, err1 := clock.Parse(a)
	tb, err2 := clock.Parse(b)
	if err1 != nil || err2 != nil {
		return a < b
	}
	return ta.Before(tb)
}

var _ = time.Time{}
