package types

import "strings"

// Projection is a flat row for CSV-ish export of job state.
type Projection struct {
	ID       string
	Name     string
	Expr     string
	Kind     string
	Status   string
	NextRun  string
	LastRun  string
	Tries    int
	Failures int
}

// Project collapses a job into a flat projection.
func Project(j Job) Projection {
	return Projection{
		ID: j.ID, Name: j.Name, Expr: j.Expr, Kind: j.Kind,
		Status: j.Status, NextRun: j.NextRun, LastRun: j.LastRun,
		Tries: j.Tries, Failures: j.Failures,
	}
}

// ProjectAll collapses a slice of jobs into projections.
func ProjectAll(jobs []Job) []Projection {
	out := make([]Projection, 0, len(jobs))
	for _, j := range jobs {
		out = append(out, Project(j))
	}
	return out
}

// ProjectionHeader is the column order for CSV export.
var ProjectionHeader = []string{
	"id", "name", "expr", "kind", "status", "next_run", "last_run", "tries", "failures",
}

// CSVRow renders a projection as a comma-separated line, quoting fields
// that contain commas or quotes.
func CSVRow(p Projection) string {
	fields := []string{p.ID, p.Name, p.Expr, p.Kind, p.Status, p.NextRun, p.LastRun,
		itoa(p.Tries), itoa(p.Failures)}
	for i, f := range fields {
		if strings.ContainsAny(f, ",\"") {
			fields[i] = "\"" + strings.ReplaceAll(f, "\"", "\"\"") + "\""
		}
	}
	return strings.Join(fields, ",")
}

// CSVHeader renders the column header as a single line.
func CSVHeader() string {
	return strings.Join(ProjectionHeader, ",")
}

func itoa(n int) string {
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
