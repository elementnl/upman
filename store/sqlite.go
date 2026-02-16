package store

import (
	"database/sql"
	"fmt"
	"time"
	"upman/checker"

	_ "modernc.org/sqlite"
)

type SQLiteStore struct {
	db *sql.DB
}

func NewSQLite(path string) (*SQLiteStore, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if _, err := db.Exec("PRAGMA journal_mode=WAL"); err != nil {
		return nil, fmt.Errorf("failed to set WAL mode: %w", err)
	}
	if _, err := db.Exec("PRAGMA busy_timeout=5000"); err != nil {
		return nil, fmt.Errorf("failed to set busy timeout: %w", err)
	}
	if _, err := db.Exec("PRAGMA foreign_keys=ON"); err != nil {
		return nil, fmt.Errorf("failed to enable foreign keys: %w", err)
	}
	if _, err := db.Exec("PRAGMA synchronous=NORMAL"); err != nil {
		return nil, fmt.Errorf("failed to set synchronous mode: %w", err)
	}

	store := &SQLiteStore{db: db}
	if err := store.migrate(); err != nil {
		return nil, fmt.Errorf("migration failed: %w", err)
	}

	return store, nil
}

func (s *SQLiteStore) migrate() error {
	_, err := s.db.Exec("CREATE TABLE IF NOT EXISTS schema_version (version INTEGER PRIMARY KEY)")
	if err != nil {
		return fmt.Errorf("failed to create schema_version table: %w", err)
	}

	var currentVersion int
	row := s.db.QueryRow("SELECT version FROM schema_version ORDER BY version DESC LIMIT 1")
	if err := row.Scan(&currentVersion); err != nil && err != sql.ErrNoRows {
		return err
	}

	for i, migration := range migrations {
		if i < currentVersion {
			continue
		}
		if _, err := s.db.Exec(migration); err != nil {
			return fmt.Errorf("migration %d failed: %w", i, err)
		}
	}

	if currentVersion < len(migrations) {
		_, err := s.db.Exec("INSERT OR REPLACE INTO schema_version (version) VALUES (?)", len(migrations))
		if err != nil {
			return fmt.Errorf("failed to update schema version: %w", err)
		}
	}

	return nil
}

func (s *SQLiteStore) SaveResult(checkName string, result checker.Result) error {
	success := 0
	if result.Success {
		success = 1
	}

	_, err := s.db.Exec(
		"INSERT INTO results (check_name, success, latency_ms, status_code, error, timestamp) VALUES (?, ?, ?, ?, ?, ?)",
		checkName, success, result.Latency.Milliseconds(), result.Status, result.Error, result.Timestamp,
	)
	return err
}

func (s *SQLiteStore) GetLatestResult(checkName string) (*checker.Result, error) {
	row := s.db.QueryRow(
		"SELECT success, latency_ms, status_code, error, timestamp FROM results WHERE check_name = ? ORDER BY timestamp DESC LIMIT 1",
		checkName,
	)

	var success int
	var latencyMs int64
	var statusCode sql.NullInt64
	var errorMsg sql.NullString
	var timestamp time.Time

	err := row.Scan(&success, &latencyMs, &statusCode, &errorMsg, &timestamp)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	result := &checker.Result{
		Success:   success == 1,
		Latency:   time.Duration(latencyMs) * time.Millisecond,
		Timestamp: timestamp,
	}

	if statusCode.Valid {
		result.Status = int(statusCode.Int64)
	}
	if errorMsg.Valid {
		result.Error = errorMsg.String
	}

	return result, nil
}

func (s *SQLiteStore) GetAllLatest() (map[string]*checker.Result, error) {
	rows, err := s.db.Query(`
		SELECT check_name, success, latency_ms, status_code, error, timestamp
		FROM results
		WHERE (check_name, timestamp) IN (
			SELECT check_name, MAX(timestamp)
			FROM results
			GROUP BY check_name
		)
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	results := make(map[string]*checker.Result)
	for rows.Next() {
		var checkName string
		var success int
		var latencyMs int64
		var statusCode sql.NullInt64
		var errorMsg sql.NullString
		var timestamp time.Time

		err := rows.Scan(&checkName, &success, &latencyMs, &statusCode, &errorMsg, &timestamp)
		if err != nil {
			return nil, err
		}

		result := &checker.Result{
			Success:   success == 1,
			Latency:   time.Duration(latencyMs) * time.Millisecond,
			Timestamp: timestamp,
		}

		if statusCode.Valid {
			result.Status = int(statusCode.Int64)
		}
		if errorMsg.Valid {
			result.Error = errorMsg.String
		}

		results[checkName] = result
	}

	return results, rows.Err()
}

func (s *SQLiteStore) GetHistory(checkName string, since time.Time, limit int) ([]checker.Result, error) {
	rows, err := s.db.Query(
		"SELECT success, latency_ms, status_code, error, timestamp FROM results WHERE check_name = ? AND timestamp >= ? ORDER BY timestamp DESC LIMIT ?",
		checkName, since, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []checker.Result
	for rows.Next() {
		var success int
		var latencyMs int64
		var statusCode sql.NullInt64
		var errorMsg sql.NullString
		var timestamp time.Time

		err := rows.Scan(&success, &latencyMs, &statusCode, &errorMsg, &timestamp)
		if err != nil {
			return nil, err
		}

		result := checker.Result{
			Success:   success == 1,
			Latency:   time.Duration(latencyMs) * time.Millisecond,
			Timestamp: timestamp,
		}

		if statusCode.Valid {
			result.Status = int(statusCode.Int64)
		}
		if errorMsg.Valid {
			result.Error = errorMsg.String
		}

		results = append(results, result)
	}

	return results, rows.Err()
}

func (s *SQLiteStore) GetUptimePercent(checkName string, since time.Time) (float64, error) {
	var total, successful int

	row := s.db.QueryRow(
		"SELECT COUNT(*), COALESCE(SUM(success), 0) FROM results WHERE check_name = ? AND timestamp >= ?",
		checkName, since,
	)

	err := row.Scan(&total, &successful)
	if err != nil {
		return 0, err
	}

	if total == 0 {
		return 100.0, nil
	}

	return (float64(successful) / float64(total)) * 100.0, nil
}

func (s *SQLiteStore) GetIncidents(checkName string, since time.Time, limit int) ([]Incident, error) {
	rows, err := s.db.Query(
		`SELECT check_name, type, error, timestamp, downtime_seconds
		FROM alerts
		WHERE check_name = ? AND timestamp >= ?
		ORDER BY timestamp DESC
		LIMIT ?`,
		checkName, since, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return s.parseIncidents(rows)
}

func (s *SQLiteStore) GetAllIncidents(since time.Time, limit int) ([]Incident, error) {
	rows, err := s.db.Query(
		`SELECT check_name, type, error, timestamp, downtime_seconds
		FROM alerts
		WHERE timestamp >= ?
		ORDER BY timestamp DESC
		LIMIT ?`,
		since, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return s.parseIncidents(rows)
}

func (s *SQLiteStore) parseIncidents(rows *sql.Rows) ([]Incident, error) {
	var incidents []Incident
	var currentIncident *Incident

	for rows.Next() {
		var checkName, alertType string
		var errorMsg sql.NullString
		var timestamp time.Time
		var downtimeSeconds sql.NullInt64

		err := rows.Scan(&checkName, &alertType, &errorMsg, &timestamp, &downtimeSeconds)
		if err != nil {
			return nil, err
		}

		if alertType == "down" {
			incident := Incident{
				CheckName: checkName,
				Started:   timestamp,
			}
			if errorMsg.Valid {
				incident.Error = errorMsg.String
			}
			currentIncident = &incident
			incidents = append(incidents, incident)
		} else if alertType == "recovery" && currentIncident != nil && currentIncident.CheckName == checkName {
			currentIncident.Ended = &timestamp
			if downtimeSeconds.Valid {
				currentIncident.DurationSeconds = int(downtimeSeconds.Int64)
			}
			currentIncident = nil
		}
	}

	return incidents, rows.Err()
}

func (s *SQLiteStore) SaveAlert(checkName, alertType, errorMsg string, downtimeSeconds int) error {
	_, err := s.db.Exec(
		"INSERT INTO alerts (check_name, type, error, timestamp, downtime_seconds) VALUES (?, ?, ?, ?, ?)",
		checkName, alertType, errorMsg, time.Now(), downtimeSeconds,
	)
	return err
}

func (s *SQLiteStore) Cleanup(retention time.Duration) error {
	cutoff := time.Now().Add(-retention)
	_, err := s.db.Exec("DELETE FROM results WHERE timestamp < ?", cutoff)
	if err != nil {
		return err
	}
	_, err = s.db.Exec("DELETE FROM alerts WHERE timestamp < ?", cutoff)
	return err
}

func (s *SQLiteStore) Close() error {
	return s.db.Close()
}
