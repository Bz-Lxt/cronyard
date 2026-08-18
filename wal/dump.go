package wal

import "encoding/json"

// DumpJSON serializes a slice of records as JSON.
func DumpJSON(recs []Record) ([]byte, error) {
	return json.Marshal(recs)
}

// LoadJSON reverses DumpJSON.
func LoadJSON(raw []byte) ([]Record, error) {
	var out []Record
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// MaxStamp returns the lexicographically latest stamp among records.
func MaxStamp(recs []Record) string {
	var latest string
	for _, rec := range recs {
		if rec.Stamp > latest {
			latest = rec.Stamp
		}
	}
	return latest
}

// ForJob returns records that reference a particular job id.
func ForJob(recs []Record, id string) []Record {
	out := make([]Record, 0, len(recs))
	for _, rec := range recs {
		if rec.JobID == id {
			out = append(out, rec)
		}
	}
	return out
}
