package store

var migrations = []string{
	`CREATE TABLE IF NOT EXISTS results (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		check_name TEXT NOT NULL,
		success INTEGER NOT NULL,
		latency_ms INTEGER NOT NULL,
		status_code INTEGER,
		error TEXT,
		timestamp DATETIME NOT NULL
	)`,
	`CREATE INDEX IF NOT EXISTS idx_results_check_time ON results(check_name, timestamp DESC)`,
	`CREATE TABLE IF NOT EXISTS alerts (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		check_name TEXT NOT NULL,
		type TEXT NOT NULL,
		error TEXT,
		timestamp DATETIME NOT NULL,
		downtime_seconds INTEGER
	)`,
	`CREATE INDEX IF NOT EXISTS idx_alerts_check_time ON alerts(check_name, timestamp DESC)`,
	`CREATE TABLE IF NOT EXISTS schema_version (
		version INTEGER PRIMARY KEY
	)`,
}
