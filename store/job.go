package store

import (
	"context"
	"database/sql"

	"github.com/Bz-Lxt/cronyard/types"
)

// PutJob upserts a job row, keeping the immutable columns on conflict and
// refreshing only the mutable ones the scheduler advances.
func (db *DB) PutJob(ctx context.Context, j types.Job) error {
	_, err := db.sql.ExecContext(ctx, `INSERT INTO jobs(
		id,name,expr,command,kind,status,next_run,last_run,tries,failures,created,updated)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(id) DO UPDATE SET
			status=excluded.status,
			next_run=excluded.next_run,
			last_run=excluded.last_run,
			tries=excluded.tries,
			failures=excluded.failures,
			updated=excluded.updated`,
		j.ID, j.Name, j.Expr, j.Command, j.Kind, j.Status, j.NextRun, j.LastRun, j.Tries, j.Failures, j.Created, j.Updated)
	return err
}

// GetJob loads a job by id.
func (db *DB) GetJob(ctx context.Context, id string) (types.Job, error) {
	var j types.Job
	err := db.sql.QueryRowContext(ctx, `SELECT id,name,expr,command,kind,status,next_run,last_run,tries,failures,created,updated
		FROM jobs WHERE id=?`, id).Scan(
		&j.ID, &j.Name, &j.Expr, &j.Command, &j.Kind, &j.Status, &j.NextRun, &j.LastRun, &j.Tries, &j.Failures, &j.Created, &j.Updated)
	if err == sql.ErrNoRows {
		return j, types.ErrNotFound
	}
	return j, err
}

// ListJobs returns every job, ordered by next run time so that the engine
// can scan due work in a single pass.
func (db *DB) ListJobs(ctx context.Context) ([]types.Job, error) {
	rows, err := db.sql.QueryContext(ctx, `SELECT id,name,expr,command,kind,status,next_run,last_run,tries,failures,created,updated
		FROM jobs ORDER BY next_run`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []types.Job
	for rows.Next() {
		var j types.Job
		if err := rows.Scan(&j.ID, &j.Name, &j.Expr, &j.Command, &j.Kind, &j.Status, &j.NextRun, &j.LastRun, &j.Tries, &j.Failures, &j.Created, &j.Updated); err != nil {
			return nil, err
		}
		out = append(out, j)
	}
	return out, rows.Err()
}

// ListDueJobs returns active jobs whose next_run is at or before cutoff.
func (db *DB) ListDueJobs(ctx context.Context, cutoff string) ([]types.Job, error) {
	rows, err := db.sql.QueryContext(ctx, `SELECT id,name,expr,command,kind,status,next_run,last_run,tries,failures,created,updated
		FROM jobs WHERE status=? AND next_run<>'' AND next_run<=? ORDER BY next_run`,
		types.StatusActive, cutoff)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []types.Job
	for rows.Next() {
		var j types.Job
		if err := rows.Scan(&j.ID, &j.Name, &j.Expr, &j.Command, &j.Kind, &j.Status, &j.NextRun, &j.LastRun, &j.Tries, &j.Failures, &j.Created, &j.Updated); err != nil {
			return nil, err
		}
		out = append(out, j)
	}
	return out, rows.Err()
}

// SetJobStatus flips a job between active and paused.
func (db *DB) SetJobStatus(ctx context.Context, id, status, now string) error {
	res, err := db.sql.ExecContext(ctx, `UPDATE jobs SET status=?, updated=? WHERE id=?`, status, now, id)
	if err != nil {
		return err
	}
	return ensureOne(res, id)
}

// AdvanceJob moves a job's last_run/next_run/tries forward atomically.
func (db *DB) AdvanceJob(ctx context.Context, id, lastRun, nextRun string, tries, failures int, now string) error {
	res, err := db.sql.ExecContext(ctx, `UPDATE jobs SET last_run=?, next_run=?, tries=?, failures=?, updated=? WHERE id=?`,
		lastRun, nextRun, tries, failures, now, id)
	if err != nil {
		return err
	}
	return ensureOne(res, id)
}

// SetNextRun updates only the next_run column for a job.
func (db *DB) SetNextRun(ctx context.Context, id, nextRun, now string) error {
	res, err := db.sql.ExecContext(ctx, `UPDATE jobs SET next_run=?, updated=? WHERE id=?`, nextRun, now, id)
	if err != nil {
		return err
	}
	return ensureOne(res, id)
}

func ensureOne(res sql.Result, id string) error {
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return types.ErrNotFound
	}
	return nil
}
