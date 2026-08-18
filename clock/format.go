package clock

import "time"

// Format renders a moment as the canonical Beijing stamp stored on disk.
func Format(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format("2006-01-02 15:04:05")
}

// Parse reverses Format. An empty input yields the zero time and no error.
func Parse(s string) (time.Time, error) {
	if s == "" {
		return time.Time{}, nil
	}
	return time.ParseInLocation("2006-01-02 15:04:05", s, time.FixedZone("CST", int(Offset.Seconds())))
}

// Since measures the gap between two moments, tolerating zero values.
func Since(now, t time.Time) time.Duration {
	if t.IsZero() || now.IsZero() {
		return 0
	}
	return now.Sub(t)
}

// AddSeconds returns the moment plus a whole-second delta.
func AddSeconds(t time.Time, sec int) time.Time {
	if sec == 0 {
		return t
	}
	return t.Add(time.Duration(sec) * time.Second)
}

// Zone returns the fixed GMT+8 location.
func Zone() *time.Location {
	return time.FixedZone("CST", int(Offset.Seconds()))
}

// OnOrAfter reports whether the candidate is at or past the reference.
func OnOrAfter(candidate, reference time.Time) bool {
	if candidate.IsZero() || reference.IsZero() {
		return false
	}
	return !candidate.Before(reference)
}

// TruncateSecond drops sub-second noise from a moment.
func TruncateSecond(t time.Time) time.Time {
	if t.IsZero() {
		return t
	}
	return t.Truncate(time.Second)
}

// BeginningOfMinute rounds a moment down to the start of its minute.
func BeginningOfMinute(t time.Time) time.Time {
	if t.IsZero() {
		return t
	}
	return t.Truncate(time.Minute)
}
