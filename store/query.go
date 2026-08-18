package store

import "context"

// CountJobs returns the total number of registered jobs.
func (db *DB) CountJobs(ctx context.Context) (int, error) {
	var n int
	err := db.sql.QueryRowContext(ctx, `SELECT COUNT(1) FROM jobs`).Scan(&n)
	return n, err
}

// CountJobsByStatus returns how many jobs are in a given status.
func (db *DB) CountJobsByStatus(ctx context.Context, status string) (int, error) {
	var n int
	err := db.sql.QueryRowContext(ctx, `SELECT COUNT(1) FROM jobs WHERE status=?`, status).Scan(&n)
	return n, err
}

// CountRuns returns the total number of run records.
func (db *DB) CountRuns(ctx context.Context) (int, error) {
	var n int
	err := db.sql.QueryRowContext(ctx, `SELECT COUNT(1) FROM runs`).Scan(&n)
	return n, err
}

// EarliestNextRun returns the smallest non-empty next_run among active
// jobs, or an empty string when there are none scheduled.
func (db *DB) EarliestNextRun(ctx context.Context) (string, error) {
	var v string
	err := db.sql.QueryRowContext(ctx, `SELECT next_run FROM jobs WHERE status=? AND next_run<>'' ORDER BY next_run LIMIT 1`, "active").Scan(&v)
	if err == nil {
		return v, nil
	}
	// no rows is fine: no active jobs pending
	return "", nil
}
