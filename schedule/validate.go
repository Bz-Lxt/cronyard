package schedule

import (
	"fmt"
	"strings"

	"github.com/Bz-Lxt/cronyard/types"
)

// Validate sanity-checks a parsed spec without consulting a clock.
func Validate(s types.Spec) error {
	switch s.Kind {
	case types.SpecEvery:
		if s.Interval <= 0 {
			return fmt.Errorf("interval must be positive")
		}
		return nil
	case types.SpecCron:
		if s.Minute == 0 && s.Hour == 0 && s.Dom == 0 && s.Month == 0 && s.Dow == 0 {
			return fmt.Errorf("cron spec is empty")
		}
		if s.Month == 0 {
			return fmt.Errorf("month field is empty")
		}
		return nil
	case types.SpecOnce:
		return nil
	default:
		return fmt.Errorf("unknown spec kind %q", s.Kind)
	}
}

// IsValid is a boolean convenience over Validate.
func IsValid(s types.Spec) bool { return Validate(s) == nil }

// Describe renders a spec back into human-ish text for the ops page.
func Describe(s types.Spec) string {
	switch s.Kind {
	case types.SpecEvery:
		dur := formatSeconds(s.Interval)
		return "every " + dur
	case types.SpecCron:
		return s.Expr
	default:
		return s.Expr
	}
}

func formatSeconds(sec int64) string {
	switch {
	case sec%3600 == 0:
		return fmt.Sprintf("%dh", sec/3600)
	case sec%60 == 0:
		return fmt.Sprintf("%dm", sec/60)
	default:
		return fmt.Sprintf("%ds", sec)
	}
}

// FieldText splits a raw cron expression into its five textual fields,
// tolerating extra surrounding whitespace.
func FieldText(expr string) ([]string, error) {
	parts := strings.Fields(strings.TrimSpace(expr))
	if len(parts) != 5 {
		return nil, fmt.Errorf("expected 5 fields, got %d", len(parts))
	}
	return parts, nil
}

// IsMacro reports whether an expression is a recognized macro.
func IsMacro(expr string) bool {
	_, ok := Macros[strings.ToLower(strings.TrimSpace(expr))]
	return ok
}

// IsEvery reports whether an expression is an @every form.
func IsEvery(expr string) bool {
	return strings.HasPrefix(strings.TrimSpace(expr), "@every")
}
