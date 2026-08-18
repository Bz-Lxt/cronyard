package schedule

// FieldDef describes the bounds and aliases of one cron slot.
type FieldDef struct {
	Min     int
	Max     int
	Aliases map[string]int
}

// Minute defines the minute slot: 0 through 59.
var Minute = FieldDef{Min: 0, Max: 59}

// Hour defines the hour slot: 0 through 23.
var Hour = FieldDef{Min: 0, Max: 23}

// Dom defines the day-of-month slot: 1 through 31.
var Dom = FieldDef{Min: 1, Max: 31}

// Month defines the month slot: 1 through 12 with names.
var Month = FieldDef{
	Min: 1, Max: 12,
	Aliases: map[string]int{
		"jan": 1, "feb": 2, "mar": 3, "apr": 4,
		"may": 5, "jun": 6, "jul": 7, "aug": 8,
		"sep": 9, "oct": 10, "nov": 11, "dec": 12,
	},
}

// Dow defines the day-of-week slot: 0 through 6 (0 = Sunday) with names.
var Dow = FieldDef{
	Min: 0, Max: 6,
	Aliases: map[string]int{
		"sun": 0, "mon": 1, "tue": 2, "wed": 3,
		"thu": 4, "fri": 5, "sat": 6,
	},
}

// SlotAt returns the field definition for a positional slot index 0..4.
func SlotAt(i int) FieldDef {
	switch i {
	case 0:
		return Minute
	case 1:
		return Hour
	case 2:
		return Dom
	case 3:
		return Month
	case 4:
		return Dow
	default:
		return FieldDef{}
	}
}

// ResolveAlias translates an alias (case-insensitive) to its numeric value,
// or returns the input unchanged if it has no alias.
func ResolveAlias(def FieldDef, name string) (int, bool) {
	for k, v := range def.Aliases {
		if eqFold(k, name) {
			return v, true
		}
	}
	return 0, false
}

func eqFold(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		ca, cb := a[i], b[i]
		if ca >= 'A' && ca <= 'Z' {
			ca += 'a' - 'A'
		}
		if cb >= 'A' && cb <= 'Z' {
			cb += 'a' - 'A'
		}
		if ca != cb {
			return false
		}
	}
	return true
}
