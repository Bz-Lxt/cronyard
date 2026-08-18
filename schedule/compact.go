package schedule

import (
	"strings"

	"github.com/Bz-Lxt/cronyard/types"
)

// CompactExpr renders a spec back into a canonical minimal cron form so
// two schedules that mean the same thing compare equal. It is the inverse
// of Parse for cron specs.
func CompactExpr(s types.Spec) string {
	if s.Kind == types.SpecEvery {
		return "@every " + formatSeconds(s.Interval)
	}
	if s.Kind != types.SpecCron {
		return s.Expr
	}
	mn, hr, dom, mon, dow := Fields(s)
	return joinField(mn) + " " + joinField(hr) + " " + joinField(dom) + " " + joinField(mon) + " " + joinField(dow)
}

func joinField(f Field) string {
	if f.IsAll() {
		return "*"
	}
	out := []string{}
	for v := f.Min; v <= f.Max; v++ {
		if f.Has(v) {
			out = append(out, itoaFmt(v))
		}
	}
	return strings.Join(out, ",")
}

func itoaFmt(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

// FieldSummary reports how many values each slot of a cron spec allows,
// which the ops page uses to flag over-constrained schedules.
type FieldSummary struct {
	Minute int
	Hour   int
	Dom    int
	Month  int
	Dow    int
}

// Summarize counts the allowed values per slot.
func Summarize(s types.Spec) FieldSummary {
	mn, hr, dom, mon, dow := Fields(s)
	return FieldSummary{
		Minute: mn.Count(),
		Hour:   hr.Count(),
		Dom:    dom.Count(),
		Month:  mon.Count(),
		Dow:    dow.Count(),
	}
}

// FieldAt returns the bitmap for a positional slot.
func FieldAt(s types.Spec, i int) (Field, bool) {
	mn, hr, dom, mon, dow := Fields(s)
	switch i {
	case 0:
		return mn, true
	case 1:
		return hr, true
	case 2:
		return dom, true
	case 3:
		return mon, true
	case 4:
		return dow, true
	default:
		return Field{}, false
	}
}

// IsConstrained reports whether a slot is restricted away from "*".
func IsConstrained(s types.Spec, slot int) bool {
	f, ok := FieldAt(s, slot)
	if !ok {
		return false
	}
	return !f.IsAll() || !f.Star
}
