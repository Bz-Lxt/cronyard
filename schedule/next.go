package schedule

import (
	"time"

	"github.com/Bz-Lxt/cronyard/clock"
	"github.com/Bz-Lxt/cronyard/types"
)

// Next returns the first moment strictly after from at which the spec fires.
// It returns the zero time when no such moment exists within roughly five
// years, which covers every realistic cron expression.
func Next(s types.Spec, from time.Time) time.Time {
	if s.IsEvery() {
		return nextEvery(s.Interval, from)
	}
	if !s.IsCron() {
		return time.Time{}
	}
	return nextCron(s, from)
}

// NextInZone is a convenience that localizes from before computing.
func NextInZone(s types.Spec, from time.Time, loc *time.Location) time.Time {
	if loc == nil {
		loc = clock.Zone()
	}
	if from.IsZero() {
		from = time.Unix(0, 0).In(loc)
	} else {
		from = from.In(loc)
	}
	return Next(s, from)
}

func nextEvery(interval int64, from time.Time) time.Time {
	if interval <= 0 {
		return time.Time{}
	}
	loc := from.Location()
	if loc == nil {
		loc = clock.Zone()
		from = from.In(loc)
	}
	sec := from.Truncate(time.Second).Unix()
	n := (sec/interval + 1) * interval
	return time.Unix(n, 0).In(loc)
}

func nextCron(s types.Spec, from time.Time) time.Time {
	loc := from.Location()
	if loc == nil {
		loc = clock.Zone()
		from = from.In(loc)
	}
	minute := Field{Min: 0, Max: 59, Bits: s.Minute}
	hour := Field{Min: 0, Max: 23, Bits: s.Hour}
	dom := Field{Min: 1, Max: 31, Bits: s.Dom, Star: s.DomStar}
	month := Field{Min: 1, Max: 12, Bits: s.Month}
	dow := Field{Min: 0, Max: 6, Bits: s.Dow, Star: s.DowStar}

	// Start at the top of the minute after `from` so the result is strictly
	// greater than the supplied moment.
	t := time.Date(from.Year(), from.Month(), from.Day(), from.Hour(), from.Minute(), 0, 0, loc).
		Add(time.Minute)

	const limit = 366 * 24 * 60 * 5 // ~5 years
	for i := 0; i < limit; i++ {
		if !month.Has(int(t.Month())) {
			t = rollMonth(t, loc)
			continue
		}
		if !dayMatches(dom, dow, t) {
			t = time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, loc).Add(24 * time.Hour)
			continue
		}
		if !hour.Has(t.Hour()) {
			t = time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), 0, 0, 0, loc).Add(time.Hour)
			continue
		}
		if !minute.Has(t.Minute()) {
			t = t.Add(time.Minute)
			continue
		}
		return t
	}
	return time.Time{}
}

func rollMonth(t time.Time, loc *time.Location) time.Time {
	m := int(t.Month()) + 1
	y := t.Year()
	if m > 12 {
		m = 1
		y++
	}
	return time.Date(y, time.Month(m), 1, 0, 0, 0, 0, loc)
}

// dayMatches applies Vixie cron semantics: when both day-of-month and
// day-of-week are restricted, a day qualifies if either matches; when only
// one is restricted, that one decides; when both are "*", every day matches.
func dayMatches(dom, dow Field, t time.Time) bool {
	domMatch := dom.Has(t.Day())
	dowMatch := dow.Has(int(t.Weekday()))
	if !dom.Star && !dow.Star {
		return domMatch || dowMatch
	}
	if !dom.Star {
		return domMatch
	}
	if !dow.Star {
		return dowMatch
	}
	return true
}

// Prev returns the latest moment strictly before from that matches the
// spec. It is a convenience for the history view and uses a bounded scan.
func Prev(s types.Spec, from time.Time) time.Time {
	if !s.IsCron() {
		return time.Time{}
	}
	loc := from.Location()
	if loc == nil {
		loc = clock.Zone()
		from = from.In(loc)
	}
	minute := Field{Min: 0, Max: 59, Bits: s.Minute}
	hour := Field{Min: 0, Max: 23, Bits: s.Hour}
	dom := Field{Min: 1, Max: 31, Bits: s.Dom, Star: s.DomStar}
	month := Field{Min: 1, Max: 12, Bits: s.Month}
	dow := Field{Min: 0, Max: 6, Bits: s.Dow, Star: s.DowStar}

	t := time.Date(from.Year(), from.Month(), from.Day(), from.Hour(), from.Minute(), 0, 0, loc).
		Add(-time.Minute)
	const limit = 366 * 24 * 60
	for i := 0; i < limit; i++ {
		if month.Has(int(t.Month())) && dayMatches(dom, dow, t) && hour.Has(t.Hour()) && minute.Has(t.Minute()) {
			return t
		}
		t = t.Add(-time.Minute)
	}
	return time.Time{}
}
