package wal

// Intact reports whether a slice of records has monotonically increasing
// sequence numbers, i.e. the journal has not been reordered.
func Intact(recs []Record) bool {
	var prev uint64
	for _, rec := range recs {
		if rec.Seq < prev {
			return false
		}
		prev = rec.Seq
	}
	return true
}

// Gap reports the count of missing sequence numbers between the first and
// last record. A non-zero gap suggests a torn journal.
func Gap(recs []Record) int {
	if len(recs) == 0 {
		return 0
	}
	first := recs[0].Seq
	last := recs[len(recs)-1].Seq
	if last < first {
		return 0
	}
	want := int(last - first + 1)
	if want < len(recs) {
		return 0
	}
	return want - len(recs)
}

// First returns the first record or a zero value when empty.
func First(recs []Record) Record {
	if len(recs) == 0 {
		return Record{}
	}
	return recs[0]
}

// Last returns the last record or a zero value when empty.
func Last(recs []Record) Record {
	if len(recs) == 0 {
		return Record{}
	}
	return recs[len(recs)-1]
}
