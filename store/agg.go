package store

import "context"

// Aggregate is a single label/count pair, used by the stats views.
type Aggregate struct {
	Label string
	Count int
}

// RunsByStatus tallies every run record grouped by status.
func (db *DB) RunsByStatus(ctx context.Context) ([]Aggregate, error) {
	rows, err := db.sql.QueryContext(ctx, `SELECT status, COUNT(1) FROM runs GROUP BY status ORDER BY status`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Aggregate
	for rows.Next() {
		var a Aggregate
		if err := rows.Scan(&a.Label, &a.Count); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// RunsByJob tallies runs grouped by job id.
func (db *DB) RunsByJob(ctx context.Context) ([]Aggregate, error) {
	rows, err := db.sql.QueryContext(ctx, `SELECT job_id, COUNT(1) FROM runs GROUP BY job_id ORDER BY job_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Aggregate
	for rows.Next() {
		var a Aggregate
		if err := rows.Scan(&a.Label, &a.Count); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// TopJobsByTries returns the jobs with the most executions.
func (db *DB) TopJobsByTries(ctx context.Context, limit int) ([]Aggregate, error) {
	if limit <= 0 {
		limit = 10
	}
	rows, err := db.sql.QueryContext(ctx, `SELECT id, tries FROM jobs ORDER BY tries DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Aggregate
	for rows.Next() {
		var a Aggregate
		if err := rows.Scan(&a.Label, &a.Count); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// PendingRuns returns runs still marked running.
func (db *DB) PendingRuns(ctx context.Context) (int, error) {
	var n int
	err := db.sql.QueryRowContext(ctx, `SELECT COUNT(1) FROM runs WHERE status=?`, "running").Scan(&n)
	return n, err
}
