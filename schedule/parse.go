package schedule

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Bz-Lxt/cronyard/types"
)

// Macros expand common schedule nicknames into 5-field cron expressions.
var Macros = map[string]string{
	"@yearly":   "0 0 1 1 *",
	"@annually": "0 0 1 1 *",
	"@monthly":  "0 0 1 * *",
	"@weekly":   "0 0 * * 0",
	"@daily":    "0 0 * * *",
	"@midnight": "0 0 * * *",
	"@hourly":   "0 * * * *",
}

// Parse turns a schedule expression into a Spec. Supported shapes are:
//   - 5-field cron: "M H DOM MON DOW"
//   - a macro: "@daily", "@hourly", ...
//   - an interval: "@every 30s", "@every 5m", "@every 1h"
func Parse(expr string) (types.Spec, error) {
	raw := strings.TrimSpace(expr)
	if raw == "" {
		return types.Spec{}, fmt.Errorf("empty schedule")
	}
	if strings.HasPrefix(raw, "@every") {
		return parseEvery(raw)
	}
	if expanded, ok := Macros[strings.ToLower(raw)]; ok {
		return parseCron(expanded)
	}
	return parseCron(raw)
}

func parseEvery(raw string) (types.Spec, error) {
	rest := strings.TrimSpace(strings.TrimPrefix(raw, "@every"))
	d, err := time.ParseDuration(rest)
	if err != nil {
		return types.Spec{}, fmt.Errorf("bad @every duration %q: %w", rest, err)
	}
	sec := int64(d / time.Second)
	if sec <= 0 {
		return types.Spec{}, fmt.Errorf("@every duration must be positive")
	}
	return types.Spec{Kind: types.SpecEvery, Expr: raw, Interval: sec}, nil
}

func parseCron(raw string) (types.Spec, error) {
	parts := strings.Fields(raw)
	if len(parts) != 5 {
		return types.Spec{}, fmt.Errorf("cron expression needs 5 fields, got %d", len(parts))
	}
	spec := types.Spec{Kind: types.SpecCron, Expr: raw}
	for i := 0; i < 5; i++ {
		f, err := parseField(parts[i], SlotAt(i))
		if err != nil {
			return types.Spec{}, fmt.Errorf("field %d %q: %w", i, parts[i], err)
		}
		switch i {
		case 0:
			spec.Minute = f.Bits
		case 1:
			spec.Hour = f.Bits
		case 2:
			spec.Dom = f.Bits
			spec.DomStar = f.Star
		case 3:
			spec.Month = f.Bits
		case 4:
			spec.Dow = f.Bits
			spec.DowStar = f.Star
		}
	}
	return spec, nil
}

func parseField(text string, def FieldDef) (Field, error) {
	f := Field{Min: def.Min, Max: def.Max}
	for _, term := range strings.Split(text, ",") {
		term = strings.TrimSpace(term)
		if term == "" {
			return f, fmt.Errorf("empty term in %q", text)
		}
		if err := parseTerm(term, def, &f); err != nil {
			return f, err
		}
	}
	if f.Count() == 0 {
		return f, fmt.Errorf("field %q matches nothing", text)
	}
	if f.IsAll() && text == "*" {
		f.Star = true
	}
	return f, nil
}

func parseTerm(term string, def FieldDef, f *Field) error {
	// step syntax: range or "*" or single, optionally followed by "/step"
	base := term
	step := 1
	if idx := strings.Index(term, "/"); idx >= 0 {
		base = term[:idx]
		s, err := strconv.Atoi(term[idx+1:])
		if err != nil || s <= 0 {
			return fmt.Errorf("bad step in %q", term)
		}
		step = s
	}
	lo, hi, star, err := bounds(base, def)
	if err != nil {
		return err
	}
	if star {
		for v := def.Min; v <= def.Max; v += step {
			f.Set(v)
		}
		return nil
	}
	for v := lo; v <= hi; v += step {
		f.Set(v)
	}
	return nil
}

func bounds(base string, def FieldDef) (int, int, bool, error) {
	if base == "*" {
		return def.Min, def.Max, true, nil
	}
	if idx := strings.Index(base, "-"); idx >= 0 {
		lo, err := resolveValue(base[:idx], def)
		if err != nil {
			return 0, 0, false, err
		}
		hi, err := resolveValue(base[idx+1:], def)
		if err != nil {
			return 0, 0, false, err
		}
		if lo > hi {
			return 0, 0, false, fmt.Errorf("range %q has lo>hi", base)
		}
		return lo, hi, false, nil
	}
	v, err := resolveValue(base, def)
	if err != nil {
		return 0, 0, false, err
	}
	return v, v, false, nil
}

func resolveValue(token string, def FieldDef) (int, error) {
	token = strings.TrimSpace(strings.ToLower(token))
	if token == "" {
		return 0, fmt.Errorf("empty value")
	}
	if v, ok := ResolveAlias(def, token); ok {
		return v, nil
	}
	v, err := strconv.Atoi(token)
	if err != nil {
		return 0, fmt.Errorf("bad value %q", token)
	}
	if v < def.Min || v > def.Max {
		return 0, fmt.Errorf("value %d out of range [%d,%d]", v, def.Min, def.Max)
	}
	return v, nil
}

// SpecOf re-parses an expression and panics on error; tests use it for
// fixtures they know to be well-formed.
func SpecOf(expr string) types.Spec {
	s, err := Parse(expr)
	if err != nil {
		panic(err)
	}
	return s
}
