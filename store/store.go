package store

import (
	"time"
	"upman/checker"
)

type Store interface {
	SaveResult(checkName string, result checker.Result) error
	GetLatestResult(checkName string) (*checker.Result, error)
	GetAllLatest() (map[string]*checker.Result, error)
	GetHistory(checkName string, since time.Time, limit int) ([]checker.Result, error)
	GetUptimePercent(checkName string, since time.Time) (float64, error)
	GetIncidents(checkName string, since time.Time, limit int) ([]Incident, error)
	GetAllIncidents(since time.Time, limit int) ([]Incident, error)
	SaveAlert(checkName, alertType, errorMsg string, downtimeSeconds int) error
	Cleanup(retention time.Duration) error
	Close() error
}

type Incident struct {
	CheckName       string
	Started         time.Time
	Ended           *time.Time
	DurationSeconds int
	Error           string
}
