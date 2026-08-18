package schedule

import (
	"fmt"

	"github.com/Bz-Lxt/cronyard/types"
)

// Spec is the package-level alias so callers do not need to import types
// to spell a parsed schedule. It mirrors types.Spec.
type Spec = types.Spec

// Fields returns the five bitmap fields of a cron spec as Field values,
// which is the shape the Next calculator works with.
func Fields(s types.Spec) (minute, hour, dom, month, dow Field) {
	minute = Field{Min: 0, Max: 59, Bits: s.Minute}
	hour = Field{Min: 0, Max: 23, Bits: s.Hour}
	dom = Field{Min: 1, Max: 31, Bits: s.Dom, Star: s.DomStar}
	month = Field{Min: 1, Max: 12, Bits: s.Month}
	dow = Field{Min: 0, Max: 6, Bits: s.Dow, Star: s.DowStar}
	return
}

// Matches reports whether a spec fires at the moment described by the
// supplied calendar components. It is used by tests that want to assert
// field coverage without dragging in a clock.
func Matches(s types.Spec, m timeParts) bool {
	if !s.IsCron() {
		return false
	}
	minute, hour, dom, month, dow := Fields(s)
	if !month.Has(m.month) {
		return false
	}
	if !dayMatchesFields(dom, dow, m.dom, m.dow) {
		return false
	}
	if !hour.Has(m.hour) {
		return false
	}
	if !minute.Has(m.minute) {
		return false
	}
	return true
}

type timeParts struct {
	minute, hour, dom, month, dow int
}

// MatchesAt is a convenience wrapper around Matches taking plain ints.
func MatchesAt(s types.Spec, minute, hour, dom, month, dow int) bool {
	return Matches(s, timeParts{minute: minute, hour: hour, dom: dom, month: month, dow: dow})
}

// dayMatchesFields is a dayMatches variant taking explicit components.
func dayMatchesFields(dom, dow Field, day, weekday int) bool {
	domMatch := dom.Has(day)
	dowMatch := dow.Has(weekday)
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

// MustParse parses and panics on error; reserved for compile-time fixtures.
func MustParse(expr string) types.Spec {
	s, err := Parse(expr)
	if err != nil {
		panic(fmt.Sprintf("schedule: parse %q: %v", expr, err))
	}
	return s
}
