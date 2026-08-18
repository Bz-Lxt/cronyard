package schedule

// Field is a bitmap over a bounded range of integer values. The cron
// parser stores one field per slot (minute, hour, dom, month, dow) and
// the Next calculator consults them to test and advance matches.
type Field struct {
	Bits uint64 // bit i set means value i is allowed
	Min  int    // smallest legal value for this slot
	Max  int    // largest legal value for this slot
	Star bool   // true when the field was literally "*"
}

// Set marks value v as allowed.
func (f *Field) Set(v int) {
	if v < f.Min || v > f.Max {
		return
	}
	f.Bits |= 1 << uint(v)
}

// Has reports whether value v is allowed.
func (f *Field) Has(v int) bool {
	if v < f.Min || v > f.Max {
		return false
	}
	return f.Bits&(1<<uint(v)) != 0
}

// Count reports how many values are allowed.
func (f *Field) Count() int {
	n := 0
	for v := f.Min; v <= f.Max; v++ {
		if f.Has(v) {
			n++
		}
	}
	return n
}

// NextGE returns the smallest allowed value at or above from, or (-1,false)
// when no such value exists in range.
func (f *Field) NextGE(from int) (int, bool) {
	if from < f.Min {
		from = f.Min
	}
	for v := from; v <= f.Max; v++ {
		if f.Has(v) {
			return v, true
		}
	}
	return -1, false
}

// First returns the smallest allowed value, or (-1,false) when empty.
func (f *Field) First() (int, bool) { return f.NextGE(f.Min) }

// All marks every legal value as allowed.
func (f *Field) All() {
	for v := f.Min; v <= f.Max; v++ {
		f.Set(v)
	}
}

// IsAll reports whether every legal value is allowed.
func (f *Field) IsAll() bool {
	for v := f.Min; v <= f.Max; v++ {
		if !f.Has(v) {
			return false
		}
	}
	return true
}
