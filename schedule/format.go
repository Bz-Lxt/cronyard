package schedule

import (
	"fmt"
	"strings"

	"github.com/Bz-Lxt/cronyard/types"
)

// Humanize renders a parsed spec into a short human-readable phrase. It is
// a convenience for the ops page; the canonical source of truth remains
// the raw expression.
func Humanize(s types.Spec) string {
	switch s.Kind {
	case types.SpecEvery:
		return "every " + formatSeconds(s.Interval)
	case types.SpecCron:
		return humanizeCron(s)
	default:
		return s.Expr
	}
}

func humanizeCron(s types.Spec) string {
	mn, hr, dom, mon, dow := Fields(s)
	parts := []string{}
	parts = append(parts, "at "+joinMinutes(mn)+" past "+joinHours(hr))
	if !dom.Star {
		parts = append(parts, "on day "+joinValues(dom))
	}
	if !mon.Star {
		parts = append(parts, "in "+joinValues(mon))
	}
	if !dow.Star {
		parts = append(parts, "on "+joinDays(dow))
	}
	return strings.Join(parts, " ")
}

func joinMinutes(f Field) string {
	if f.IsAll() {
		return "every minute"
	}
	return joinValues(f)
}

func joinHours(f Field) string {
	if f.IsAll() {
		return "every hour"
	}
	return joinValues(f)
}

func joinDays(f Field) string {
	names := []string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"}
	out := []string{}
	for v := f.Min; v <= f.Max; v++ {
		if f.Has(v) {
			out = append(out, names[v])
		}
	}
	return strings.Join(out, ", ")
}

func joinValues(f Field) string {
	out := []string{}
	for v := f.Min; v <= f.Max; v++ {
		if f.Has(v) {
			out = append(out, fmt.Sprintf("%d", v))
		}
	}
	return strings.Join(out, ", ")
}

// NormalizeWhitespace collapses repeated whitespace in a raw cron
// expression so that two strings that differ only in spacing compare equal.
func NormalizeWhitespace(expr string) string {
	return strings.Join(strings.Fields(expr), " ")
}

// Equals reports whether two specs describe the same schedule.
func Equals(a, b types.Spec) bool {
	if a.Kind != b.Kind {
		return false
	}
	if a.Kind == types.SpecEvery {
		return a.Interval == b.Interval
	}
	return a.Minute == b.Minute && a.Hour == b.Hour && a.Dom == b.Dom &&
		a.Month == b.Month && a.Dow == b.Dow &&
		a.DomStar == b.DomStar && a.DowStar == b.DowStar
}
