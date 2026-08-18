package store

import (
	"context"
	"database/sql"

	"github.com/Bz-Lxt/cronyard/types"
)

// PutRun inserts a run record. Re-inserting the same id updates the
// mutable columns so that an in-flight run can be finalized.
func (db *DB) PutRun(ctx context.Context, r types.Run) error {
	_, err := db.sql.ExecContext(ctx, `INSERT INTO runs(
		id,job_id,window,started,finished,status,error,seq)
		VALUES(?,?,?,?,?,?,?,?)
		ON CONFLICT(id) DO UPDATE SET
			finished=excluded.finished,
			status=excluded.status,
			error=excluded.error,
			seq=excluded.seq`,
		r.ID, r.JobID, r.Window, r.Started, r.Finished, r.Status, r.Error, r.Seq)
	return err
}

// GetRun loads a run by id.
func (db *DB) GetRun(ctx context.Context, id string) (types.Run, error) {
	var r types.Run
	err := db.sql.QueryRowContext(ctx, `SELECT id,job_id,window,started,finished,status,error,seq
		FROM runs WHERE id=?`, id).Scan(
		&r.ID, &r.JobID, &r.Window, &r.Started, &r.Finished, &r.Status, &r.Error, &r.Seq)
	if err == sql.ErrNoRows {
		return r, types.ErrNotFound
	}
	return r, err
}

// History returns the most recent runs for a job, newest first.
func (db *DB) History(ctx context.Context, jobID string, limit int) ([]types.Run, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := db.sql.QueryContext(ctx, `SELECT id,job_id,window,started,finished,status,error,seq
		FROM runs WHERE job_id=? ORDER BY started DESC LIMIT ?`, jobID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []types.Run
	for rows.Next() {
		var r types.Run
		if err := rows.Scan(&r.ID, &r.JobID, &r.Window, &r.Started, &r.Finished, &r.Status, &r.Error, &r.Seq); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// HasWindow reports whether a run already exists for a job+window pair.
// The engine consults it during replay to avoid firing a window twice.
func (db *DB) HasWindow(ctx context.Context, jobID, window string) (bool, error) {
	var n int
	err := db.sql.QueryRowContext(ctx, `SELECT COUNT(1) FROM runs WHERE job_id=? AND window=?`, jobID, window).Scan(&n)
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

// RecentFailures returns the most recent runs that ended in failure across
// all jobs, for the ops page's recent-errors view.
func (db *DB) RecentFailures(ctx context.Context, limit int) ([]types.Run, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := db.sql.QueryContext(ctx, `SELECT id,job_id,window,started,finished,status,error,seq
		FROM runs WHERE status=? ORDER BY finished DESC LIMIT ?`, types.RunFailed, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []types.Run
	for rows.Next() {
		var r types.Run
		if err := rows.Scan(&r.ID, &r.JobID, &r.Window, &r.Started, &r.Finished, &r.Status, &r.Error, &r.Seq); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}
