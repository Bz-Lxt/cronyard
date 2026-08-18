package schedule

import (
	"time"

	"github.com/Bz-Lxt/cronyard/clock"
	"github.com/Bz-Lxt/cronyard/types"
)

// AlignWindow truncates a moment to the minute boundary, which is the
// finest granularity a cron expression can express.
func AlignWindow(t time.Time) time.Time {
	if t.IsZero() {
		return t
	}
	return t.Truncate(time.Minute)
}

// WindowsBetween enumerates every fire moment of a spec in the half-open
// interval (from, to], capping the count to avoid runaway loops. It is
// used by the ops page to preview what a schedule will do.
func WindowsBetween(s types.Spec, from, to time.Time, cap int) []time.Time {
	if cap <= 0 {
		cap = 1000
	}
	if to.Before(from) {
		return nil
	}
	out := make([]time.Time, 0, 16)
	cur := from
	for i := 0; i < cap; i++ {
		nxt := Next(s, cur)
		if nxt.IsZero() || nxt.After(to) {
			break
		}
		out = append(out, nxt)
		cur = nxt
	}
	return out
}

// TruncateTo trims a moment down to the start of the supplied unit, where
// unit is one of "minute", "hour", "day", "month".
func TruncateTo(t time.Time, unit string) time.Time {
	if t.IsZero() {
		return t
	}
	loc := t.Location()
	if loc == nil {
		loc = clock.Zone()
		t = t.In(loc)
	}
	switch unit {
	case "minute":
		return time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), 0, 0, loc)
	case "hour":
		return time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), 0, 0, 0, loc)
	case "day":
		return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, loc)
	case "month":
		return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, loc)
	default:
		return t
	}
}

// NextOfUnit returns the start of the next calendar unit after t.
func NextOfUnit(t time.Time, unit string) time.Time {
	base := TruncateTo(t, unit)
	switch unit {
	case "minute":
		return base.Add(time.Minute)
	case "hour":
		return base.Add(time.Hour)
	case "day":
		return base.Add(24 * time.Hour)
	case "month":
		return time.Date(base.Year(), base.Month()+1, 1, 0, 0, 0, 0, base.Location())
	default:
		return base
	}
}

// MonthsUntil counts how many whole calendar months lie in (from, to].
func MonthsUntil(from, to time.Time) int {
	if to.Before(from) {
		return 0
	}
	years := to.Year() - from.Year()
	months := int(to.Month()) - int(from.Month())
	n := years*12 + months
	if n < 0 {
		return 0
	}
	return n
}

// DaysUntil counts how many whole calendar days lie in (from, to].
func DaysUntil(from, to time.Time) int {
	if to.Before(from) {
		return 0
	}
	a := TruncateTo(from, "day")
	b := TruncateTo(to, "day")
	return int(b.Sub(a).Hours() / 24)
}
