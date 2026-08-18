package wal

// FilterOp returns the subset of records with a matching op.
func FilterOp(recs []Record, op string) []Record {
	out := make([]Record, 0, len(recs))
	for _, rec := range recs {
		if rec.Op == op {
			out = append(out, rec)
		}
	}
	return out
}

// LastSeq returns the highest sequence number in a slice of records.
func LastSeq(recs []Record) uint64 {
	var n uint64
	for _, rec := range recs {
		if rec.Seq > n {
			n = rec.Seq
		}
	}
	return n
}

// LastStamp returns the stamp of the most recent record, or "" if empty.
func LastStamp(recs []Record) string {
	if len(recs) == 0 {
		return ""
	}
	return recs[len(recs)-1].Stamp
}

// CountByOp tallies records grouped by op.
func CountByOp(recs []Record) map[string]int {
	out := map[string]int{}
	for _, rec := range recs {
		out[rec.Op]++
	}
	return out
}

// JobIDs collects the distinct job ids referenced by a slice of records.
func JobIDs(recs []Record) []string {
	seen := map[string]struct{}{}
	out := make([]string, 0, len(recs))
	for _, rec := range recs {
		if rec.JobID == "" {
			continue
		}
		if _, ok := seen[rec.JobID]; ok {
			continue
		}
		seen[rec.JobID] = struct{}{}
		out = append(out, rec.JobID)
	}
	return out
}
