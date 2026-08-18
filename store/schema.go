package store

const schemaSQL = `
CREATE TABLE IF NOT EXISTS meta(
	key TEXT PRIMARY KEY,
	value TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS jobs(
	id TEXT PRIMARY KEY,
	name TEXT NOT NULL,
	expr TEXT NOT NULL,
	command TEXT NOT NULL,
	kind TEXT NOT NULL,
	status TEXT NOT NULL,
	next_run TEXT NOT NULL DEFAULT '',
	last_run TEXT NOT NULL DEFAULT '',
	tries INTEGER NOT NULL DEFAULT 0,
	failures INTEGER NOT NULL DEFAULT 0,
	created TEXT NOT NULL,
	updated TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS runs(
	id TEXT PRIMARY KEY,
	job_id TEXT NOT NULL,
	window TEXT NOT NULL,
	started TEXT NOT NULL,
	finished TEXT NOT NULL DEFAULT '',
	status TEXT NOT NULL,
	error TEXT NOT NULL DEFAULT '',
	seq INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS runs_job_id ON runs(job_id);
CREATE INDEX IF NOT EXISTS runs_window ON runs(job_id, window);
CREATE INDEX IF NOT EXISTS jobs_next_run ON jobs(next_run);
CREATE INDEX IF NOT EXISTS jobs_status ON jobs(status);
`
