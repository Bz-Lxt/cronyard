package store

import "context"

// StaleJobs returns jobs whose next_run is non-empty but already past, a
// signal that the scheduler has not caught up.
func (db *DB) StaleJobs(ctx context.Context, now string) (int, error) {
	var n int
	err := db.sql.QueryRowContext(ctx, `SELECT COUNT(1) FROM jobs WHERE status=? AND next_run<>'' AND next_run < ?`,
		"active", now).Scan(&n)
	return n, err
}

// ActiveCount returns how many jobs are not paused.
func (db *DB) ActiveCount(ctx context.Context) (int, error) {
	return db.CountJobsByStatus(ctx, "active")
}

// PausedCount returns how many jobs are paused.
func (db *DB) PausedCount(ctx context.Context) (int, error) {
	return db.CountJobsByStatus(ctx, "paused")
}

// MaxTries reports the highest tries value across all jobs.
func (db *DB) MaxTries(ctx context.Context) (int, error) {
	var n int
	err := db.sql.QueryRowContext(ctx, `SELECT COALESCE(MAX(tries),0) FROM jobs`).Scan(&n)
	return n, err
}

// TotalFailures reports the sum of failures across all jobs.
func (db *DB) TotalFailures(ctx context.Context) (int, error) {
	var n int
	err := db.sql.QueryRowContext(ctx, `SELECT COALESCE(SUM(failures),0) FROM jobs`).Scan(&n)
	return n, err
}

// DeleteJob removes a job row. The engine does not expose this by default
// since cron jobs are long-lived, but the admin tool may use it.
func (db *DB) DeleteJob(ctx context.Context, id string) error {
	_, err := db.sql.ExecContext(ctx, `DELETE FROM jobs WHERE id=?`, id)
	return err
}

// DeleteRunsBefore removes run records older than cutoff, returning nothing;
// callers that need a count wrap it in their own counter.
func (db *DB) DeleteRunsBefore(ctx context.Context, cutoff string) error {
	_, err := db.sql.ExecContext(ctx, `DELETE FROM runs WHERE started < ?`, cutoff)
	return err
}

// VacuumHint returns the count of run records, which the compact step uses
// to decide whether to truncate the WAL.
func (db *DB) VacuumHint(ctx context.Context) (int, error) {
	return db.CountRuns(ctx)
}
